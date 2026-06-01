package main

import (
	"log"
	"net/http"

	"github.com/mnhsh/drawable/internal/handler"
)

func main() {
	http.HandleFunc("/ws", handler.Echo)
	http.Handle("/", http.FileServer(http.Dir("./frontend")))

	log.Println("Server running on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
