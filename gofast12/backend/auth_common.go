package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func randomState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

type googleUserInfo struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	ID    string `json:"id"` // Google user ID (for linking to users table)
}

var logRedirectURIDone sync.Once

func logRedirectURIOnce(redirectURL string) {
	if os.Getenv("GOOGLE_CLIENT_ID") == "" {
		return
	}
	logRedirectURIDone.Do(func() {
		log.Printf("[auth] Google OAuth redirect URI (add this in Google Cloud Console): %s", redirectURL)
	})
}

func getBackendURL() string {
	u := os.Getenv("BACKEND_URL")
	if u != "" {
		return strings.TrimSuffix(u, "/") // no trailing slash for redirect_uri
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return "http://localhost:" + port
}

func getOAuth2Config() *oauth2.Config {
	redirectURL := getBackendURL() + "/auth/google/callback"
	// Log once so user can copy exact redirect URI into Google Cloud Console (avoids redirect_uri_mismatch).
	logRedirectURIOnce(redirectURL)
	return &oauth2.Config{
		ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		RedirectURL:  redirectURL,
		Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email", "https://www.googleapis.com/auth/userinfo.profile", "openid"},
		Endpoint:     google.Endpoint,
	}
}

func exchangeCodeAndGetUser(ctx context.Context, code string) (email, name, googleID string, err error) {
	cfg := getOAuth2Config()
	tok, err := cfg.Exchange(ctx, code)
	if err != nil {
		return "", "", "", err
	}
	client := cfg.Client(ctx, tok)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return "", "", "", err
	}
	defer resp.Body.Close()
	var u googleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return "", "", "", err
	}
	return u.Email, u.Name, u.ID, nil
}

func getJWTSecret() []byte {
	s := os.Getenv("JWT_SECRET")
	if s == "" {
		s = os.Getenv("GOOGLE_CLIENT_SECRET")
	}
	if s == "" {
		s = "change-me-in-production"
	}
	return []byte(s)
}

type claims struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	jwt.RegisteredClaims
}

// createJWT creates a JWT with optional userID (Sub). Use "" when no users table.
func createJWT(userID, email, name string) (string, error) {
	sub := userID
	if sub == "" {
		sub = email
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		Email: email,
		Name:  name,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   sub,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	})
	return t.SignedString(getJWTSecret())
}

// parseJWT returns userID (Sub), email, name. When no users table, userID may equal email.
func parseJWT(tokenString string) (userID, email, name string, err error) {
	tok, err := jwt.ParseWithClaims(tokenString, &claims{}, func(*jwt.Token) (interface{}, error) {
		return getJWTSecret(), nil
	})
	if err != nil {
		return "", "", "", err
	}
	c, ok := tok.Claims.(*claims)
	if !ok || !tok.Valid {
		return "", "", "", jwt.ErrSignatureInvalid
	}
	return c.Subject, c.Email, c.Name, nil
}

func getFrontendURL() string {
	u := os.Getenv("FRONTEND_URL")
	if u == "" {
		return "http://localhost:5173"
	}
	return u
}

// Refresh token support (optional, set USE_REFRESH_TOKEN=true to enable)
func useRefreshTokenEnabled() bool {
	return os.Getenv("USE_REFRESH_TOKEN") == "true" || os.Getenv("USE_REFRESH_TOKEN") == "1"
}

type refreshEntry struct {
	UserID    string
	Email     string
	Name      string
	ExpiresAt time.Time
}

var (
	refreshStore   = make(map[string]refreshEntry)
	refreshStoreMu sync.RWMutex
)

func createRefreshToken(userID, email, name string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	tok := hex.EncodeToString(b)
	refreshStoreMu.Lock()
	refreshStore[tok] = refreshEntry{UserID: userID, Email: email, Name: name, ExpiresAt: time.Now().Add(7 * 24 * time.Hour)}
	refreshStoreMu.Unlock()
	return tok, nil
}

func validateRefreshToken(token string) (userID, email, name string, ok bool) {
	refreshStoreMu.Lock()
	defer refreshStoreMu.Unlock()
	e, exists := refreshStore[token]
	if !exists || time.Now().After(e.ExpiresAt) {
		if exists {
			delete(refreshStore, token)
		}
		return "", "", "", false
	}
	return e.UserID, e.Email, e.Name, true
}

// RefreshAndIssueJWT validates the refresh token and returns a new access JWT. Used by HandleRefresh in each framework.
func RefreshAndIssueJWT(refreshToken string) (accessToken string, err error) {
	userID, email, name, ok := validateRefreshToken(refreshToken)
	if !ok {
		return "", jwt.ErrTokenExpired
	}
	return createJWT(userID, email, name)
}
