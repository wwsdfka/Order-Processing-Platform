package main

import (
	"log"
	"taskflow/internal/config"
	"taskflow/internal/server"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Не удалось загрузить конфиг:", err)
	}

	s := server.New()
	log.Printf("Сервер запущен на :%s", cfg.Port)
	log.Fatal(s.Start(cfg.Port))
}
