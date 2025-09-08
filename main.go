package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/diagnosis/todo-hello/config"
	"github.com/diagnosis/todo-hello/db"
	"github.com/diagnosis/todo-hello/repo"
	"github.com/diagnosis/todo-hello/routes"
)

func main() {
	cfg := config.Load("dev")
	//store := repo.NewStore()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool := db.NewDB(ctx, cfg.DatabaseURL).Pool
	defer pool.Close()
	pgstore := repo.NewPGStore(pool)
	router := routes.SetupRoutes(pgstore)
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
