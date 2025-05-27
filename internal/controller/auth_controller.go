package controller

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/codinomello/weebie/internal/auth"
	"github.com/codinomello/weebie/internal/domain"
	"github.com/codinomello/weebie/internal/middleware"
	"github.com/codinomello/weebie/internal/repository"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuthController struct {
	users repository.UserRepository
	fb    *auth.Firebase
}

func NewAuthController(users repository.UserRepository, fb *auth.Firebase) *AuthController {
	return &AuthController{users: users, fb: fb}
}

func (c *AuthController) Register(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	token, err := c.fb.VerifyToken(r.Context(), req.IDToken)
	if err != nil {
		jsonError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	existing, err := c.users.FindByUID(r.Context(), token.UID)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		log.Printf("failed to find user: %v", err)
		jsonError(w, http.StatusInternalServerError, "failed to retrieve user")
		return
	}
	if existing != nil {
		jsonError(w, http.StatusConflict, "user already exists")
		return
	}

	// O e-mail do token é verificado pelo Firebase; o do corpo é só alternativa.
	email, _ := token.Claims["email"].(string)
	if email == "" {
		email = req.Email
	}

	// A senha fica apenas no Firebase; não é armazenada aqui.
	user := &domain.User{
		UID:          token.UID,
		Name:         req.Name,
		Email:        email,
		Phone:        req.Phone,
		Age:          req.Age,
		CPF:          req.CPF,
		RG:           req.RG,
		Sex:          req.Sex,
		CEP:          req.CEP,
		Address:      req.Address,
		Number:       req.Number,
		Complement:   req.Complement,
		Neighborhood: req.Neighborhood,
		City:         req.City,
		State:        req.State,
		Terms:        req.Terms,
	}
	user.SetDefaults()

	created, err := c.users.Create(r.Context(), user)
	if err != nil {
		if errors.Is(err, repository.ErrUserExists) {
			jsonError(w, http.StatusConflict, "an account with this data already exists (it may have been deleted)")
			return
		}
		log.Printf("failed to create user: %v", err)
		jsonError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	writeJSONResponse(w, http.StatusCreated, map[string]any{"message": "user created successfully", "user": created.Response()})
}

func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	token, err := c.fb.VerifyToken(r.Context(), req.IDToken)
	if err != nil {
		jsonError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	user, err := c.users.FindByUID(r.Context(), token.UID)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		log.Printf("failed to find user: %v", err)
		jsonError(w, http.StatusInternalServerError, "failed to retrieve user")
		return
	}
	if user == nil {
		jsonError(w, http.StatusNotFound, "user not found. please register first")
		return
	}
	if user.Status != "active" {
		jsonError(w, http.StatusForbidden, "inactive account")
		return
	}

	writeJSONResponse(w, http.StatusOK, map[string]any{
		"message":  "login successful",
		"user":     user.Response(),
		"id_token": req.IDToken,
	})
}

func (c *AuthController) SocialLogin(w http.ResponseWriter, r *http.Request) {
	var req domain.SocialLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	token, err := c.fb.VerifyToken(r.Context(), req.IDToken)
	if err != nil {
		jsonError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	user, err := c.users.FindByUID(r.Context(), token.UID)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		log.Printf("failed to find user: %v", err)
		jsonError(w, http.StatusInternalServerError, "failed to retrieve user")
		return
	}

	if user == nil {
		email, _ := token.Claims["email"].(string)
		if email == "" {
			email = req.Email
		}
		name := req.Name
		if name == "" {
			name, _ = token.Claims["name"].(string)
		}

		newUser := &domain.User{
			UID:      token.UID,
			Name:     name,
			Email:    email,
			Provider: req.Provider,
		}
		newUser.SetDefaults()
		user, err = c.users.Create(r.Context(), newUser)
		if err != nil {
			if errors.Is(err, repository.ErrUserExists) {
				jsonError(w, http.StatusConflict, "an account with this data already exists (it may have been deleted)")
				return
			}
			log.Printf("failed to create user: %v", err)
			jsonError(w, http.StatusInternalServerError, "failed to create user")
			return
		}
	}

	if user.Status != "active" {
		jsonError(w, http.StatusForbidden, "inactive account")
		return
	}

	writeJSONResponse(w, http.StatusOK, map[string]any{
		"message":  "social login successful",
		"user":     user.Response(),
		"id_token": req.IDToken,
	})
}

func (c *AuthController) VerifyToken(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	token, err := c.fb.VerifyToken(r.Context(), req.IDToken)
	if err != nil {
		jsonError(w, http.StatusUnauthorized, "invalid token")
		return
	}
	writeJSONResponse(w, http.StatusOK, map[string]any{"uid": token.UID})
}

func (c *AuthController) Logout(w http.ResponseWriter, r *http.Request) {
	uid := middleware.UIDFromContext(r.Context())
	if uid == "" {
		jsonError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err := c.fb.RevokeRefreshTokens(r.Context(), uid); err != nil {
		log.Printf("failed to revoke tokens: %v", err)
		jsonError(w, http.StatusInternalServerError, "failed to end session")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
