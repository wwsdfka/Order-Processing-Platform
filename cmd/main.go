package main

import (
	"log"

	"gitlab.com/wwsdfka/TaskFlow/internal/config"
	"gitlab.com/wwsdfka/TaskFlow/internal/server"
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
