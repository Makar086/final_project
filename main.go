package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"go_final_project/pkg/db"
)

func main() {
	dbFile := "scheduler.db"
	
	if err := db.Init(dbFile); err != nil {
		log.Fatalf("Ошибка инициализации базы данных: %v", err)
	}
	defer db.DB.Close()
	port := "7540"

	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		port = envPort
	}

	webDir := "./web"

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Сервер запущен на порту %s", port)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Ошибка при запуске сервера: %v", err)
	}
}