package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"config-server/internal/database"
	"config-server/internal/services"

	"github.com/gin-gonic/gin"
)

type CreateConfigRequest struct {
	Data string `json:"data" binding:"required"`
}

func ListConfigs(configService *services.ConfigService) gin.HandlerFunc {
	return func(c *gin.Context) {
		appName := c.Param("app")
		environment := c.Param("env")

		configs, err := configService.ListConfigs(appName, environment)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, configs)
	}
}

func GetLatestConfig(configService *services.ConfigService) gin.HandlerFunc {
	return func(c *gin.Context) {
		appName := c.Param("app")
		environment := c.Param("env")

		config, err := configService.GetLatestConfig(appName, environment)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Config not found"})
			return
		}

		c.JSON(http.StatusOK, config)
	}
}

func CreateConfig(configService *services.ConfigService, schemaService *services.SchemaService) gin.HandlerFunc {
	return func(c *gin.Context) {
		appName := c.Param("app")
		environment := c.Param("env")

		var req CreateConfigRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		config, err := configService.CreateConfig(appName, environment, req.Data, schemaService)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, config)
	}
}

func GetConfigVersion(configService *services.ConfigService) gin.HandlerFunc {
	return func(c *gin.Context) {
		appName := c.Param("app")
		environment := c.Param("env")
		versionStr := c.Param("version")

		version, err := strconv.Atoi(versionStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid version number"})
			return
		}

		config, err := configService.GetConfigVersion(appName, environment, version)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Config version not found"})
			return
		}

		c.JSON(http.StatusOK, config)
	}
}

func GetConfigDiff(configService *services.ConfigService) gin.HandlerFunc {
	return func(c *gin.Context) {
		appName := c.Param("app")
		environment := c.Param("env")
		v1Str := c.Query("v1")
		v2Str := c.Query("v2")

		v1, err := strconv.Atoi(v1Str)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid v1 parameter"})
			return
		}

		v2, err := strconv.Atoi(v2Str)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid v2 parameter"})
			return
		}

		diff, err := configService.GetConfigDiff(appName, environment, v1, v2)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, diff)
	}
}

func GetClientConfig(configService *services.ConfigService, rolloutService *services.RolloutService, appService *services.AppService) gin.HandlerFunc {
	return func(c *gin.Context) {
		appName := c.Param("app")
		metadata := c.GetHeader("X-Client-Metadata")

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

		config, err := configService.GetClientConfig(appName, app.Environment, token, metadata)
		if err != nil {
			// Check if it's a "no published config" error
			if strings.Contains(err.Error(), "no published config found") {
				c.JSON(http.StatusNotFound, gin.H{"error": "No published configuration available"})
				return
			}
			// Check if it's a "client not eligible" error
			if strings.Contains(err.Error(), "client not eligible") {
				c.JSON(http.StatusForbidden, gin.H{"error": "Client not eligible for this configuration"})
				return
			}
			// For other errors, return 404
			c.JSON(http.StatusNotFound, gin.H{"error": "Configuration not available"})
			return
		}

		// Update token last_used timestamp
		err = appService.UpdateTokenLastUsed(token)
		if err != nil {
			// Log the error but don't fail the config request
			// since the main functionality (config retrieval) succeeded
			// We could add logging here in the future
		}

		c.JSON(http.StatusOK, config)
	}
}
