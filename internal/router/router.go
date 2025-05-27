package router

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/codinomello/weebie/internal/auth"
	"github.com/codinomello/weebie/internal/controller"
	"github.com/codinomello/weebie/internal/handler"
	"github.com/codinomello/weebie/internal/middleware"
	"github.com/codinomello/weebie/internal/web/site"
)

func Setup(
	fb *auth.Firebase,
	authCtrl *controller.AuthController,
	userCtrl *controller.UserController,
	projectCtrl *controller.ProjectController,
	profileCtrl *controller.ProfileController,
) http.Handler {
	authHandler := handler.NewAuthHandler(authCtrl)
	userHandler := handler.NewUserHandler(userCtrl)
	projectHandler := handler.NewProjectHandler(projectCtrl)

	webRouter := http.NewServeMux()
	site.Register(webRouter)
	handler.NewTemplHandler(profileCtrl).HandleTemplPrivateRoutes(webRouter)

	api := http.NewServeMux()
	requireAuth := middleware.Auth(fb)
	protected := func(pattern string, h http.HandlerFunc) {
		api.Handle(pattern, requireAuth(h))
	}

	api.HandleFunc("POST /api/auth/register", authHandler.RegisterUser())
	api.HandleFunc("POST /api/auth/login", authHandler.LoginWithToken())
	api.HandleFunc("POST /api/auth/social", authHandler.LoginWithSocial())
	api.HandleFunc("POST /api/auth/verify", authHandler.VerifyToken())
	protected("DELETE /api/auth/session", authHandler.RevokeSession())

	protected("GET /api/user/{uid}", userHandler.GetUser())
	protected("PUT /api/user/{uid}", userHandler.UpdateUser())
	protected("DELETE /api/user/{uid}", userHandler.DeleteUser())

	protected("POST /api/project", projectHandler.CreateProject())
	protected("GET /api/project/{id}", projectHandler.GetProject())
	protected("PUT /api/project/{id}", projectHandler.UpdateProject())
	protected("DELETE /api/project/{id}", projectHandler.DeleteProject())

	odsCtrl := controller.NewODSController()
	api.HandleFunc("GET /api/ods", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, odsCtrl.GetAllODS())
	})
	api.HandleFunc("GET /api/ods/{number}", func(w http.ResponseWriter, r *http.Request) {
		number, err := strconv.Atoi(r.PathValue("number"))
		if err != nil {
			http.Error(w, `{"error":"invalid number"}`, http.StatusBadRequest)
			return
		}
		ods, err := odsCtrl.GetODSByNumber(number)
		if errors.Is(err, controller.ErrODSNotFound) {
			http.Error(w, `{"error":"SDG not found"}`, http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
			return
		}
		writeJSON(w, ods)
	})

	mainRouter := http.NewServeMux()
	mainRouter.Handle("/", webRouter)
	// CORS fica por fora para responder ao preflight antes da autenticação
	mainRouter.Handle("/api/", middleware.CORS(middleware.JSON(api)))

	return middleware.Logger(mainRouter)
}

func writeJSON(w http.ResponseWriter, data any) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to write JSON: %v", err)
	}
}

func LogAvailableRoutes() {
	for _, route := range []string{
		"POST   /api/auth/register",
		"POST   /api/auth/login",
		"POST   /api/auth/social",
		"POST   /api/auth/verify",
		"DELETE /api/auth/session",
		"GET    /api/user/{uid}",
		"PUT    /api/user/{uid}",
		"DELETE /api/user/{uid}",
		"POST   /api/project",
		"GET    /api/project/{id}",
		"PUT    /api/project/{id}",
		"DELETE /api/project/{id}",
		"GET    /api/ods",
		"GET    /api/ods/{number}",
	} {
		log.Println(route)
	}
}
