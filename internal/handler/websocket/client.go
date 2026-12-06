package websocket

import "github.com/gorilla/websocket"

type Client struct {
	UserID string
	Hub    *Hub
	conn   *websocket.Conn
	send   chan []byte
}
