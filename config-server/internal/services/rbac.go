package services

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type EndpointPermission struct {
	Path        string              `yaml:"path"`
	Permissions map[string][]string `yaml:"permissions"`
}

type RBACService struct {
	endpoints []EndpointPermission
}

type PermissionConfig struct {
	Endpoints []EndpointPermission `yaml:"endpoints"`
}

func NewRBACService(configData []byte) (*RBACService, error) {
	var config PermissionConfig
	if err := yaml.Unmarshal(configData, &config); err != nil {
		return nil, fmt.Errorf("failed to parse RBAC config: %w", err)
	}

	return &RBACService{
		endpoints: config.Endpoints,
	}, nil
}

// CheckPermission checks if a user with the given role can access the endpoint with the given method
func (s *RBACService) CheckPermission(endpoint, method, role string) bool {
	// Find the best matching endpoint pattern
	matchedEndpoint := s.findBestMatch(endpoint)
	if matchedEndpoint == nil {
		fmt.Printf("RBAC: No matching endpoint found for %s\n", endpoint)
		return false
	}

	fmt.Printf("RBAC: Checking permission for %s %s (matched pattern: %s)\n", method, endpoint, matchedEndpoint.Path)

	allowedRoles, exists := matchedEndpoint.Permissions[method]
	if !exists {
		fmt.Printf("RBAC: Method %s not found in permissions\n", method)
		return false
	}

	fmt.Printf("RBAC: Allowed roles for %s %s: %v\n", method, endpoint, allowedRoles)

	// Check if role has access
	for _, allowedRole := range allowedRoles {
		if allowedRole == "*" || allowedRole == role {
			fmt.Printf("RBAC: Access granted for role %s\n", role)
			return true
		}
	}

	fmt.Printf("RBAC: Access denied for role %s\n", role)
	return false
}

// findBestMatch finds the best matching endpoint pattern
// Handles wildcard patterns like /api/v1/apps/*/tokens
func (s *RBACService) findBestMatch(endpoint string) *EndpointPermission {
	var bestMatch *EndpointPermission
	var bestScore int

	for i := range s.endpoints {
		score := s.matchPattern(endpoint, s.endpoints[i].Path)
		if score > bestScore {
			bestScore = score
			bestMatch = &s.endpoints[i]
		}
	}

	return bestMatch
}

// matchPattern returns a score for how well a pattern matches an endpoint
// Higher score means better match
func (s *RBACService) matchPattern(endpoint, pattern string) int {
	if pattern == endpoint {
		return 100 // Exact match
	}

	// Handle wildcard patterns
	if strings.Contains(pattern, "*") {
		endpointParts := strings.Split(endpoint, "/")
		patternParts := strings.Split(pattern, "/")

		if len(endpointParts) != len(patternParts) {
			return 0 // Different number of parts
		}

		score := 0
		for i, patternPart := range patternParts {
			if patternPart == "*" {
				score += 10 // Wildcard match
			} else if i < len(endpointParts) && patternPart == endpointParts[i] {
				score += 20 // Exact part match
			} else {
				return 0 // No match
			}
		}
		return score
	}

	return 0
}

// GetRequiredRole returns the required role for accessing an endpoint with a method
// Returns empty string if no access is allowed
func (s *RBACService) GetRequiredRole(endpoint, method string) string {
	matchedEndpoint := s.findBestMatch(endpoint)
	if matchedEndpoint == nil {
		return ""
	}

	allowedRoles, exists := matchedEndpoint.Permissions[method]
	if !exists {
		return ""
	}

	// Return the first non-wildcard role, or "*" if all roles are allowed
	for _, role := range allowedRoles {
		if role != "*" {
			return role
		}
	}
	return "*"
}
