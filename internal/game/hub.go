package game

type Client struct {
	Hub  *Hub
	Conn interface{ WriteMessage(int, []byte) error }
	Send chan []byte
}

type Message struct {
	Sender  *Client
	Payload []byte
}

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan Message
	register   chan *Client
	unregister chan *Client
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan Message),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Broadcast(msg Message) {
	h.broadcast <- msg
}

func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
			}

		case msg := <-h.broadcast:
			for client := range h.clients {
				if client == msg.Sender {
					continue
				}
				select {
				case client.Send <- msg.Payload:
				default:
					close(client.Send)
					delete(h.clients, client)
				}
			}
		}
	}
}
