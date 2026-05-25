package routes

import (
	"github.com/Nobsmoke123/go-backend-api/internals/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, projectHandler *handlers.ProjectHandler) {
	router.GET("/projects", projectHandler.GetProjects)
	router.GET("/health", handlers.HealthCheck)
	router.POST("/projects", projectHandler.CreateProject)
}
