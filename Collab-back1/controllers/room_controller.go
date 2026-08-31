package controllers

import (
	"fmt"
	"sync"

	"collabDocs/models"
)

type Room struct {
	docID   string
	clients map[string]*client
	history [][]byte
	mutex   sync.Mutex
}

func newRoom(docID string, history [][]byte) *Room {
	return &Room{
		docID:   docID,
		clients: make(map[string]*client),
		history: history,
	}
}

func (r *Room) addClientAndGetHistory(c *client) [][]byte {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	historyCopy := make([][]byte, len(r.history))
	for i, msg := range r.history {
		copyMsg := make([]byte, len(msg))
		copy(copyMsg, msg)
		historyCopy[i] = copyMsg
	}

	r.clients[c.id] = c
	return historyCopy
}

func (r *Room) removeClient(id string) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	delete(r.clients, id)
}

func (r *Room) broadcast(senderID string, message []byte) {
	r.mutex.Lock()
	r.history = append(r.history, message)

	clients := make([]*client, 0, len(r.clients))
	for id, c := range r.clients {
		if id == senderID {
			continue
		}
		clients = append(clients, c)
	}
	r.mutex.Unlock()

	if err := models.AppendRoomLog(r.docID, message); err != nil {
		fmt.Printf("Error appending message for %s: %v\n", r.docID, err)
	}

	for _, c := range clients {
		select {
		case c.send <- message:
		default:
			fmt.Printf("Dropping message to %s in doc %s: send channel full\n", c.id, r.docID)
		}
	}
}
