package main

import (
	"github.com/Nobsmoke123/go-backend-api/internals/database"
	"github.com/Nobsmoke123/go-backend-api/internals/handlers"
	"github.com/Nobsmoke123/go-backend-api/internals/repositories"
	"github.com/Nobsmoke123/go-backend-api/internals/routes"
	"github.com/Nobsmoke123/go-backend-api/internals/services"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	db, err := database.NewPostgresConnection()

	if err != nil {
		panic(err)
	}

	// Create the project repository instance.
	projectRepository := repositories.NewPostgreProjectRepository(db)

	// Create service instance and pass the repository instance to it.
	projectService := services.NewProjectService(projectRepository)

	// Create handler instance and pass the service instance to it.
	projectHandler := handlers.NewProjectHandler(projectService)

	// Register the routes and pass the handler instance to it as well as the router.
	routes.RegisterRoutes(router, projectHandler)

	router.Run(":8000")
}
