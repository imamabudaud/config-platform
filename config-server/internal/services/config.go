package services

import (
	"config-server/internal/database"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ConfigService struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewConfigService(db *gorm.DB, logger *zap.Logger) *ConfigService {
	return &ConfigService{
		db:     db,
		logger: logger,
	}
}

func (s *ConfigService) GetLatestConfig(appName, environment string) (*database.Config, error) {
	var config database.Config
	err := s.db.Joins("JOIN apps ON configs.app_id = apps.id").
		Where("apps.name = ? AND apps.environment = ?", appName, environment).
		Order("configs.version DESC").
		First(&config).Error

	if err != nil {
		return nil, err
	}

	return &config, nil
}

func (s *ConfigService) ListConfigs(appName, environment string) ([]database.Config, error) {
	var configs []database.Config
	err := s.db.Joins("JOIN apps ON configs.app_id = apps.id").
		Where("apps.name = ? AND apps.environment = ?", appName, environment).
		Order("configs.version DESC").
		Find(&configs).Error

	if err != nil {
		return nil, err
	}

	return configs, nil
}

func (s *ConfigService) CreateConfig(appName, environment, data string, schemaService *SchemaService) (*database.Config, error) {
	// Always validate data against schema if schema service is provided
	if schemaService != nil {
		if err := schemaService.ValidateDataAgainstSchema(appName, environment, data); err != nil {
			return nil, err
		}
	} else {
		// If no schema service provided, we can't validate - this should not happen
		return nil, errors.New("schema service is required for config validation")
	}

	app, err := s.GetAppByNameAndEnvironment(appName, environment)
	if err != nil {
		return nil, err
	}

	var lastVersion int
	err = s.db.Model(&database.Config{}).
		Where("app_id = ?", app.ID).
		Select("COALESCE(MAX(version), 0)").
		Scan(&lastVersion).Error

	if err != nil {
		return nil, err
	}

	config := &database.Config{
		AppID:   app.ID,
		Version: lastVersion + 1,
		Data:    data,
	}

	if err := s.db.Create(config).Error; err != nil {
		return nil, err
	}

	return config, nil
}

func (s *ConfigService) GetConfigVersion(appName, environment string, version int) (*database.Config, error) {
	var config database.Config
	err := s.db.Joins("JOIN apps ON configs.app_id = apps.id").
		Where("apps.name = ? AND apps.environment = ? AND configs.version = ?", appName, environment, version).
		First(&config).Error

	if err != nil {
		return nil, err
	}

	return &config, nil
}

func (s *ConfigService) GetConfigDiff(appName, environment string, v1, v2 int) (map[string]interface{}, error) {
	config1, err := s.GetConfigVersion(appName, environment, v1)
	if err != nil {
		return nil, err
	}

	config2, err := s.GetConfigVersion(appName, environment, v2)
	if err != nil {
		return nil, err
	}

	var data1, data2 map[string]interface{}
	if err := json.Unmarshal([]byte(config1.Data), &data1); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(config2.Data), &data2); err != nil {
		return nil, err
	}

	diff := make(map[string]interface{})
	diff["v1"] = data1
	diff["v2"] = data2

	return diff, nil
}

func (s *ConfigService) GetClientConfig(appName, environment, token, metadata string) (*database.Config, error) {
	app, err := s.GetAppByNameAndEnvironment(appName, environment)
	if err != nil {
		return nil, err
	}

	var activeRollout database.Rollout
	err = s.db.Where("app_id = ? AND status = 'active'", app.ID).
		Order("created_at DESC").
		First(&activeRollout).Error

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Only return config if there's an active rollout (published config)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("no published config found for app %s in environment %s", appName, environment)
	}

	s.logger.Info("Processing client config request",
		zap.String("app", appName),
		zap.String("environment", environment),
		zap.String("strategy", activeRollout.Strategy),
		zap.String("metadata", metadata),
		zap.Uint("rollout_id", activeRollout.ID),
		zap.Uint("config_id", activeRollout.ConfigID),
	)

	// Check if client is eligible for the rollout
	if s.isClientEligibleForRollout(activeRollout, metadata) {
		s.logger.Info("Client eligible for rollout, returning new config",
			zap.String("app", appName),
			zap.String("metadata", metadata),
		)
		// Client matches rollout rules, return new config
		return s.GetConfigVersion(appName, environment, int(activeRollout.ConfigID))
	}

	// Client doesn't match rollout rules
	if activeRollout.Strategy == "pilot" && activeRollout.CurrentPhase == "pilot" {
		s.logger.Info("Client not eligible for pilot rollout, looking for previous config",
			zap.String("app", appName),
			zap.String("metadata", metadata),
		)
		// For pilot rollout in pilot phase, try to find previous published config
		previousConfig, err := s.getPreviousPublishedConfig(app.ID, activeRollout.ID)
		if err != nil {
			s.logger.Warn("No previous configuration available for client",
				zap.String("app", appName),
				zap.String("metadata", metadata),
				zap.Error(err),
			)
			// No previous config available, return error
			return nil, fmt.Errorf("no previous configuration available for client")
		}

		s.logger.Info("Returning previous configuration for client",
			zap.String("app", appName),
			zap.String("metadata", metadata),
			zap.Uint("config_id", previousConfig.ID),
			zap.Int("config_version", previousConfig.Version),
		)
		return previousConfig, nil
	}

	// For full rollout, all clients should get the config
	// If we reach here, something is wrong
	s.logger.Error("Client not eligible for full rollout - this should not happen",
		zap.String("app", appName),
		zap.String("metadata", metadata),
	)
	return nil, fmt.Errorf("client not eligible for rollout")
}

func (s *ConfigService) isClientEligibleForRollout(rollout database.Rollout, metadata string) bool {
	if rollout.Strategy == "full" {
		// Full rollout - all clients get the new config
		return true
	}

	if rollout.Strategy == "pilot" {
		// For pilot rollout, check current phase
		if rollout.CurrentPhase == "full" {
			// Pilot has been promoted to full - all clients get the config
			return true
		}

		// Still in pilot phase - check rules
		if rollout.Rules == "" {
			s.logger.Error("Pilot rollout has no rules")
			return false
		}

		var rules map[string]string
		if err := json.Unmarshal([]byte(rollout.Rules), &rules); err != nil {
			s.logger.Error("Failed to unmarshal rollout rules",
				zap.String("rules", rollout.Rules),
				zap.Error(err),
			)
			return false
		}

		// Parse semicolon-separated metadata (e.g., "key1=value1;key2=value2")
		clientMetadata := make(map[string]string)
		if metadata != "" {
			pairs := strings.Split(metadata, ";")
			for _, pair := range pairs {
				if strings.Contains(pair, "=") {
					parts := strings.SplitN(pair, "=", 2)
					if len(parts) == 2 {
						clientMetadata[strings.ToLower(parts[0])] = strings.ToLower(parts[1])
					}
				}
			}
		}

		s.logger.Debug("Checking client eligibility for pilot rollout",
			zap.String("rollout_rules", rollout.Rules),
			zap.String("client_metadata", metadata),
			zap.String("current_phase", rollout.CurrentPhase),
			zap.Any("parsed_rules", rules),
			zap.Any("parsed_client_metadata", clientMetadata),
		)

		// Check if client metadata matches all rules
		for key, value := range rules {
			clientValue, exists := clientMetadata[strings.ToLower(key)]
			if !exists {
				s.logger.Debug("Client metadata missing required key",
					zap.String("required_key", key),
					zap.String("client_metadata", metadata),
				)
				return false
			}
			if strings.ToLower(clientValue) != strings.ToLower(value) {
				s.logger.Debug("Client metadata value mismatch",
					zap.String("key", key),
					zap.String("required_value", value),
					zap.String("client_value", clientValue),
				)
				return false
			}
		}

		s.logger.Debug("Client eligible for pilot rollout",
			zap.String("client_metadata", metadata),
		)
		return true
	}

	return false
}

// getPreviousPublishedConfig finds the most recent published config before the given rollout
func (s *ConfigService) getPreviousPublishedConfig(appID uint, currentRolloutID uint) (*database.Config, error) {
	s.logger.Info("Looking for previous published config",
		zap.Uint("app_id", appID),
		zap.Uint("current_rollout_id", currentRolloutID),
	)

	// Find the most recent rollout (active or completed) before the current one
	var previousRollout database.Rollout
	err := s.db.Where("app_id = ? AND id < ? AND (status = 'active' OR status = 'completed')", appID, currentRolloutID).
		Order("id DESC").
		First(&previousRollout).Error

	if err != nil {
		s.logger.Info("No previous rollout found, looking for most recent config",
			zap.Uint("app_id", appID),
		)
		// No previous rollout found, try to get the most recent config directly
		var config database.Config
		err = s.db.Joins("JOIN apps ON configs.app_id = apps.id").
			Where("apps.id = ?", appID).
			Order("configs.version DESC").
			First(&config).Error

		if err != nil {
			s.logger.Warn("No previous configuration available",
				zap.Uint("app_id", appID),
				zap.Error(err),
			)
			return nil, fmt.Errorf("no previous configuration available")
		}

		s.logger.Info("Found previous config from direct lookup",
			zap.Uint("app_id", appID),
			zap.Uint("config_id", config.ID),
			zap.Int("config_version", config.Version),
		)
		return &config, nil
	}

	s.logger.Info("Found previous rollout, getting its config",
		zap.Uint("app_id", appID),
		zap.Uint("previous_rollout_id", previousRollout.ID),
		zap.Uint("previous_config_id", previousRollout.ConfigID),
		zap.String("previous_rollout_status", previousRollout.Status),
	)

	// Get the config from the previous rollout
	var config database.Config
	err = s.db.Where("id = ?", previousRollout.ConfigID).First(&config).Error
	if err != nil {
		s.logger.Error("Failed to get config from previous rollout",
			zap.Uint("app_id", appID),
			zap.Uint("previous_rollout_id", previousRollout.ID),
			zap.Uint("previous_config_id", previousRollout.ConfigID),
			zap.Error(err),
		)
		return nil, err
	}

	s.logger.Info("Successfully retrieved previous config",
		zap.Uint("app_id", appID),
		zap.Uint("config_id", config.ID),
		zap.Int("config_version", config.Version),
	)

	return &config, nil
}

func (s *ConfigService) GetAppByName(appName string) (*database.App, error) {
	var app database.App
	err := s.db.Where("name = ?", appName).First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (s *ConfigService) GetAppByNameAndEnvironment(appName, environment string) (*database.App, error) {
	var app database.App
	err := s.db.Where("name = ? AND environment = ?", appName, environment).First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}
