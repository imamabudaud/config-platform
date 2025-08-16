package handlers

import (
	"net/http"

	"config-server/internal/services"

	"github.com/gin-gonic/gin"
)

type DefineSchemaRequest struct {
	Schema string `json:"schema" binding:"required"`
}

func DefineSchema(schemaService *services.SchemaService) gin.HandlerFunc {
	return func(c *gin.Context) {
		appName := c.Param("app")
		environment := c.Param("env")

		var req DefineSchemaRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		schema, err := schemaService.DefineSchema(appName, environment, req.Schema)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, schema)
	}
}

func GetSchema(schemaService *services.SchemaService) gin.HandlerFunc {
	return func(c *gin.Context) {
		appName := c.Param("app")
		environment := c.Param("env")

		schema, err := schemaService.GetSchema(appName, environment)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Schema not found"})
			return
		}

		c.JSON(http.StatusOK, schema)
	}
}
