package controllers

import (
	"sync"

	"collabDocs/models"
)

// Hub manages rooms.
type Hub struct {
	rooms map[string]*Room
	mutex sync.Mutex
}

func NewHub() *Hub {
	return &Hub{rooms: make(map[string]*Room)}
}

func (h *Hub) createRoom(roomID string) *Room {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if room, ok := h.rooms[roomID]; ok {
		return room
	}
	room := newRoom(roomID, models.LoadRoomHistory(roomID))
	h.rooms[roomID] = room
	return room
}

func (h *Hub) getRoom(roomID string) *Room {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return h.rooms[roomID]
}

func (h *Hub) removeClient(docID, clientID string) {
	h.mutex.Lock()
	room, ok := h.rooms[docID]
	if !ok {
		h.mutex.Unlock()
		return
	}

	room.mutex.Lock()
	delete(room.clients, clientID)
	empty := len(room.clients) == 0
	if empty {
		delete(h.rooms, docID)
	}
	room.mutex.Unlock()
	h.mutex.Unlock()
}
