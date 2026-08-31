package controllers

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"collabDocs/ent"
	"collabDocs/ent/user"
	"collabDocs/models"

	"github.com/golang-jwt/jwt/v5"
)

// helper to get env trimmed
func getEnv(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}

func generateState(returnTo string) (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	nonce := base64.RawURLEncoding.EncodeToString(b)
	st := map[string]string{"nonce": nonce, "returnTo": returnTo}
	js, err := json.Marshal(st)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(js), nil
}

func parseState(enc string) (map[string]string, error) {
	bs, err := base64.RawURLEncoding.DecodeString(enc)
	if err != nil {
		return nil, err
	}
	var st map[string]string
	if err := json.Unmarshal(bs, &st); err != nil {
		return nil, err
	}
	return st, nil
}

func parseStateFromCookie(r *http.Request) (map[string]string, error) {
	c, err := r.Cookie("oauth_state")
	if err != nil || c.Value == "" {
		return nil, err
	}
	return parseState(c.Value)
}

func StartGoogleAuthHandler(w http.ResponseWriter, r *http.Request) {
	clientID := getEnv("GOOGLE_CLIENT_ID")
	redirectURI := getEnv("GOOGLE_REDIRECT_URI")
	frontend := getEnv("FRONTEND_URL")
	if clientID == "" || redirectURI == "" || frontend == "" {
		http.Error(w, "server misconfigured", http.StatusInternalServerError)
		return
	}

	returnTo := r.URL.Query().Get("returnTo")
	state, err := generateState(returnTo)
	if err != nil {
		http.Error(w, "failed to generate state", http.StatusInternalServerError)
		return
	}

	cookie := &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		HttpOnly: true,
		Path:     "/",
		MaxAge:   300,
	}
	if strings.HasPrefix(strings.ToLower(frontend), "https") {
		cookie.Secure = true
	}
	cookie.SameSite = http.SameSiteLaxMode
	http.SetCookie(w, cookie)

	q := url.Values{}
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("response_type", "code")
	q.Set("scope", "openid email profile")
	q.Set("state", state)
	q.Set("access_type", "offline")
	q.Set("prompt", "consent")

	authURL := "https://accounts.google.com/o/oauth2/v2/auth?" + q.Encode()
	http.Redirect(w, r, authURL, http.StatusFound)
}

// googleAuthCallbackHandler handles the redirect from Google
func GoogleAuthCallbackHandler(w http.ResponseWriter, r *http.Request) {
	frontend := getEnv("FRONTEND_URL")
	clientID := getEnv("GOOGLE_CLIENT_ID")
	clientSecret := getEnv("GOOGLE_CLIENT_SECRET")
	redirectURI := getEnv("GOOGLE_REDIRECT_URI")
	sessionSecret := getEnv("SESSION_SECRET")
	if frontend == "" || clientID == "" || clientSecret == "" || redirectURI == "" || sessionSecret == "" {
		http.Error(w, "server misconfigured", http.StatusInternalServerError)
		return
	}

	redirectToLogin := frontend + "/login"
	if st, err := parseStateFromCookie(r); err == nil {
		if rt := st["returnTo"]; rt != "" {
			redirectToLogin = frontend + rt
		}
	}

	q := r.URL.Query()
	code := q.Get("code")
	state := q.Get("state")
	if state == "" {
		http.Redirect(w, r, frontend+"/auth/failure?source=google&reason=missing_state&returnTo="+url.QueryEscape(redirectToLogin), http.StatusFound)
		return
	}

	c, err := r.Cookie("oauth_state")
	if err != nil || c.Value == "" || c.Value != state {
		http.Redirect(w, r, frontend+"/auth/failure?source=google&reason=invalid_state&returnTo="+url.QueryEscape(redirectToLogin), http.StatusFound)
		return
	}

	// exchange code for tokens
	tokenEndpoint := "https://oauth2.googleapis.com/token"
	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	form.Set("redirect_uri", redirectURI)
	form.Set("grant_type", "authorization_code")

	resp, err := http.PostForm(tokenEndpoint, form)
	if err != nil {
		http.Redirect(w, r, frontend+"/auth/failure?reason=token_exchange_failed", http.StatusFound)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		fmt.Printf("token endpoint returned non-200: %d body=%s\n", resp.StatusCode, string(body))
		returnTo := frontend + "/login"
		if st, err := parseStateFromCookie(r); err == nil {
			if rt := st["returnTo"]; rt != "" {
				returnTo = frontend + rt
			}
		}
		http.Redirect(w, r, frontend+"/auth/failure?source=google&reason=token_exchange_failed&returnTo="+url.QueryEscape(returnTo), http.StatusFound)
		return
	}

	var tokResp struct {
		AccessToken  string `json:"access_token"`
		ExpiresIn    int64  `json:"expires_in"`
		RefreshToken string `json:"refresh_token"`
		Scope        string `json:"scope"`
		TokenType    string `json:"token_type"`
		IDToken      string `json:"id_token"`
	}
	if err := json.Unmarshal(body, &tokResp); err != nil {
		fmt.Printf("failed to unmarshal token response: %v\n", err)
		returnTo := frontend + "/login"
		if st, err := parseStateFromCookie(r); err == nil {
			if rt := st["returnTo"]; rt != "" {
				returnTo = frontend + rt
			}
		}
		http.Redirect(w, r, frontend+"/auth/failure?source=google&reason=token_exchange_failed&returnTo="+url.QueryEscape(returnTo), http.StatusFound)
		return
	}

	if tokResp.IDToken == "" {
		returnTo := frontend + "/login"
		if st, err := parseStateFromCookie(r); err == nil {
			if rt := st["returnTo"]; rt != "" {
				returnTo = frontend + rt
			}
		}
		http.Redirect(w, r, frontend+"/auth/failure?source=google&reason=no_id_token&returnTo="+url.QueryEscape(returnTo), http.StatusFound)
		return
	}

	// validate id_token via tokeninfo endpoint
	tokenInfoURL := "https://oauth2.googleapis.com/tokeninfo?id_token=" + url.QueryEscape(tokResp.IDToken)
	tiResp, err := http.Get(tokenInfoURL)
	if err != nil {
		returnTo := frontend + "/login"
		if st, err := parseStateFromCookie(r); err == nil {
			if rt := st["returnTo"]; rt != "" {
				returnTo = frontend + rt
			}
		}
		http.Redirect(w, r, frontend+"/auth/failure?source=google&reason=id_token_validation_failed&returnTo="+url.QueryEscape(returnTo), http.StatusFound)
		return
	}
	defer tiResp.Body.Close()
	tiBody, _ := io.ReadAll(tiResp.Body)
	if tiResp.StatusCode != 200 {
		fmt.Printf("tokeninfo non-200: %d body=%s\n", tiResp.StatusCode, string(tiBody))
		returnTo := frontend + "/login"
		if st, err := parseStateFromCookie(r); err == nil {
			if rt := st["returnTo"]; rt != "" {
				returnTo = frontend + rt
			}
		}
		http.Redirect(w, r, frontend+"/auth/failure?source=google&reason=id_token_validation_failed&returnTo="+url.QueryEscape(returnTo), http.StatusFound)
		return
	}
	var ti struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified string `json:"email_verified"`
		Aud           string `json:"aud"`
		Exp           string `json:"exp"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}
	if err := json.Unmarshal(tiBody, &ti); err != nil {
		fmt.Printf("failed to unmarshal tokeninfo: %v\n", err)
		returnTo := frontend + "/login"
		if st, err := parseStateFromCookie(r); err == nil {
			if rt := st["returnTo"]; rt != "" {
				returnTo = frontend + rt
			}
		}
		http.Redirect(w, r, frontend+"/auth/failure?source=google&reason=id_token_validation_failed&returnTo="+url.QueryEscape(returnTo), http.StatusFound)
		return
	}

	if ti.Aud != clientID {
		fmt.Printf("id_token aud mismatch: got %s expected %s\n", ti.Aud, clientID)
		returnTo := frontend + "/login"
		if st, err := parseStateFromCookie(r); err == nil {
			if rt := st["returnTo"]; rt != "" {
				returnTo = frontend + rt
			}
		}
		http.Redirect(w, r, frontend+"/auth/failure?source=google&reason=invalid_audience&returnTo="+url.QueryEscape(returnTo), http.StatusFound)
		return
	}

	// find or create user
	ctx := context.Background()
	var u *ent.User
	u, err = models.EntClient.User.Query().Where(user.GoogleSubjectEQ(ti.Sub)).Only(ctx)
	if err == nil {
		// found
	} else {
		// try by email
		u, err = models.EntClient.User.Query().Where(user.EmailEQ(ti.Email)).Only(ctx)
		if err == nil {
			u, err = models.EntClient.User.UpdateOneID(u.ID).
			SetGoogleSubject(ti.Sub).
			SetProvider("google").
			Save(ctx)
			if err != nil {
				fmt.Printf("failed to link google account: %v\n", err)
				returnTo := frontend + "/login"
				if st, err := parseStateFromCookie(r); err == nil {
				if rt := st["returnTo"]; rt != "" {
					returnTo = frontend + rt
				}
				}
				http.Redirect(w, r, frontend+"/auth/failure?source=google&reason=server_error&returnTo="+url.QueryEscape(returnTo), http.StatusFound)
				return
			}
		} else {
			if !ent.IsNotFound(err) {
				fmt.Printf("failed to query user by email: %v\n", err)
				returnTo := frontend + "/login"
				if st, err := parseStateFromCookie(r); err == nil {
				if rt := st["returnTo"]; rt != "" {
					returnTo = frontend + rt
				}
				}
				http.Redirect(w, r, frontend+"/auth/failure?source=google&reason=server_error&returnTo="+url.QueryEscape(returnTo), http.StatusFound)
				return
			}
			// create new user
			u, err = models.EntClient.User.Create().
				SetEmail(ti.Email).
				SetProvider("google").
				SetGoogleSubject(ti.Sub).
				SetName(ti.Name).
				Save(ctx)
			if err != nil {
				if ent.IsConstraintError(err) {
				returnTo := frontend + "/login"
				if st, err := parseStateFromCookie(r); err == nil {
					if rt := st["returnTo"]; rt != "" {
						returnTo = frontend + rt
					}
				}
				http.Redirect(w, r, frontend+"/auth/failure?source=google&reason=email_exists&returnTo="+url.QueryEscape(returnTo), http.StatusFound)
				return
				}
				fmt.Printf("failed to create user: %v\n", err)
				returnTo := frontend + "/login"
				if st, err := parseStateFromCookie(r); err == nil {
				if rt := st["returnTo"]; rt != "" {
					returnTo = frontend + rt
				}
				}
				http.Redirect(w, r, frontend+"/auth/failure?source=google&reason=server_error&returnTo="+url.QueryEscape(returnTo), http.StatusFound)
				return
			}
		}
	}

	// Issue access + refresh tokens for the user (rotate behavior similar to local login)
	_, refresh, err := CreateTokens(u)
	if err != nil {
		fmt.Printf("failed to create tokens: %v\n", err)
		returnTo := frontend + "/login"
		if st, err := parseStateFromCookie(r); err == nil {
			if rt := st["returnTo"]; rt != "" {
				returnTo = frontend + rt
			}
		}
		http.Redirect(w, r, frontend+"/auth/failure?source=google&reason=server_error&returnTo="+url.QueryEscape(returnTo), http.StatusFound)
		return
	}

	// Set refresh token in HttpOnly cookie (7 days)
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

	// clear oauth_state cookie
	clearState := &http.Cookie{Name: "oauth_state", Value: "", Path: "/", MaxAge: -1}
	http.SetCookie(w, clearState)

	// redirect to frontend success; frontend can call /auth/refresh (credentials: 'include') to obtain an access token if needed
	st, _ := parseState(state)
	returnTo := st["returnTo"]
	if returnTo == "" {
		returnTo = "/"
	}
	redir := fmt.Sprintf("%s/auth/success?source=google&returnTo=%s", strings.TrimRight(frontend, "/"), url.QueryEscape(returnTo))
	http.Redirect(w, r, redir, http.StatusFound)
}

func validateRefreshCookieValue(tokenStr string) (*jwtClaims, error) {
	secrets := make([]string, 0, 2)
	if secret, err := jwtSecret(); err == nil {
		secrets = append(secrets, secret)
	}
	if secret := getEnv("SESSION_SECRET"); secret != "" {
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

func AuthUserHandler(w http.ResponseWriter, r *http.Request) {
	frontend := getEnv("FRONTEND_URL")
	// CORS for cross-origin fetches
	if origin := r.Header.Get("Origin"); origin != "" && origin == frontend {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	}

	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// First, try Authorization: Bearer <access> for API/token-based clients
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.Fields(authHeader)
		if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
			tokenStr := parts[1]
			// jwtSecret() is defined in auth_local_controller.go and returns JWT_SECRET used for access tokens
			if secret, err := jwtSecret(); err == nil {
			    accessClaims := &jwtClaims{}
			    tkn, err := jwt.ParseWithClaims(tokenStr, accessClaims, func(token *jwt.Token) (interface{}, error) {
			        if token.Method != jwt.SigningMethodHS256 {
			            return nil, fmt.Errorf("unexpected signing method")
			        }
			        return []byte(secret), nil
			    })
			    if err == nil && tkn.Valid && accessClaims.TokenType == "access" && accessClaims.Subject != "" {
			        if u, err := models.EntClient.User.Get(context.Background(), accessClaims.Subject); err == nil {
			            writeJSON(w, http.StatusOK, map[string]interface{}{"user": map[string]interface{}{"id": u.ID, "email": u.Email, "name": u.Name}})
			            return
			        }
			    }
			}
		}
	}

	// Fallback: check refresh cookie (browser session)
	for _, cookieName := range []string{"refresh", "session"} {
		c, err := r.Cookie(cookieName)
		if err != nil || c.Value == "" {
			continue
		}

		claims, err := validateRefreshCookieValue(c.Value)
		if err != nil {
			continue
		}

		ctx := context.Background()
		u, err := models.EntClient.User.Get(ctx, claims.Subject)
		if err != nil {
			writeJSON(w, http.StatusOK, map[string]interface{}{"user": nil})
			return
		}

		fmt.Println(u.ID, u.Email, u.Name)
		writeJSON(w, http.StatusOK, map[string]interface{}{"user": map[string]interface{}{"id": u.ID, "email": u.Email, "name": u.Name}})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"user": nil})
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	frontend := getEnv("FRONTEND_URL")
	if origin := r.Header.Get("Origin"); origin != "" && origin == frontend {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		// Allow the client to read our custom headers so it can clear stored bearer tokens
		w.Header().Set("Access-Control-Expose-Headers", "Clear-Authorization, WWW-Authenticate")
	}

	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Clear the session cookie
	clear := &http.Cookie{Name: "refresh", Value: "", Path: "/", MaxAge: -1, HttpOnly: true}
	if strings.HasPrefix(strings.ToLower(frontend), "https") {
		clear.Secure = true
	}
	clear.SameSite = http.SameSiteLaxMode
	http.SetCookie(w, clear)

	// If an Authorization: Bearer <token> header was provided, add response hints so clients can clear it
	authz := r.Header.Get("Authorization")
	if strings.HasPrefix(strings.ToLower(authz), "bearer ") {
		// Signal to clients that their bearer token should be cleared.
		// Also include WWW-Authenticate for compatibility with some clients.
		w.Header().Set("Clear-Authorization", "true")
		w.Header().Set("WWW-Authenticate", "Bearer error=\"invalid_token\"")
		// Optionally, instruct caches not to store this response
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]interface{}{"status": "ok", "clear_bearer": true})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
