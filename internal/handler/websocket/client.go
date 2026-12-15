package websocket

import (
	"chattr/internal/domain"

	"github.com/gorilla/websocket"
)

type Client struct {
	UserID string
	Hub    *Hub
	conn   *websocket.Conn
	send   chan *domain.Message
}
