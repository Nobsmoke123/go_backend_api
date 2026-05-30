package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/Nobsmoke123/go-backend-api/internals/auth"
	"github.com/Nobsmoke123/go-backend-api/internals/config"
	"github.com/Nobsmoke123/go-backend-api/internals/repositories"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const UserIDKey = "user_id"
const UserEmailKey = "user_email"
const UserRoleKey = "user_role"

type AuthMiddleware struct {
	config          *config.Config
	tokenRepository repositories.TokenRepository
}

func NewAuthMiddleware(
	config *config.Config,
	tokenRepository repositories.TokenRepository,
) *AuthMiddleware {
	return &AuthMiddleware{
		config:          config,
		tokenRepository: tokenRepository,
	}
}

func ExtractAuthToken(c *gin.Context) (string, error) {
	authHeader := c.GetHeader("Authorization")

	cookieToken, err := c.Request.Cookie("access_token")

	var token string

	if authHeader == "" && err != nil {
		return "", errors.New("Missing authorization header")
	}

	if authHeader != "" {
		tokenParts := strings.Fields(authHeader)

		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			return "", errors.New("Invalid authorization header")
		}

		token = tokenParts[1]
	} else {
		token = cookieToken.Value
	}

	return token, nil
}

func (m *AuthMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, err := ExtractAuthToken(c)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": err.Error(),
			})

			c.Abort()
			return
		}

		claims := &auth.JWTClaims{}

		token, err := jwt.ParseWithClaims(
			tokenString,
			claims,
			func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil,
						fmt.Errorf(
							"Unexpected signing method",
						)
				}
				return []byte(m.config.JWTSecret), nil
			})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token (Expired)",
			})

			c.Abort()
			return
		}

		if claims.TokenType != "access" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token type",
			})
			c.Abort()
			return
		}

		// Check if the token is blacklisted
		isBlacklisted, err := m.tokenRepository.IsBlacklisted(c.Request.Context(), claims.ID)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token (X)",
			})
			c.Abort()
			return
		}

		if isBlacklisted {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token (X)",
			})

			c.Abort()
			return
		}

		c.Set(
			UserIDKey,
			claims.UserID,
		)
		c.Set(
			UserEmailKey,
			claims.Email,
		)

		c.Set(UserRoleKey, claims.Role)

		c.Next()
	}
}
