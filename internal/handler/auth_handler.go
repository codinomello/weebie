package handler

import (
	"net/http"

	"github.com/codinomello/weebie/internal/controller"
)

type AuthHandler struct {
	AuthController *controller.AuthController
}

func NewAuthHandler(authCtrl *controller.AuthController) *AuthHandler {
	return &AuthHandler{
		AuthController: authCtrl,
	}
}

func (h *AuthHandler) RegisterUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.AuthController.Register(w, r)
	}
}

func (h *AuthHandler) LoginWithToken() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.AuthController.Login(w, r)
	}
}

func (h *AuthHandler) LoginWithSocial() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.AuthController.SocialLogin(w, r)
	}
}

func (h *AuthHandler) VerifyToken() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.AuthController.VerifyToken(w, r)
	}
}

func (h *AuthHandler) RevokeSession() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.AuthController.Logout(w, r)
	}
}
