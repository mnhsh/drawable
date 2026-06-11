package main

import (
	"log"
	"net/http"

	"github.com/mnhsh/drawable/internal/game"
	"github.com/mnhsh/drawable/internal/handler"
)

func main() {
	hub := game.NewHub()
	go hub.Run()

	http.HandleFunc("/ws", handler.Echo(hub))
	http.Handle("/", http.FileServer(http.Dir("./frontend")))

	log.Println("Server running on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
