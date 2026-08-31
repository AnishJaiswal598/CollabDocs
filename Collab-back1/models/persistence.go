package models

import (
	"context"
	"fmt"

	"collabDocs/ent/document"
	"collabDocs/ent/documentevent"
)

// LoadRoomHistory loads ordered history for a document from the DB.
// It returns the slice of raw message bytes in chronological order.
func LoadRoomHistory(docID string) [][]byte {
	if EntClient == nil {
		fmt.Printf("Ent client not initialized; returning empty history for %s\n", docID)
		return nil
	}
	ctx := context.Background()
	events, err := EntClient.DocumentEvent.
		Query().
		Where(documentevent.DocumentIDEQ(docID)).
		Order(documentevent.ByCreatedAt()).
		All(ctx)
	if err != nil {
		fmt.Printf("Error querying history for %s: %v\n", docID, err)
		return nil
	}

	history := make([][]byte, 0, len(events))
	for _, e := range events {
		if e.Payload == nil {
			continue
		}
		history = append(history, e.Payload)
	}
	return history
}

func EnsureDocumentExists(ctx context.Context, docID string) error {
	if EntClient == nil {
		return fmt.Errorf("Ent client not initialized")
	}
	exists, err := EntClient.Document.
		Query().
		Where(document.IDEQ(docID)).
		Exist(ctx)
	if err != nil {
		return fmt.Errorf("checking document existence: %w", err)
	}
	if exists {
		return nil
	}
	_, err = EntClient.Document.Create().SetID(docID).Save(ctx)
	if err != nil {
		return fmt.Errorf("creating document record: %w", err)
	}
	return nil
}

// AppendRoomLog persists a new document event into the DB.
func AppendRoomLog(docID string, message []byte) error {
	if EntClient == nil {
		return fmt.Errorf("Ent client not initialized")
	}
	ctx := context.Background()
	if err := EnsureDocumentExists(ctx, docID); err != nil {
		return err
	}
	if _, err := EntClient.DocumentEvent.Create().
		SetDocumentID(docID).
		SetPayload(message).
		Save(ctx); err != nil {
		return err
	}
	return nil
}
