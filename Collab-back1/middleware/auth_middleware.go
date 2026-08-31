package middleware

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// ContextKey used for storing values in request context
type ContextKey string

const UserIDContextKey ContextKey = "userID"

func jwtSecret() (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "", fmt.Errorf("JWT_SECRET is not set")
	}
	return secret, nil
}

type jwtClaims struct {
	TokenType string `json:"type"`
	jwt.RegisteredClaims
}

func AuthenticateRequest(r *http.Request) (string, error) {
	auth := r.Header.Get("Authorization")
	if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
		return "", fmt.Errorf("missing bearer token")
	}

	tokenStr := strings.TrimPrefix(auth, "Bearer ")

	secret, err := jwtSecret()
	if err != nil {
		return "", err
	}

	claims := &jwtClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return "", err
	}
	if !token.Valid || claims.TokenType != "access" || claims.Subject == "" {
		return "", fmt.Errorf("invalid access token")
	}
	return claims.Subject, nil
}

func GetUserID(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(UserIDContextKey).(string)
	return userID, ok
}

// sessionSecret reads the session signing secret used for session tokens (cookie-based sessions)
func sessionSecret() (string, error) {
	secret := os.Getenv("SESSION_SECRET")
	if secret == "" {
		return "", fmt.Errorf("SESSION_SECRET is not set")
	}
	return secret, nil
}

// AuthOrSessionMiddleware accepts requests authenticated either by a Bearer access token
// (Authorization: Bearer <access>) or by a session cookie named "session" (signed JWT).
// On success it stores the user ID in the request context under UserIDContextKey.
func validateRefreshTokenWithSecrets(tokenStr string) (*jwtClaims, error) {
	secrets := make([]string, 0, 2)
	if secret, err := jwtSecret(); err == nil {
		secrets = append(secrets, secret)
	}
	if secret, err := sessionSecret(); err == nil {
		secrets = append(secrets, secret)
	}
	if len(secrets) == 0 {
		return nil, fmt.Errorf("JWT_SECRET and SESSION_SECRET are not set")
	}

	for _, secret := range secrets {
		claims := &jwtClaims{}
		tkn, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return []byte(secret), nil
		})
		if err == nil && tkn.Valid && claims.TokenType == "refresh" && claims.Subject != "" {
			return claims, nil
		}
	}
	return nil, fmt.Errorf("invalid refresh token")
}

func AuthOrSessionMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Try bearer token first
		if userID, err := AuthenticateRequest(r); err == nil {
			ctx := context.WithValue(r.Context(), UserIDContextKey, userID)
			next(w, r.WithContext(ctx))
			return
		}

		fmt.Println("Auth Bearer token also not found")


		for _, cookieName := range []string{"refresh", "session"} {
			c, err := r.Cookie(cookieName)
			if err != nil || c.Value == "" {
				fmt.Println("Cookie also not found")
				continue
			}
			claims, perr := validateRefreshTokenWithSecrets(c.Value)
			if perr == nil {
				ctx := context.WithValue(r.Context(), UserIDContextKey, claims.Subject)
				next(w, r.WithContext(ctx))
				return
			}
		}

		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}
}
