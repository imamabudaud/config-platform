package services

import (
	"config-server/internal/config"
	"fmt"
)

type ValidationService struct {
	config *config.Config
}

func NewValidationService(cfg *config.Config) *ValidationService {
	return &ValidationService{
		config: cfg,
	}
}

// ValidateEnvironment checks if the given environment is in the predefined list
func (s *ValidationService) ValidateEnvironment(environment string) error {
	for _, validEnv := range s.config.App.Environments {
		if validEnv == environment {
			return nil
		}
	}
	return fmt.Errorf("invalid environment '%s'. Valid environments are: %v", environment, s.config.App.Environments)
}

// GetValidEnvironments returns the list of valid environments
func (s *ValidationService) GetValidEnvironments() []string {
	return s.config.App.Environments
}
