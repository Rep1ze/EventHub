package main

import (
	"context"
	"event-service/internal/config"
	"event-service/internal/handler"
	"event-service/internal/repository"
	"event-service/internal/service"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/cors"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(context.Background()); err != nil {
		log.Fatal(err)
	}

	repo := repository.New(pool)
	svc := service.New(repo)
	h := handler.New(svc)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/events", h.List)
	mux.HandleFunc("POST /api/events", h.Create)

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"http://localhost:5173", "http://localhost:8000"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type"},
	})
	log.Printf("сервер стартанул на порту :%s", cfg.Port)

	log.Fatal(http.ListenAndServe(":"+cfg.Port, c.Handler(mux)))

}
