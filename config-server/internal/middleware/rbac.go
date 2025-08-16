package middleware

import (
	"fmt"
	"net/http"

	"config-server/internal/services"

	"github.com/gin-gonic/gin"
)

// RBACRequired middleware checks if the user has permission to access the endpoint
func RBACRequired(rbacService *services.RBACService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the current user from context (set by AuthRequired middleware)
		userInterface, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
			c.Abort()
			return
		}

		// Try to get user as UserClaims first (from JWT)
		var role string
		if userClaims, ok := userInterface.(*services.UserClaims); ok {
			role = userClaims.Role
		} else {
			// Fallback to map for backward compatibility
			if userMap, ok := userInterface.(map[string]interface{}); ok {
				if userRole, exists := userMap["role"].(string); exists {
					role = userRole
				}
			}
		}

		if role == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "User role not found"})
			c.Abort()
			return
		}

		// Get endpoint and method
		endpoint := c.Request.URL.Path
		method := c.Request.Method

		// Check permission
		if !rbacService.CheckPermission(endpoint, method, role) {
			requiredRole := rbacService.GetRequiredRole(endpoint, method)
			if requiredRole == "" {
				c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			} else if requiredRole == "*" {
				c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			} else {
				c.JSON(http.StatusForbidden, gin.H{
					"error":         "Access denied",
					"required_role": requiredRole,
					"current_role":  role,
				})
			}
			c.Abort()
			return
		}

		// Debug logging (remove in production)
		fmt.Printf("RBAC: User %s with role %s allowed to access %s %s\n",
			"user", role, method, endpoint)

		c.Next()
	}
}
