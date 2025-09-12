package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/diagnosis/todo-hello/pkg/config"
	"github.com/diagnosis/todo-hello/pkg/db"
	"github.com/diagnosis/todo-hello/pkg/repo"
	"github.com/diagnosis/todo-hello/pkg/repo/task"
	"github.com/diagnosis/todo-hello/pkg/repo/user"
	"github.com/diagnosis/todo-hello/pkg/routes"
)

func main() {
	cfg := config.Load("dev")
	//store := repo.NewStore()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool := db.NewDB(ctx, cfg.DatabaseURL).Pool
	defer pool.Close()
	taskStore := task.NewPGStore(pool)
	userStore := user.NewPGStore(pool)
	refreshStore := user.NewPGRefreshRepo(pool)
	appRepo := repo.NewAppRepo(taskStore, userStore, refreshStore)
	router := routes.SetupRoutes(appRepo)
	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}
	log.Println("starting server on port--", cfg.Addr)
	err := server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
