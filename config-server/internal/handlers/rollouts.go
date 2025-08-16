package handlers

import (
	"net/http"

	"config-server/internal/services"

	"github.com/gin-gonic/gin"
)

type StartRolloutRequest struct {
	ConfigID uint   `json:"config_id" binding:"required"`
	Strategy string `json:"strategy" binding:"required"` // "full" or "pilot"
	Rules    string `json:"rules"`                       // JSON rules for metadata matching (required if strategy is "pilot")
}

func StartRollout(rolloutService *services.RolloutService) gin.HandlerFunc {
	return func(c *gin.Context) {
		appName := c.Param("app")
		environment := c.Param("env")

		var req StartRolloutRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		rollout, err := rolloutService.StartRollout(appName, environment, req.ConfigID, req.Strategy, req.Rules)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, rollout)
	}
}

func GetRolloutStatus(rolloutService *services.RolloutService) gin.HandlerFunc {
	return func(c *gin.Context) {
		appName := c.Param("app")
		environment := c.Param("env")

		rollout, err := rolloutService.GetRolloutStatus(appName, environment)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "No active rollout found"})
			return
		}

		c.JSON(http.StatusOK, rollout)
	}
}

func PromoteRolloutToFull(rolloutService *services.RolloutService) gin.HandlerFunc {
	return func(c *gin.Context) {
		appName := c.Param("app")
		environment := c.Param("env")

		err := rolloutService.PromoteToFull(appName, environment)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Rollout promoted to full successfully"})
	}
}
