package routes

import (
	"github.com/Nobsmoke123/go-backend-api/internals/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.Engine, 
	projectHandler *handlers.ProjectHandler, 
	authHandler *handlers.AuthHandler,
	) {

		api := router.Group("/api") 
		{
			projects := api.Group("/projects")
			{
				projects.GET("", projectHandler.GetProjects)
				projects.POST("", projectHandler.CreateProject)
			}

			auth := api.Group("/auth")
			{
				auth.POST("/login", authHandler.Login)
				auth.POST("/register", authHandler.Register)
			}

			api.GET("/health", handlers.HealthCheck)

			// protected := api.Group("/")
			// protected.Use(middleware.LoggingMiddleware())
		}
}
