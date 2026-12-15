package websocket

import "chattr/internal/domain"

type Hub struct {
	Rooms     map[string]map[*Client]bool
	Clients   map[*Client]bool
	Online    chan *Client
	Offline   chan *Client
	Broadcast chan *domain.Message
}

func NewHub() *Hub {
	return &Hub{
		Rooms:     make(map[string]map[*Client]bool),
		Clients:   make(map[*Client]bool),
		Online:    make(chan *Client),
		Offline:   make(chan *Client),
		Broadcast: make(chan *domain.Message),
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
			for client := range h.Rooms[message.ChatID] {
				client.send <- message
			}
		}
	}
}
