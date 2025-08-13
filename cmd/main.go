package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/wwsdfka/OrderProcessingPlatform/config"
	"github.com/wwsdfka/OrderProcessingPlatform/internal/handler"
	"github.com/wwsdfka/OrderProcessingPlatform/internal/repository"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	db, err := sqlx.Connect("postgres", fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DB.Host, cfg.DB.Port, cfg.DB.User, cfg.DB.Password, cfg.DB.Name,
	))
	if err != nil {
		panic(err)
	}

	repo := repository.New(db)
	handler := handler.New(repo)

	r := chi.NewRouter()
	r.Post("/orders", handler.Create)

	fmt.Printf("Server started on %s\n", cfg.Server.Port)
	http.ListenAndServe(cfg.Server.Port, r)
}
