package main

import (
	"github.com/Nobsmoke123/go-backend-api/internals/handlers"
	"github.com/Nobsmoke123/go-backend-api/internals/repositories"
	"github.com/Nobsmoke123/go-backend-api/internals/routes"
	"github.com/Nobsmoke123/go-backend-api/internals/services"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	projectRepository := repositories.NewInMemoryProjectRepository()

	projectService := services.NewProjectService(projectRepository)

	projectHandler := handlers.NewProjectHandler(projectService)

	routes.RegisterRoutes(router, projectHandler)

	router.Run(":8000")
}
