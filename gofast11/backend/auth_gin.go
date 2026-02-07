package main

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware parses Bearer JWT and sets user_id (and email, name) in context. Next handlers can use c.GetString("user_id").
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if len(auth) < 8 || !strings.HasPrefix(auth, "Bearer ") {
			c.Next()
			return
		}
		userID, email, name, err := parseJWT(auth[7:])
		if err != nil {
			c.Next()
			return
		}
		c.Set("user_id", userID)
		c.Set("user_email", email)
		c.Set("user_name", name)
		c.Next()
	}
}

func HandleGoogleLogin(c *gin.Context) {
	state, err := randomState()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate state"})
		return
	}
	c.SetCookie("oauth_state", state, 600, "/", "", false, true)
	url := getOAuth2Config().AuthCodeURL(state)
	c.Redirect(http.StatusTemporaryRedirect, url)
}

func HandleGoogleCallback(c *gin.Context) {
	state, _ := c.Cookie("oauth_state")
	if state == "" || state != c.Query("state") {
		c.Redirect(http.StatusTemporaryRedirect, getFrontendURL()+"?error=invalid_state")
		return
	}
	c.SetCookie("oauth_state", "", -1, "/", "", false, true)

	code := c.Query("code")
	if code == "" {
		c.Redirect(http.StatusTemporaryRedirect, getFrontendURL()+"?error=no_code")
		return
	}

	email, name, googleID, err := exchangeCodeAndGetUser(c.Request.Context(), code)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, getFrontendURL()+"?error=exchange_failed")
		return
	}

	userID, err := EnsureUser(email, name, googleID)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, getFrontendURL()+"?error=user_failed")
		return
	}


	token, err := createJWT(userID, email, name)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, getFrontendURL()+"?error=token_failed")
		return
	}

	redirectURL := getFrontendURL() + "#token=" + token
	if useRefreshTokenEnabled() {
		refreshTok, err := createRefreshToken(userID, email, name)
		if err == nil {
			redirectURL += "&refresh_token=" + refreshTok
		}
	}
	c.Redirect(http.StatusTemporaryRedirect, redirectURL)
}

func HandleRefresh(c *gin.Context) {
	var body struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.RefreshToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "refresh_token required"})
		return
	}
	accessToken, err := RefreshAndIssueJWT(body.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": accessToken})
}

func HandleAuthMe(c *gin.Context) {
	auth := c.GetHeader("Authorization")
	if len(auth) < 8 || auth[:7] != "Bearer " {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing or invalid token"})
		return
	}
	userID, email, name, err := parseJWT(auth[7:])
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user_id": userID, "email": email, "name": name})
}
