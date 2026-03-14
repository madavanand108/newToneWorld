package handlers

import (
	"log"
	"net/http"
	"vitality-pulse/internal/ws"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // In production, check origin properly
	},
}

var globalHub *ws.Hub

func SetGlobalHub(h *ws.Hub) {
	globalHub = h
	notificationService.SetHub(h)
}

func ServeWS(c *gin.Context) {
	userID := c.GetInt64("user_id")

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println(err)
		return
	}

	client := &ws.Client{
		Hub:    globalHub,
		Conn:   conn,
		Send:   make(chan []byte, 256),
		UserID: userID,
	}

	client.Hub.RegisterClient(client)

	// Start reader and writer
	go client.WritePump()
	go client.ReadPump()
}
