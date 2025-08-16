package handlers

import (
	"net/http"
	"strings"

	"config-server/internal/database"
	"config-server/internal/services"

	"github.com/gin-gonic/gin"
)

type HeartbeatRequest struct {
	Version string `json:"version"`
}

func ClientHeartbeat(appService *services.AppService) gin.HandlerFunc {
	return func(c *gin.Context) {
		appName := c.Param("app")

		// Get the app from context (set by middleware) - validation already done by middleware
		appInterface, exists := c.Get("app")
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "App context not found"})
			return
		}

		app, ok := appInterface.(*database.App)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid app context"})
			return
		}

		// Get the token from Authorization header for the service call
		authHeader := c.GetHeader("Authorization")
		token := strings.TrimPrefix(authHeader, "Bearer ")

		var req HeartbeatRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Get metadata from header
		metadata := c.GetHeader("X-Client-Metadata")

		// Update client heartbeat
		err := appService.UpdateClientHeartbeat(appName, app.Environment, token, metadata, req.Version)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Update token last_used timestamp
		err = appService.UpdateTokenLastUsed(token)
		if err != nil {
			// Log the error but don't fail the heartbeat request
			// since the main functionality (client heartbeat) succeeded
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update token usage"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Heartbeat received"})
	}
}
