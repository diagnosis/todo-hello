package router

import (
	"todo-api/internal/config"
	"todo-api/internal/handler"
	"todo-api/pkg/middleware"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type Router struct {
	authHandler *handler.AuthHandler
	taskHandler *handler.TaskHandler
	userHandler *handler.UserHandler
	authMW      *middleware.AuthMiddleware
	config      *config.Config
}

func NewRouter(
	authHandler *handler.AuthHandler,
	taskHandler *handler.TaskHandler,
	userHandler *handler.UserHandler,
	authMW *middleware.AuthMiddleware,
	config *config.Config,
) *Router {
	return &Router{
		authHandler: authHandler,
		taskHandler: taskHandler,
		userHandler: userHandler,
		authMW:      authMW,
		config:      config,
	}
}

func (rt *Router) Setup() *chi.Mux {
	r := chi.NewRouter()

	// Middleware
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://127.0.0.1:3000", "http://localhost:5173", "http://127.0.0.1:5173"},
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Health check
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Public routes
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", rt.authHandler.Register)
		r.Post("/login", rt.authHandler.Login)
		r.Post("/refresh", rt.authHandler.Refresh)
		r.Post("/logout", rt.authHandler.Logout)
	})

	// Public task reads
	r.Route("/tasks", func(r chi.Router) {
		r.Get("/", rt.taskHandler.ListTasks)
		r.Get("/{id}", rt.taskHandler.GetTask)
	})

	// Protected routes
	r.Route("/api", func(r chi.Router) {
		r.Use(rt.authMW.Authenticate)

		// User routes
		r.Get("/me", rt.userHandler.GetMe)

		// Task management
		r.Route("/tasks", func(r chi.Router) {
			r.Post("/", rt.taskHandler.CreateTask)
			r.Patch("/{id}", rt.taskHandler.UpdateTask)
			r.Delete("/{id}", rt.taskHandler.DeleteTask)

			// Task workflow
			r.Patch("/{id}/assign", rt.taskHandler.AssignTask)
			r.Patch("/{id}/transition", rt.taskHandler.TransitionTask)
			r.Post("/{id}/approve", rt.taskHandler.ApproveTask)
			r.Post("/{id}/reject", rt.taskHandler.RejectTask)
		})

		// Admin routes
		r.Route("/admin", func(r chi.Router) {
			r.Use(rt.authMW.RequireAdmin)
			r.Post("/users/{id}/role", rt.userHandler.SetUserRole)
		})
	})

	return r
}