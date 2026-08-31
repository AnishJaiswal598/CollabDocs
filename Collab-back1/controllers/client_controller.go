package controllers

import (
	"fmt"

	"github.com/gorilla/websocket"
)

type client struct {
	id   string
	conn *websocket.Conn
	send chan []byte
}

func (c *client) writePump() {
	for msg := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			fmt.Println("Error writing message to", c.id, ":", err)
			return
		}
	}
}
