package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Hub struct {
	clients      map[*Client]bool
	registered   chan *Client
	unregistered chan *Client
	broadcast    chan []byte
}

func NewHub() *Hub {
	return &Hub{
		clients:      make(map[*Client]bool),
		registered:   make(chan *Client),
		unregistered: make(chan *Client),
		broadcast:    make(chan []byte),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.registered:
			h.clients[client] = true
		case client := <-h.unregistered:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
		case message := <-h.broadcast:
			for client := range h.clients {
				client.send <- message
			}
		}
	}
}

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

func (c *Client) ReadPump() {
	defer func() {
		c.hub.unregistered <- c
		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			log.Println("cannot read a message: ", err)
			break
		}
		c.hub.broadcast <- message
	}
}

func (c *Client) WritePump() {
	defer c.conn.Close()
	for {
		message, ok := <-c.send
		if !ok {
			return
		}
		err := c.conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			log.Println("Error sending message: ", err)
			return
		}
	}
}

func (h *Hub) handleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Error with handshake: ", err)
		return
	}
	client := &Client{
		hub:  h,
		conn: conn,
		send: make(chan []byte),
	}
	h.registered <- client

	go client.WritePump()
	client.ReadPump()
}

func main() {
	hub := NewHub()

	go hub.Run()

	http.HandleFunc("/ws", hub.handleWS)
	log.Println("Server started on :8080")
	http.ListenAndServe(":8080", nil)
}
