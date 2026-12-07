package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/TanmayChaurasia24/olx-api/internal/config"
	"github.com/TanmayChaurasia24/olx-api/internal/db"
	"github.com/TanmayChaurasia24/olx-api/internal/handlers"
)

func main() {
	cfg := config.MustLoad()
	_, err := db.Connect(cfg.DatabaseUrl)
	if err != nil {
		log.Fatalf("main.db.connect: %v", err)
	}

	fmt.Println("starting the server....")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handlers.Health)

	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(fmt.Sprintf("Error starting server: %s", err))
	}

}
