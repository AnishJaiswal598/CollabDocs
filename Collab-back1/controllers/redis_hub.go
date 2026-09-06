package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const redisRoomChannelPrefix = "collabdocs:room:"

type redisRoomMessage struct {
	InstanceID string `json:"instance_id"`
	RoomID     string `json:"room_id"`
	Message    []byte `json:"message"`
}

type redisHub struct {
	client     *redis.Client
	pubsub     *redis.PubSub
	instanceID string
	messages   <-chan *redis.Message
}

func newRedisHub(ctx context.Context) (*redisHub, error) {
	redisURL := strings.TrimSpace(os.Getenv("REDIS_URL"))
	if redisURL == "" {
		redisURL = "redis://localhost:6379/0"
	}

	options, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse REDIS_URL: %w", err)
	}

	client := redis.NewClient(options)
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("connect to Redis: %w", err)
	}

	instanceID, err := os.Hostname()
	if err != nil || strings.TrimSpace(instanceID) == "" {
		instanceID = "backend"
	}
	instanceID = fmt.Sprintf("%s-%d", instanceID, time.Now().UnixNano())

	pubsub := client.Subscribe(ctx)
	messages := pubsub.Channel(redis.WithChannelHealthCheckInterval(30 * time.Second))

	return &redisHub{
		client:     client,
		pubsub:     pubsub,
		instanceID: instanceID,
		messages:   messages,
	}, nil
}

func (r *redisHub) close() error {
	if err := r.pubsub.Close(); err != nil {
		_ = r.client.Close()
		return err
	}
	return r.client.Close()
}

func (r *redisHub) subscribe(ctx context.Context, roomID string) error {
	return r.pubsub.Subscribe(ctx, redisRoomChannelPrefix+roomID)
}

func (r *redisHub) unsubscribe(ctx context.Context, roomID string) error {
	return r.pubsub.Unsubscribe(ctx, redisRoomChannelPrefix+roomID)
}

func (r *redisHub) publish(ctx context.Context, roomID string, message []byte) error {
	payload, err := json.Marshal(redisRoomMessage{
		InstanceID: r.instanceID,
		RoomID:     roomID,
		Message:    message,
	})
	if err != nil {
		return fmt.Errorf("encode Redis room message: %w", err)
	}

	return r.client.Publish(ctx, redisRoomChannelPrefix+roomID, payload).Err()
}

func decodeRedisRoomMessage(payload string) (redisRoomMessage, error) {
	var message redisRoomMessage
	if err := json.Unmarshal([]byte(payload), &message); err != nil {
		return redisRoomMessage{}, fmt.Errorf("decode Redis room message: %w", err)
	}
	if message.InstanceID == "" || message.RoomID == "" {
		return redisRoomMessage{}, fmt.Errorf("Redis room message is missing routing metadata")
	}
	return message, nil
}
