package middleware

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

// AdminAuth middleware validates admin password
func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get password from header or query
		password := c.GetHeader("X-Admin-Password")
		if password == "" {
			password = c.Query("password")
		}

		expectedPassword := os.Getenv("ADMIN_PASSWORD")
		if expectedPassword == "" {
			expectedPassword = "admin123" // Default for development
		}

		if password != expectedPassword {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		c.Next()
	}
}

