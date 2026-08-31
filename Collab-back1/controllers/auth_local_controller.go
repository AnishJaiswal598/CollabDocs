package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"collabDocs/api"
	"collabDocs/ent"
	"collabDocs/ent/user"
	"collabDocs/models"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func RespondWithAuth(w http.ResponseWriter, u *ent.User) {
	access, refresh, err := CreateTokens(u)
	if err != nil {
		http.Error(w, "failed to create auth token", http.StatusInternalServerError)
		return
	}
	// Set refresh token in an HttpOnly cookie for browser clients
	frontend := getEnv("FRONTEND_URL")
	refreshCookie := &http.Cookie{
		Name:     "refresh",
		Value:    refresh,
		HttpOnly: true,
		Path:     "/",
		MaxAge:   7 * 24 * 3600,
		SameSite: http.SameSiteLaxMode,
	}
	if strings.HasPrefix(strings.ToLower(frontend), "https") {
		refreshCookie.Secure = true
	}
	http.SetCookie(w, refreshCookie)

	// Return access token in JSON. Do NOT return refresh token in JSON for browser clients.
	writeJSON(w, http.StatusOK, api.AuthResponse{
		ID:           u.ID,
		Email:        u.Email,
		Name:         u.Name,
		AccessToken:  access,
		RefreshToken: "",
		ExpiresIn:    int64(15 * time.Minute / time.Second),
	})
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req api.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	req.Email = strings.TrimSpace(req.Email)
	req.Name = strings.TrimSpace(req.Name)
	if req.Email == "" || req.Password == "" {
		http.Error(w, "email and password are required", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "failed to hash password", http.StatusInternalServerError)
		return
	}


	ctx := context.Background()
	u, err := models.EntClient.User.Create().
		SetEmail(req.Email).
		SetPasswordHash(string(hash)).
		SetProvider("local").
		SetName(req.Name).
		Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			http.Error(w, "email already exists", http.StatusConflict)
			return
		}
		http.Error(w, "failed to create user", http.StatusInternalServerError)
		return
	}

	RespondWithAuth(w, u)
}

func RegisterResponse(w http.ResponseWriter, u *ent.User) {
	access, refresh, err := CreateTokens(u)
	if err != nil {
		http.Error(w, "failed to create auth token", http.StatusInternalServerError)
		return
	}
	// Set refresh cookie for browser clients
	frontend := getEnv("FRONTEND_URL")
	refreshCookie := &http.Cookie{
		Name:     "refresh",
		Value:    refresh,
		HttpOnly: true,
		Path:     "/",
		MaxAge:   7 * 24 * 3600,
		SameSite: http.SameSiteLaxMode,
	}
	if strings.HasPrefix(strings.ToLower(frontend), "https") {
		refreshCookie.Secure = true
	}
	http.SetCookie(w, refreshCookie)

	// Return access token but omit refresh in JSON for browser clients
	writeJSON(w, http.StatusCreated, api.AuthResponse{
		ID:           u.ID,
		Email:        u.Email,
		Name:         u.Name,
		AccessToken:  access,
		RefreshToken: "",
		ExpiresIn:    int64(15 * time.Minute / time.Second),
	})
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req api.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	req.Email = strings.TrimSpace(req.Email)
	if req.Email == "" || req.Password == "" {
		http.Error(w, "email and password are required", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	u, err := models.EntClient.User.Query().Where(user.EmailEQ(req.Email)).Only(ctx)
	if err != nil {
		http.Error(w, "invalid email or password", http.StatusUnauthorized)
		return
	}

	if u.PasswordHash == "" {
		http.Error(w, "this account uses Google sign-in", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)); err != nil {
		http.Error(w, "invalid email or password", http.StatusUnauthorized)
		return
	}

	RespondWithAuth(w, u)
}

func RefreshHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req api.RefreshRequest
	_ = json.NewDecoder(r.Body).Decode(&req) // ignore error; we'll fallback to cookie

	// Prefer refresh token from request body, but fallback to cookie for browser flows
	tokenStr := strings.TrimSpace(req.RefreshToken)
	if tokenStr == "" {
		if c, err := r.Cookie("refresh"); err == nil && c.Value != "" {
			tokenStr = c.Value
		}
	}

	if tokenStr == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	claims, err := ValidateRefreshToken(tokenStr)
	if err != nil {
		http.Error(w, "invalid refresh token", http.StatusUnauthorized)
		return
	}

	ctx := context.Background()
	u, err := models.EntClient.User.Get(ctx, claims.Subject)
	if err != nil {
		http.Error(w, "invalid refresh token", http.StatusUnauthorized)
		return
	}

	// Issue a new pair (access + refresh) — rotate refresh token
	newAccess, newRefresh, err := CreateTokens(u)
	if err != nil {
		http.Error(w, "failed to create tokens", http.StatusInternalServerError)
		return
	}

	// Set rotated refresh token cookie
	frontend := getEnv("FRONTEND_URL")
	refreshCookie := &http.Cookie{
		Name:     "refresh",
		Value:    newRefresh,
		HttpOnly: true,
		Path:     "/",
		MaxAge:   7 * 24 * 3600,
		SameSite: http.SameSiteLaxMode,
	}
	if strings.HasPrefix(strings.ToLower(frontend), "https") {
		refreshCookie.Secure = true
	}
	http.SetCookie(w, refreshCookie)

	// Return new access token to client; do NOT expose refresh in JSON for browser flows
	writeJSON(w, http.StatusOK, api.AuthResponse{
		ID:           u.ID,
		Email:        u.Email,
		Name:         u.Name,
		AccessToken:  newAccess,
		RefreshToken: "",
		ExpiresIn:    int64(15 * time.Minute / time.Second),
	})
}

// Token helpers
func jwtSecret() (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "", fmt.Errorf("JWT_SECRET is not set")
	}
	return secret, nil
}

func CreateTokens(u *ent.User) (string, string, error) {
	secret, err := jwtSecret()
	if err != nil {
		return "", "", err
	}

	now := time.Now()
	accessClaims := jwtClaims{
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID,
			ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "collabDocs",
		},
	}

	refreshClaims := jwtClaims{
		TokenType: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID,
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "collabDocs",
		},
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString([]byte(secret))
	if err != nil {
		return "", "", err
	}

	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString([]byte(secret))
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func ValidateRefreshToken(tokenStr string) (*jwtClaims, error) {
	secret, err := jwtSecret()
	if err != nil {
		return nil, err
	}

	claims := &jwtClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid || claims.TokenType != "refresh" || claims.Subject == "" {
		return nil, fmt.Errorf("invalid refresh token")
	}
	return claims, nil
}

