package handlers

import (
	"net/http"
	"strconv"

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

func (h *ProjectHandler) GetProject(c *gin.Context) {
	userId := c.MustGet(middleware.UserIDKey).(int)

	projectIdParams, ok := c.Params.Get("id")

	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request",
		})

		return
	}

	projectId, err := strconv.Atoi(projectIdParams)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid project id",
		})

		return
	}

	project, err := h.service.GetProject(c.Request.Context(), userId, projectId)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, project)
}

func (h *ProjectHandler) GetProjects(c *gin.Context) {
	userId := c.MustGet(middleware.UserIDKey).(int)

	projects, err := h.service.ListProjects(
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

func (h *ProjectHandler) UpdateProject(c *gin.Context) {
	userId := c.MustGet(middleware.UserIDKey).(int)
	params, ok := c.Params.Get("id")

	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Bad request",
		})

		return
	}

	projectId, err := strconv.Atoi(params)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid projectId",
		})

		return
	}

	var request models.UpdateProjectRequest

	if err = c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	project, err := h.service.UpdateProject(c.Request.Context(), userId, projectId, request)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, project)
}

func (h *ProjectHandler) DeleteProject(c *gin.Context) {
	userId := c.MustGet(middleware.UserIDKey).(int)
	params, ok := c.Params.Get("id")

	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Bad request",
		})

		return
	}

	projectId, err := strconv.Atoi(params)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid projectId",
		})

		return
	}

	result, err := h.service.DeleteProject(c.Request.Context(), userId, projectId)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": result,
	})
}
