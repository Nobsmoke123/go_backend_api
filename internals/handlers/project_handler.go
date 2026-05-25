package handlers

import (
	"net/http"

	"github.com/Nobsmoke123/go-backend-api/internals/models"
	"github.com/Nobsmoke123/go-backend-api/internals/services"
	"github.com/gin-gonic/gin"
)

type ProjectHandler struct {
	service *services.ProjectService
}

func NewProjectHandler(service *services.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		service: service,
	}
}

func (h *ProjectHandler) GetProjects(c *gin.Context) {
	projects := h.service.GetProjects()
	c.JSON(http.StatusOK, projects)
}

func (h *ProjectHandler) CreateProject(c *gin.Context) {
	var request models.CreateProjectRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	project := h.service.CreateProject(request)

	c.JSON(http.StatusCreated, project)
}
