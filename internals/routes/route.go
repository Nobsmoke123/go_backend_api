package routes

import (
	"github.com/Nobsmoke123/go-backend-api/internals/auth"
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
	userHandler *handlers.UserHandler,
	config *config.Config,
) {
	client, err := database.NewRedisClient(config)

	if err != nil {
		panic(err)
	}

	tokenRepository := repositories.NewRedisTokenRepository(client)
	authMiddleware := middleware.NewAuthMiddleware(config, tokenRepository)

	v1 := router.Group("/api/v1")
	authorized := v1.Group("/auth")

	{

		authorized.POST("/login", authHandler.Login)
		authorized.POST("/register", authHandler.Register)
		authorized.POST("/refresh", authHandler.RefreshToken)

		protectedAuth := authorized.Group("/")
		protectedAuth.Use(authMiddleware.Handle())

		{
			protectedAuth.POST("/logout", authHandler.Logout)
		}

		protected := v1.Group("/")
		protected.Use(authMiddleware.Handle())

		{
			protected.GET("/projects", projectHandler.GetProjects)
			protected.GET("/projects/:id", projectHandler.GetProject)
			protected.POST("/projects", projectHandler.CreateProject)
			protected.DELETE("/projects/:id", projectHandler.DeleteProject)
			protected.PATCH("/projects/:id", projectHandler.UpdateProject)

			admin := protected.Group("/admin")
			admin.Use(middleware.RequireRole(auth.RoleAdmin))

			{
				admin.GET("/users", userHandler.ListUsers)
				admin.GET("/users/:id", userHandler.GetUser)
			}
		}

		router.GET("/health", handlers.HealthCheck)
	}
}
