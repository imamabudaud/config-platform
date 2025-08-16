package middleware

import (
	"net/http"
	"strings"

	"config-server/internal/services"

	"github.com/gin-gonic/gin"
)

// ClientAuthRequired validates that the request has a valid app token for the specific app
func ClientAuthRequired(appService *services.AppService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the app name from the URL parameters
		appName := c.Param("app")
		if appName == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "App name required"})
			c.Abort()
			return
		}

		// Get the token from the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Bearer token required"})
			c.Abort()
			return
		}

		// Validate the token and get the associated app
		app, err := appService.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Check if the token belongs to the app being accessed
		if app.Name != appName {
			c.JSON(http.StatusForbidden, gin.H{"error": "Token not valid for this application"})
			c.Abort()
			return
		}

		// Set the app in the context for handlers to use
		c.Set("app", app)
		c.Next()
	}
}
