package controllers

import (
	"context"
	"fmt"
	"sync"

	"collabDocs/models"
)

// Hub manages rooms.
type Hub struct {
	rooms      map[string]*Room
	subscribed map[string]bool
	mutex      sync.Mutex
	redis      *redisHub
}

func NewHub(ctx context.Context) (*Hub, error) {
	redis, err := newRedisHub(ctx)
	if err != nil {
		return nil, err
	}

	hub := &Hub{
		rooms:      make(map[string]*Room),
		subscribed: make(map[string]bool),
		redis:      redis,
	}
	go hub.consumeRedisMessages(ctx)
	return hub, nil
}

func (h *Hub) Close() error {
	return h.redis.close()
}

func (h *Hub) subscribeRoom(ctx context.Context, roomID string) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if h.subscribed[roomID] {
		return nil
	}
	if err := h.redis.subscribe(ctx, roomID); err != nil {
		return err
	}
	h.subscribed[roomID] = true
	return nil
}

func (h *Hub) unsubscribeRoom(ctx context.Context, roomID string) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if !h.subscribed[roomID] {
		return nil
	}
	if err := h.redis.unsubscribe(ctx, roomID); err != nil {
		return err
	}
	delete(h.subscribed, roomID)
	return nil
}

func (h *Hub) consumeRedisMessages(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case message, ok := <-h.redis.messages:
			if !ok {
				return
			}

			roomMessage, err := decodeRedisRoomMessage(message.Payload)
			if err != nil {
				fmt.Println("Error decoding Redis room message:", err)
				continue
			}
			if roomMessage.InstanceID == h.redis.instanceID {
				continue
			}

			room := h.getRoom(roomMessage.RoomID)
			if room == nil {
				continue
			}
			room.broadcastRemote(roomMessage.Message)
		}
	}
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

	if empty {
		if err := h.redis.unsubscribe(context.Background(), docID); err != nil {
			fmt.Printf("Error unsubscribing from Redis room %s: %v\n", docID, err)
		} else {
			delete(h.subscribed, docID)
		}
	}
	h.mutex.Unlock()
}
