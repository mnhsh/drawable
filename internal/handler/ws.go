package handler

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/mnhsh/drawable/internal/game"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func Echo(hub *game.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println("upgrade error:", err)
			return
		}

		client := &game.Client{
			Hub:  hub,
			Conn: conn,
			Send: make(chan []byte),
		}
		hub.Register(client)

		done := make(chan struct{})
		var once sync.Once
		var wg sync.WaitGroup
		wg.Add(2)

		disconnect := func() {
			once.Do(func() {
				conn.Close()
				close(done)
			})
		}

		go func() {
			defer wg.Done()
			defer disconnect()
			for {
				_, message, err := conn.ReadMessage()
				if err != nil {
					log.Println("read error:", err)
					return
				}
				hub.Broadcast(game.Message{Sender: client, Payload: message})
			}
		}()

		go func() {
			defer wg.Done()
			defer disconnect()
			for {
				select {
				case message, ok := <-client.Send:
					if !ok {
						return
					}
					if err := client.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
						log.Println("write error:", err)
						return
					}
				case <-done:
					return
				}
			}
		}()

		wg.Wait()
		hub.Unregister(client)
	}
}
