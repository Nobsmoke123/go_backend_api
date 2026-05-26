package handlers

import (
	"net/http"

	"github.com/Nobsmoke123/go-backend-api/internals/middleware"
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
	userId := c.MustGet(middleware.UserIDKey).(int)
	
	projects, err := h.service.GetProjects(
		c.Request.Context(),
		userId,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch projects.",
			"stack": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, projects)
}

func (h *ProjectHandler) CreateProject(c *gin.Context) {
	var request models.CreateProjectRequest

	userId := c.MustGet(middleware.UserIDKey).(int)

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	project, err := h.service.CreateProject(
		c.Request.Context(),
		userId,
		request,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create project.",
			"stack": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, project)
}
