package main

import (
	"log"
	"net/http"

	"github.com/diagnosis/todo-hello/config"
	"github.com/diagnosis/todo-hello/repo"
	"github.com/diagnosis/todo-hello/routes"
)

func main() {
	cfg := config.Load()
	store := repo.NewStore()
	router := routes.SetupRoutes(store)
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
