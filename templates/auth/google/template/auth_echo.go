package main

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

// AuthMiddleware parses Bearer JWT and sets user_id in context. Next handlers can use c.Get("user_id").
func AuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		auth := c.Request().Header.Get("Authorization")
		if len(auth) < 8 || !strings.HasPrefix(auth, "Bearer ") {
			return next(c)
		}
		userID, email, name, err := parseJWT(auth[7:])
		if err != nil {
			return next(c)
		}
		c.Set("user_id", userID)
		c.Set("user_email", email)
		c.Set("user_name", name)
		return next(c)
	}
}

func HandleGoogleLogin(c echo.Context) error {
	state, err := randomState()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to generate state"})
	}
	c.SetCookie(&http.Cookie{Name: "oauth_state", Value: state, MaxAge: 600, HttpOnly: true, Path: "/"})
	url := getOAuth2Config().AuthCodeURL(state)
	return c.Redirect(http.StatusTemporaryRedirect, url)
}

func HandleGoogleCallback(c echo.Context) error {
	state, _ := c.Cookie("oauth_state")
	if state == nil || state.Value == "" || state.Value != c.QueryParam("state") {
		return c.Redirect(http.StatusTemporaryRedirect, getFrontendURL()+"?error=invalid_state")
	}
	c.SetCookie(&http.Cookie{Name: "oauth_state", Value: "", MaxAge: -1, HttpOnly: true, Path: "/"})

	code := c.QueryParam("code")
	if code == "" {
		return c.Redirect(http.StatusTemporaryRedirect, getFrontendURL()+"?error=no_code")
	}

	email, name, googleID, err := exchangeCodeAndGetUser(c.Request().Context(), code)
	if err != nil {
		return c.Redirect(http.StatusTemporaryRedirect, getFrontendURL()+"?error=exchange_failed")
	}
__AFTER_EXCHANGE_USER__

	token, err := createJWT(userID, email, name)
	if err != nil {
		return c.Redirect(http.StatusTemporaryRedirect, getFrontendURL()+"?error=token_failed")
	}

	redirectURL := getFrontendURL() + "#token=" + token
	if useRefreshTokenEnabled() {
		refreshTok, err := createRefreshToken(userID, email, name)
		if err == nil {
			redirectURL += "&refresh_token=" + refreshTok
		}
	}
	return c.Redirect(http.StatusTemporaryRedirect, redirectURL)
}

func HandleRefresh(c echo.Context) error {
	var body struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.Bind(&body); err != nil || body.RefreshToken == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "refresh_token required"})
	}
	accessToken, err := RefreshAndIssueJWT(body.RefreshToken)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid or expired refresh token"})
	}
	return c.JSON(http.StatusOK, map[string]string{"token": accessToken})
}

func HandleAuthMe(c echo.Context) error {
	auth := c.Request().Header.Get("Authorization")
	if len(auth) < 8 || auth[:7] != "Bearer " {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing or invalid token"})
	}
	userID, email, name, err := parseJWT(auth[7:])
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token"})
	}
	return c.JSON(http.StatusOK, map[string]string{"user_id": userID, "email": email, "name": name})
}
