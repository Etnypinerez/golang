package main

import (
	"log"
	"net/http"
	"time"

	"cat-explorer/internal/config"
	"cat-explorer/internal/database"
	"cat-explorer/internal/server"
	"cat-explorer/internal/services"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("no se pudo inicializar la base de datos: %v", err)
	}
	defer db.Close()

	userService := services.NewUserService(db)
	catService := services.NewCatService(cfg.CatAPIBaseURL, cfg.CatAPIKey, cfg.CatFactsBaseURL, cfg.CatAPITimeout)
	handler := server.New(cfg, userService, catService)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("Cat Explorer (Go) escuchando en http://127.0.0.1:%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("error del servidor HTTP: %v", err)
	}
}
