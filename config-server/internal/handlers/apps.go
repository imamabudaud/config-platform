package handlers

import (
	"net/http"

	"config-server/internal/services"

	"github.com/gin-gonic/gin"
)

type CreateAppRequest struct {
	Name        string `json:"name" binding:"required"`
	Environment string `json:"environment"`
}

func ListApps(appService *services.AppService) gin.HandlerFunc {
	return func(c *gin.Context) {
		apps, err := appService.ListApps()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, apps)
	}
}

func CreateApp(appService *services.AppService, validationService *services.ValidationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateAppRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.Environment == "" {
			req.Environment = "dev"
		}

		// Validate environment
		if err := validationService.ValidateEnvironment(req.Environment); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		app, err := appService.CreateApp(req.Name, req.Environment)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, app)
	}
}

func ListTokens(appService *services.AppService) gin.HandlerFunc {
	return func(c *gin.Context) {
		appName := c.Param("app")
		environment := c.Param("env")

		tokens, err := appService.ListTokens(appName, environment)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, tokens)
	}
}

func GenerateToken(appService *services.AppService) gin.HandlerFunc {
	return func(c *gin.Context) {
		appName := c.Param("app")
		environment := c.Param("env")

		token, err := appService.GenerateToken(appName, environment)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, token)
	}
}

func RemoveToken(appService *services.AppService) gin.HandlerFunc {
	return func(c *gin.Context) {
		appName := c.Param("app")
		environment := c.Param("env")
		token := c.Param("token")

		err := appService.RemoveToken(appName, environment, token)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Token removed successfully"})
	}
}

func ListClients(appService *services.AppService) gin.HandlerFunc {
	return func(c *gin.Context) {
		clients, err := appService.ListClients()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, clients)
	}
}

func GetEnvironments(validationService *services.ValidationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		environments := validationService.GetValidEnvironments()
		c.JSON(http.StatusOK, gin.H{"environments": environments})
	}
}
