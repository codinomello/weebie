package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/codinomello/weebie/internal/auth"
	"github.com/codinomello/weebie/internal/config"
	"github.com/codinomello/weebie/internal/controller"
	"github.com/codinomello/weebie/internal/database"
	"github.com/codinomello/weebie/internal/repository"
	"github.com/codinomello/weebie/internal/router"
	"github.com/codinomello/weebie/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run devolve erros em vez de chamar log.Fatal, para que os defers sejam executados.
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Println("connecting to MongoDB")
	db, err := database.Connect(cfg.MongoURI, cfg.MongoDatabase)
	if err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}
	defer database.Disconnect(db.Client())

	if err := database.Migrate(ctx, db); err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	log.Println("initializing Firebase")
	// contexto separado: o cliente não deve ser cancelado durante o shutdown
	firebaseAuth, err := auth.NewFirebase(context.Background(), cfg.FirebaseCredentials)
	if err != nil {
		return fmt.Errorf("failed to initialize Firebase: %w", err)
	}

	userRepo := repository.NewUserRepository(db)
	projectRepo := repository.NewProjectRepository(db)
	memberRepo := repository.NewMemberRepository(db)

	authCtrl := controller.NewAuthController(userRepo, firebaseAuth)
	userCtrl := controller.NewUserController(service.NewUserService(userRepo))
	projectCtrl := controller.NewProjectController(projectRepo, userRepo, memberRepo)
	profileCtrl := controller.NewProfileController(service.NewProfileService(userRepo, firebaseAuth))

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router.Setup(firebaseAuth, authCtrl, userCtrl, projectCtrl, profileCtrl),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("server listening on port %s", cfg.Port)
		serverErr <- srv.ListenAndServe()
	}()
	router.LogAvailableRoutes()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server error: %w", err)
		}
		return nil
	case <-ctx.Done():
	}

	log.Println("shutting down server")
	shutCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		return fmt.Errorf("shutdown error: %w", err)
	}
	log.Println("server stopped")
	return nil
}
