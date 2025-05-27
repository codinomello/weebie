package controller

import (
	"encoding/json"
	"net/http"

	"errors"

	"github.com/codinomello/weebie/internal/domain"
	"github.com/codinomello/weebie/internal/middleware"
	"github.com/codinomello/weebie/internal/service"
)

type UserController struct {
	users *service.UserService
}

func NewUserController(users *service.UserService) *UserController {
	return &UserController{users: users}
}

func (c *UserController) GetUser(w http.ResponseWriter, r *http.Request) {
	uid, ok := ownUID(w, r)
	if !ok {
		return
	}

	user, err := c.users.Get(r.Context(), uid)
	if errors.Is(err, service.ErrUserNotFound) {
		jsonError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "failed to retrieve user")
		return
	}

	user.Password = ""

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (c *UserController) UpdateUser(w http.ResponseWriter, r *http.Request) {
	uid, ok := ownUID(w, r)
	if !ok {
		return
	}

	var updateData domain.User
	if err := json.NewDecoder(r.Body).Decode(&updateData); err != nil {
		jsonError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	updatedUser, err := c.users.Update(r.Context(), uid, &updateData)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "failed to update user")
		return
	}

	updatedUser.Password = ""

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedUser)
}

func (c *UserController) DeleteUser(w http.ResponseWriter, r *http.Request) {
	uid, ok := ownUID(w, r)
	if !ok {
		return
	}

	err := c.users.Delete(r.Context(), uid)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "failed to delete user")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ownUID só libera a rota quando o {uid} é o do usuário autenticado.
func ownUID(w http.ResponseWriter, r *http.Request) (string, bool) {
	uid := r.PathValue("uid")
	if uid == "" || uid != middleware.UIDFromContext(r.Context()) {
		jsonError(w, http.StatusForbidden, "access denied")
		return "", false
	}
	return uid, true
}
