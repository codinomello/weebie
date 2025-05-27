package handler

import (
	"errors"
	"net/http"

	"github.com/codinomello/weebie/internal/auth"
	"github.com/codinomello/weebie/internal/controller"
	"github.com/codinomello/weebie/internal/domain"
	"github.com/codinomello/weebie/internal/repository"
	"go.mongodb.org/mongo-driver/mongo"
)

type ProfileHandler struct {
	fb    *auth.Firebase
	users repository.UserRepository
}

func NewProfileHandler(fb *auth.Firebase, users repository.UserRepository) *ProfileHandler {
	return &ProfileHandler{fb: fb, users: users}
}

// ProfilePage devolve o usuário autenticado. Se retornar erro, a resposta já foi escrita.
func (h *ProfileHandler) ProfilePage(w http.ResponseWriter, r *http.Request) (*domain.User, error) {
	fail := func(msg string, status int, err error) (*domain.User, error) {
		http.Error(w, msg, status)
		return nil, err
	}

	if r.Method != http.MethodGet {
		return fail("Método não permitido", http.StatusMethodNotAllowed, http.ErrAbortHandler)
	}

	idToken := controller.ExtractBearerToken(r.Header.Get("Authorization"))
	if idToken == "" {
		return fail("Não autorizado", http.StatusUnauthorized, http.ErrAbortHandler)
	}

	token, err := h.fb.VerifyToken(r.Context(), idToken)
	if err != nil {
		return fail("Token inválido", http.StatusUnauthorized, err)
	}

	user, err := h.users.FindByUID(r.Context(), token.UID)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return fail("Erro interno", http.StatusInternalServerError, err)
	}
	if user == nil {
		return fail("Usuário não encontrado", http.StatusNotFound, http.ErrAbortHandler)
	}
	return user, nil
}
