package main

import (
	"github.com/gofiber/fiber/v2"
)

func HandleGoogleLogin(c *fiber.Ctx) error {
	state, err := randomState()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to generate state"})
	}
	c.Cookie(&fiber.Cookie{Name: "oauth_state", Value: state, MaxAge: 600, HTTPOnly: true})
	url := getOAuth2Config().AuthCodeURL(state)
	return c.Redirect(url, fiber.StatusTemporaryRedirect)
}

func HandleGoogleCallback(c *fiber.Ctx) error {
	state := c.Cookies("oauth_state")
	if state == "" || state != c.Query("state") {
		return c.Redirect(getFrontendURL()+"?error=invalid_state", fiber.StatusTemporaryRedirect)
	}
	c.Cookie(&fiber.Cookie{Name: "oauth_state", Value: "", MaxAge: -1, HTTPOnly: true})

	code := c.Query("code")
	if code == "" {
		return c.Redirect(getFrontendURL()+"?error=no_code", fiber.StatusTemporaryRedirect)
	}

	email, name, err := exchangeCodeAndGetUser(c.Context(), code)
	if err != nil {
		return c.Redirect(getFrontendURL()+"?error=exchange_failed", fiber.StatusTemporaryRedirect)
	}

	token, err := createJWT(email, name)
	if err != nil {
		return c.Redirect(getFrontendURL()+"?error=token_failed", fiber.StatusTemporaryRedirect)
	}

	redirectURL := getFrontendURL() + "#token=" + token
	if useRefreshTokenEnabled() {
		refreshTok, err := createRefreshToken(email, name)
		if err == nil {
			redirectURL += "&refresh_token=" + refreshTok
		}
	}
	return c.Redirect(redirectURL, fiber.StatusTemporaryRedirect)
}

func HandleRefresh(c *fiber.Ctx) error {
	var body struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.BodyParser(&body); err != nil || body.RefreshToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "refresh_token required"})
	}
	accessToken, err := RefreshAndIssueJWT(body.RefreshToken)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid or expired refresh token"})
	}
	return c.JSON(fiber.Map{"token": accessToken})
}

func HandleAuthMe(c *fiber.Ctx) error {
	auth := c.Get("Authorization")
	if len(auth) < 8 || auth[:7] != "Bearer " {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "missing or invalid token"})
	}
	email, name, err := parseJWT(auth[7:])
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token"})
	}
	return c.JSON(fiber.Map{"email": email, "name": name})
}

