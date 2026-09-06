package controllers

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"

	"collabDocs/middleware"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return IsAllowedOrigin(r.Header.Get("Origin"))
	},
}

// WSHandler returns an http.HandlerFunc that serves websocket connections bound to the hub.
func (h *Hub) WSHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := middleware.GetUserID(r.Context())
		if !ok || userID == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		docID := strings.TrimSpace(r.URL.Query().Get("room"))
		if docID == "" {
			docID = strings.TrimSpace(r.URL.Query().Get("doc"))
		}
		if docID == "" {
			http.Error(w, "missing room query parameter", http.StatusBadRequest)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			fmt.Println("Error upgrading:", err)
			return
		}

		id := newClientID()
		c := &client{id: id, conn: conn, send: make(chan []byte, 16)}

		room := h.getRoom(docID)
		if room == nil {
			room = h.createRoom(docID)
		}

		history, firstClient := room.addClientAndGetHistory(c)
		if firstClient {
			if err := h.subscribeRoom(context.Background(), docID); err != nil {
				room.removeClient(id)
				conn.Close()
				http.Error(w, "failed to subscribe to document updates", http.StatusServiceUnavailable)
				return
			}
		}

		for _, msg := range history {
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				fmt.Println("Error sending history to", id, ":", err)
				conn.Close()
				return
			}
		}

		fmt.Printf("client connected: %s in doc %s by user %s\n", id, docID, userID)

		defer func() {
			h.removeClient(docID, id)
			close(c.send)
			conn.Close()
			fmt.Printf("client disconnected: %s from doc %s\n", id, docID)
		}()

		go c.writePump()

		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				fmt.Println("Error reading message from", id, ":", err)
				break
			}
			fmt.Printf("Received from %s in doc %s: %s\n", id, docID, message)
			room.broadcast(id, message)
		}
	}
}

var nextClientID uint64

func newClientID() string {
	return fmt.Sprintf("%d", atomic.AddUint64(&nextClientID, 1))
}
