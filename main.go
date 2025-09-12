package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"todo-api/internal/config"
	"todo-api/internal/database"
	"todo-api/internal/handler"
	"todo-api/internal/repository"
	"todo-api/internal/repository/postgres"
	"todo-api/internal/router"
	"todo-api/internal/service"
	"todo-api/pkg/middleware"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Setup database connection
	ctx := context.Background()
	pool, err := database.NewConnection(ctx, cfg.Database.URL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Initialize repositories
	repos := repository.Repositories{
		Task:         postgres.NewTaskRepository(pool),
		User:         postgres.NewUserRepository(pool),
		RefreshToken: postgres.NewRefreshTokenRepository(pool),
	}

	// Initialize services
	authService := service.NewAuthService(repos.User, repos.RefreshToken, cfg)
	taskService := service.NewTaskService(repos.Task, repos.User)
	userService := service.NewUserService(repos.User)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	taskHandler := handler.NewTaskHandler(taskService)
	userHandler := handler.NewUserHandler(userService)

	// Initialize middleware
	authMW := middleware.NewAuthMiddleware(authService)

	// Setup router
	rt := router.NewRouter(authHandler, taskHandler, userHandler, authMW, cfg)
	r := rt.Setup()

	// Setup server
	server := &http.Server{
		Addr:         cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		<-c

		log.Println("Shutting down server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("Error during server shutdown: %v", err)
		}
	}()

	log.Printf("Server starting on %s (env: %s)", cfg.Server.Port, cfg.Server.Env)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed to start: %v", err)
	}

	log.Println("Server stopped")
}