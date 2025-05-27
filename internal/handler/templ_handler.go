package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/codinomello/weebie/internal/controller"
	"github.com/codinomello/weebie/internal/service"
	"github.com/codinomello/weebie/internal/web/pages/private"
)

type TemplHandler struct {
	ProfileController *controller.ProfileController
}

func NewTemplHandler(profileCtrl *controller.ProfileController) *TemplHandler {
	return &TemplHandler{ProfileController: profileCtrl}
}

// As páginas públicas são registradas em internal/web/site.
func (th *TemplHandler) HandleTemplPrivateRoutes(router *http.ServeMux) {
	router.HandleFunc("GET /profile", th.HandleTemplProfile)
	router.HandleFunc("GET /dashboard", HandleTemplDashboard)
}

func (th *TemplHandler) HandleTemplProfile(w http.ResponseWriter, r *http.Request) {
	token := controller.ExtractBearerToken(r.Header.Get("Authorization"))
	if token == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	user, err := th.ProfileController.CurrentUser(r.Context(), token)
	switch {
	case errors.Is(err, service.ErrInvalidToken):
		http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	case errors.Is(err, service.ErrUserNotFound):
		http.Error(w, "User not found", http.StatusNotFound)
		return
	case err != nil:
		log.Printf("failed to load profile: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if err := private.Profile(user).Render(r.Context(), w); err != nil {
		log.Printf("failed to render profile: %v", err)
	}
}

func HandleTemplDashboard(w http.ResponseWriter, r *http.Request) {
	if err := private.Dashboard().Render(r.Context(), w); err != nil {
		log.Printf("failed to render dashboard: %v", err)
	}
}
