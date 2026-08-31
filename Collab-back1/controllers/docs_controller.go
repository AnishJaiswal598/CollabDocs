package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"collabDocs/api"
	"collabDocs/ent/document"
	"collabDocs/middleware"
	"collabDocs/models"

	"github.com/google/uuid"
)

func MeDocsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.GetUserID(r.Context())

	if !ok || userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	ctx := context.Background()
	docs, err := models.EntClient.Document.Query().Where(document.OwnerIDEQ(userID)).All(ctx)
	if err != nil {
		http.Error(w, "failed to load documents", http.StatusInternalServerError)
		return
	}

	resp := make([]api.DocumentResponse, 0, len(docs))
	for _, d := range docs {
			resp = append(resp, api.DocumentResponse{ID: d.ID, Title: d.Title, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt})
	}
	writeJSON(w, http.StatusOK, resp)
}

func CreateRoomHandler(w http.ResponseWriter, r *http.Request) {
	// CreateRoomHandler now only persists a Document (room) in the database
	// and returns the created document ID. It does NOT create an in-memory
	// Hub room — activation into the Hub happens when a user joins.
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	fmt.Println(userID,ok)
	if !ok || userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Title string `json:"title"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(req.Title)
	fmt.Println("Title",title)
	if title == "" {
		http.Error(w, "missing title", http.StatusBadRequest)
		return
	}

	// generate server-side ID (UUID)
	id := strings.ReplaceAll(uuid.New().String(), "-", "")

	ctx := context.Background()
	d, err := models.EntClient.Document.Create().
		SetID(id).
		SetOwnerID(userID).
		SetTitle(title).
		Save(ctx)
	if err != nil {
		http.Error(w, "failed to create document", http.StatusInternalServerError)
		return
	}

	// return created document info; frontend can call JoinRoom separately to activate the Hub room
	writeJSON(w, http.StatusCreated, api.DocumentResponse{ID: d.ID, Title: d.Title, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt})
}

