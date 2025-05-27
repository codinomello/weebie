package controller

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/codinomello/weebie/internal/domain"
	"github.com/codinomello/weebie/internal/middleware"
	"github.com/codinomello/weebie/internal/repository"
	"github.com/codinomello/weebie/internal/service"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ProjectController struct {
	projects          *service.ProjectService
	ProjectRepository repository.ProjectRepository
	UserRepository    repository.UserRepository
	MemberRepository  repository.MemberRepository
}

func NewProjectController(projectRepo repository.ProjectRepository, userRepo repository.UserRepository, memberRepo repository.MemberRepository) *ProjectController {
	return &ProjectController{
		projects:          service.NewProjectService(projectRepo, memberRepo, userRepo),
		ProjectRepository: projectRepo,
		UserRepository:    userRepo,
		MemberRepository:  memberRepo,
	}
}

func parseProjectID(w http.ResponseWriter, r *http.Request) (primitive.ObjectID, bool) {
	id, err := primitive.ObjectIDFromHex(r.PathValue("id"))
	if err != nil {
		jsonError(w, http.StatusBadRequest, "invalid project ID")
		return primitive.NilObjectID, false
	}
	return id, true
}

func writeProjectError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrProjectNotFound):
		jsonError(w, http.StatusNotFound, "project not found")
	case errors.Is(err, service.ErrOwnerNotFound):
		jsonError(w, http.StatusNotFound, "project owner not found")
	default:
		log.Printf("project error: %v", err)
		jsonError(w, http.StatusInternalServerError, "internal server error")
	}
}

// requireOwner responde com erro se o usuário autenticado não for o dono do projeto.
func (c *ProjectController) requireOwner(w http.ResponseWriter, r *http.Request, id primitive.ObjectID) bool {
	uid := middleware.UIDFromContext(r.Context())
	if uid == "" {
		jsonError(w, http.StatusUnauthorized, "unauthorized")
		return false
	}
	project, err := c.projects.FindByID(r.Context(), id)
	if err != nil {
		writeProjectError(w, err)
		return false
	}
	user, err := c.UserRepository.FindByUID(r.Context(), uid)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		writeProjectError(w, err)
		return false
	}
	if user == nil || project.OwnerUID != user.ID {
		jsonError(w, http.StatusForbidden, "access denied")
		return false
	}
	return true
}

func (c *ProjectController) GetProject(w http.ResponseWriter, r *http.Request) {
	id, ok := parseProjectID(w, r)
	if !ok {
		return
	}
	project, err := c.projects.FindByID(r.Context(), id)
	if err != nil {
		writeProjectError(w, err)
		return
	}
	writeJSONResponse(w, http.StatusOK, project)
}

func (c *ProjectController) CreateProject(w http.ResponseWriter, r *http.Request) {
	uid := middleware.UIDFromContext(r.Context())
	if uid == "" {
		jsonError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req domain.CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if err := service.ValidateProjectRequest(&req); err != nil {
		jsonError(w, http.StatusBadRequest, err.Error())
		return
	}
	project, err := c.projects.Create(r.Context(), &req, uid)
	if err != nil {
		writeProjectError(w, err)
		return
	}
	writeJSONResponse(w, http.StatusCreated, project)
}

func (c *ProjectController) UpdateProject(w http.ResponseWriter, r *http.Request) {
	id, ok := parseProjectID(w, r)
	if !ok || !c.requireOwner(w, r, id) {
		return
	}
	var updates domain.UpdateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		jsonError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	project, err := c.projects.Update(r.Context(), id, &updates)
	if err != nil {
		writeProjectError(w, err)
		return
	}
	writeJSONResponse(w, http.StatusOK, project)
}

func (c *ProjectController) DeleteProject(w http.ResponseWriter, r *http.Request) {
	id, ok := parseProjectID(w, r)
	if !ok || !c.requireOwner(w, r, id) {
		return
	}
	if err := c.projects.Delete(r.Context(), id); err != nil {
		writeProjectError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func ExtractBearerToken(header string) string {
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok {
		return ""
	}
	return strings.TrimSpace(token)
}
