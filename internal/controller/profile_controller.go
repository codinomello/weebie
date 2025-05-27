package controller

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/codinomello/weebie/internal/domain"

	"github.com/codinomello/weebie/internal/service"
)

type ProfileController struct {
	profileService *service.ProfileService
}

func NewProfileController(
	profileService *service.ProfileService,
) *ProfileController {
	return &ProfileController{
		profileService: profileService,
	}
}

// CurrentUser devolve o usuário dono do token.
func (c *ProfileController) CurrentUser(ctx context.Context, idToken string) (*domain.User, error) {
	return c.profileService.GetProfile(ctx, idToken)
}

func (c *ProfileController) ShowProfile(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	parts := strings.Fields(authHeader)

	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	profile, err := c.profileService.GetProfile(r.Context(), parts[1])
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidToken):
			http.Error(w, "Invalid token", http.StatusUnauthorized)

		case errors.Is(err, service.ErrUserNotFound):
			http.Error(w, "User not found", http.StatusNotFound)

		default:
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}

		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(profile); err != nil {
		return
	}
}
