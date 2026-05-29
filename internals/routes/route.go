package routes

import (
	"github.com/Nobsmoke123/go-backend-api/internals/config"
	"github.com/Nobsmoke123/go-backend-api/internals/database"
	"github.com/Nobsmoke123/go-backend-api/internals/handlers"
	"github.com/Nobsmoke123/go-backend-api/internals/middleware"
	"github.com/Nobsmoke123/go-backend-api/internals/repositories"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.Engine,
	projectHandler *handlers.ProjectHandler,
	authHandler *handlers.AuthHandler,
	config *config.Config,
) {
	client, err := database.NewRedisClient(config)

	if err != nil {
		panic(err) 
	}

	tokenRepository := repositories.NewRedisTokenRepository(client)
	authMiddleware := middleware.NewAuthMiddleware(config, tokenRepository)

	v1 := router.Group("/api/v1")
	auth := v1.Group("/auth")
	{

		auth.POST("/login", authHandler.Login)
		auth.POST("/register", authHandler.Register)
		auth.POST("/refresh", authHandler.RefreshToken)

		protected := v1.Group("/")
		protected.Use(authMiddleware.Handle())
		{
			protected.GET("/projects", projectHandler.GetProjects)
			protected.POST("/projects", projectHandler.CreateProject)
			protected.POST("/logout", authHandler.Logout)
		}

		router.GET("/health", handlers.HealthCheck)
	}
}
