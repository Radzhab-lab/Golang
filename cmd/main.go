package main

import (
	"fmt"
	"log"
	"net/http"
	"workspace/internal/handlers"
	"workspace/internal/repository"
)

func main() {
	repo := repository.NewStorage()
	handler := &handlers.Handler{Repo: repo}

	http.HandleFunc("/api/v1/coworkings", handler.GetCoworkingsHandler)

	// Раздача файлов фронтенда
	http.Handle("/", http.FileServer(http.Dir(".")))

	fmt.Println("🚀 WORKSPACE API запущен!")
	fmt.Println("👉 Открой в браузере: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
