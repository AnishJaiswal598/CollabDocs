package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

type jwtClaims struct {
	TokenType string `json:"type"`
	jwt.RegisteredClaims
}

// func GetUserIDFromContext(ctx context.Context) (string, bool) {
// 	userID, ok := ctx.Value(UserIDContextKey).(string)
// 	return userID, ok
// }