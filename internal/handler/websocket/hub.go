package websocket

type Hub struct {
	Clients   map[*Client]bool
	Online    chan *Client
	Offline   chan *Client
	Broadcast chan []byte
}

func NewHub() *Hub {
	return &Hub{
		Clients:   make(map[*Client]bool),
		Online:    make(chan *Client),
		Offline:   make(chan *Client),
		Broadcast: make(chan []byte),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Online:
			h.Clients[client] = true
		case client := <-h.Offline:
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				close(client.send)
			}
		case message := <-h.Broadcast:
			for client := range h.Clients {
				client.send <- message
			}
		}
	}
}
