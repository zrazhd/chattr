package websocket

import (
	"log"

	"chattr/internal/domain"
)

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Offline <- c
		c.conn.Close()
	}()
	for {
		var message domain.Message
		err := c.conn.ReadJSON(&message)
		if err != nil {
			log.Printf("cannot get message from client: %s", c.UserID)
			return
		}
		c.Hub.Broadcast <- &message
	}
}

func (c *Client) WritePump() {
	defer c.conn.Close()
	for {
		message, ok := <-c.send
		if !ok {
			log.Printf("cannot get message from: %s", c.UserID)
			return
		}
		err := c.conn.WriteJSON(message)
		if err != nil {
			log.Printf("cannot write message to %s", c.UserID)
		}
	}
}
