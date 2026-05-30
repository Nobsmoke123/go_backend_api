package middleware

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
)

func RequireRole(
	allowedRoles ...string,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.MustGet(UserRoleKey).(string)

		if slices.Contains(allowedRoles, role) {
			c.Next()
			return
		}

		c.JSON(http.StatusForbidden, gin.H{
			"error": "Action forbidden",
		})

		c.Abort()
	}
}
