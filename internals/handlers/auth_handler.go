package handlers

import (
	"net/http"
	"time"

	"github.com/Nobsmoke123/go-backend-api/internals/config"
	"github.com/Nobsmoke123/go-backend-api/internals/middleware"
	"github.com/Nobsmoke123/go-backend-api/internals/models"
	"github.com/Nobsmoke123/go-backend-api/internals/services"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *services.AuthService
	config      *config.Config
}

func NewAuthHandler(authService *services.AuthService, config *config.Config) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		config:      config,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var request models.RegisterRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": bindErrorMessage(err),
		})

		return
	}

	user, err := h.authService.Register(
		c.Request.Context(),
		request,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, user)
}

func (h *AuthHandler) setCookie(c *gin.Context, accessToken, refreshToken string) {
	env := h.config.AppEnv
	cookieSecure := env == "production"

	// Set the access_token in the cookie
	c.SetCookie(
		"access_token",
		accessToken,
		int(time.Duration(5*time.Minute).Seconds()),
		"/",
		"",
		cookieSecure,
		true,
	)

	// Set the refresh_token in the cookie
	c.SetCookie(
		"refresh_token",
		refreshToken,
		int(time.Duration(3*time.Hour).Seconds()),
		"/",
		"",
		cookieSecure,
		true,
	)
}

func (h *AuthHandler) clearCookie(c *gin.Context) {
	env := h.config.AppEnv
	cookieSecure := env == "production"

	// Set the access_token in the cookie
	c.SetCookie(
		"access_token",
		"",
		-1,
		"/",
		"",
		cookieSecure,
		true,
	)

	// Set the refresh_token in the cookie
	c.SetCookie(
		"refresh_token",
		"",
		-1,
		"/",
		"",
		cookieSecure,
		true,
	)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var request models.LoginRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": bindErrorMessage(err),
		})

		return
	}

	tokens, err := h.authService.Login(c.Request.Context(), request)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})

		return
	}

	// Set the access_token & refresh_token in the cookie
	h.setCookie(c, tokens.AccessToken, tokens.RefreshToken)

	c.JSON(http.StatusOK, tokens)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var request models.LogoutRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	accessToken, err := middleware.ExtractAuthToken(c)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
	}

	err = h.authService.Logout(
		c.Request.Context(),
		accessToken,
		request.RefreshToken,
	)

	// Clear the access_token & refresh_token from the cookie
	h.clearCookie(c)

	c.JSON(http.StatusOK, gin.H{
		"message": "Logged out successfully",
	})
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var request models.RefreshTokenRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	response, err := h.authService.RefreshToken(
		c.Request.Context(),
		request.RefreshToken,
	)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})

		return
	}

	// Set the access_token & refresh_token in the cookie
	h.setCookie(c, response.AccessToken, response.RefreshToken)

	c.JSON(http.StatusOK, response)
}
