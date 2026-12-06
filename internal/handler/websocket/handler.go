package websocket

import (
	"log"
	"net/http"

	"chattr/internal/usecase"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type wsHandler struct {
	usecase *usecase.UserUsecase
}

func (h *Hub) serveHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Cannot connect to websocket")
	}
	defer conn.Close()

	client := &Client{
		Hub:    h,
		UserID: "1",
		conn:   conn,
		send:   make(chan []byte),
	}
	h.Online <- client

	go client.ReadPump()
	client.WritePump()
}
