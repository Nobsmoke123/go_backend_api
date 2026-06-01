package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Nobsmoke123/go-backend-api/internals/config"
	"github.com/Nobsmoke123/go-backend-api/internals/database"
	"github.com/Nobsmoke123/go-backend-api/internals/events"
	"github.com/Nobsmoke123/go-backend-api/internals/handlers"
	"github.com/Nobsmoke123/go-backend-api/internals/logger"
	"github.com/Nobsmoke123/go-backend-api/internals/middleware"
	"github.com/Nobsmoke123/go-backend-api/internals/outbox"
	"github.com/Nobsmoke123/go-backend-api/internals/queues"
	"github.com/Nobsmoke123/go-backend-api/internals/repositories"
	"github.com/Nobsmoke123/go-backend-api/internals/routes"
	"github.com/Nobsmoke123/go-backend-api/internals/services"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.New()

	router.Use(
		middleware.RequestIDMiddleware(),
		middleware.LoggingMiddleware(),
	)

	config := config.LoadConfig()

	logger.InitLogger()

	db, err := database.NewPostgresConnection()

	if err != nil {
		panic(err)
	}

	client, err := database.NewRedisClient(config)

	if err != nil {
		panic(err)
	}

	// Event Bus
	bus := events.NewEventBus()
	bus.Subscribe("user_registered", events.WelcomeEmailHandler)
	bus.Subscribe("user_registered", events.AuditHandler)
	bus.Subscribe("user_registered", events.AnalyticsHandler)

	// Create the project repository instance.
	redisQueue := queues.NewRedisQueue(client)
	worker := queues.NewWorker(redisQueue)
	worker.Start(context.Background())

	projectRepository := repositories.NewPostgreProjectRepository(db)
	authRepository := repositories.NewPostgresUserRepository(db)
	redisRepository := repositories.NewRedisSessionRepository(client)
	outboxRepository := repositories.NewOutboxPostgresRepository(db)

	userRepository := repositories.NewPostgresUserRepository(db)

	tokenRepository := repositories.NewRedisTokenRepository(client)

	// Create a context with a cancel method.
	ctx, cancel := context.WithCancel(context.Background())
	outboxWorker := outbox.NewOutboxWorker(bus, *outboxRepository)
	outboxWorker.Start(ctx)

	defer cancel()

	// Create service instance and pass the repository instance to it.
	projectService := services.NewProjectService(projectRepository)

	authService := services.NewAuthService(
		authRepository,
		tokenRepository,
		redisRepository,
		redisQueue,
		bus,
		config.JWTSecret,
	)

	userService := services.NewUserService(userRepository)

	// Create handler instance and pass the service instance to it.
	projectHandler := handlers.NewProjectHandler(projectService)
	authHandler := handlers.NewAuthHandler(authService, config)
	userHandler := handlers.NewUserHandler(userService)

	// Register the routes and pass the handler instance to it as well as the router.
	routes.RegisterRoutes(router, projectHandler, authHandler, userHandler, config)

	// router.Run(config.Port)

	server := &http.Server{
		Addr:              ":" + config.Port,
		Handler:           router,
		ReadTimeout:       5 * time.Second,   // Limits the time allowed to read request
		WriteTimeout:      10 * time.Second,  // Limits response write durations to 10 * time.Second
		IdleTimeout:       120 * time.Second, // Keep-alive connections to prevent connection exhaustion prevention and also for resource management
		ReadHeaderTimeout: 2 * time.Second,
	}

	// Start the job queue
	queues.StartWorker()

	// start goroutine
	go func() {
		log.Printf("Server running on port %s\n", config.Port)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v\n", err)
		}
	}()

	gracefulShutdown(server, db)
}

func gracefulShutdown(server *http.Server, db *sql.DB) {

	quit := make(chan os.Signal, 1)

	// These are operating system shutdown signals. examples includes Ctrl+C, Docker stop, Kubernetes pod termination.
	signal.Notify(
		quit,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	<-quit //receiving or awaiting signal to shutdown server. This blocks execution at this point until an interrupt signal is sent by the OS.

	log.Println("Shutting down server...")

	// Prevents shutdown from hanging forever. If shutdown exceeds timeout, force termination occurs.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	defer cancel()

	// server.Shutdown() stops accepting new requests, and waits for active requests to finish.
	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown.", err)
	}

	if err := db.Close(); err != nil {
		log.Printf("Failed to close database: %v\n", err)
	}
	log.Println("Database closed successfully.")

	log.Println("Server exited cleanly.")
}
