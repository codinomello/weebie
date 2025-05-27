package handler

import (
	"net/http"

	"github.com/codinomello/weebie/internal/controller"
)

type ProjectHandler struct {
	ProjectController *controller.ProjectController
}

func NewProjectHandler(projectCtrl *controller.ProjectController) *ProjectHandler {
	return &ProjectHandler{
		ProjectController: projectCtrl,
	}
}

func (h *ProjectHandler) GetProject() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.ProjectController.GetProject(w, r)
	}
}

func (h *ProjectHandler) CreateProject() http.HandlerFunc {
	return h.ProjectController.CreateProject
}

func (h *ProjectHandler) UpdateProject() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.ProjectController.UpdateProject(w, r)
	}
}

func (h *ProjectHandler) DeleteProject() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.ProjectController.DeleteProject(w, r)
	}
}
