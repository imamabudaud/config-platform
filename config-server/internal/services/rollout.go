package services

import (
	"config-server/internal/database"
	"fmt"
	"time"

	"gorm.io/gorm"
	"go.uber.org/zap"
)

type RolloutService struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewRolloutService(db *gorm.DB, logger *zap.Logger) *RolloutService {
	return &RolloutService{
		db:     db,
		logger: logger,
	}
}

func (s *RolloutService) StartRollout(appName, environment string, configID uint, strategy string, rules string) (*database.Rollout, error) {
	app, err := s.GetAppByNameAndEnvironment(appName, environment)
	if err != nil {
		return nil, err
	}

	// Validate strategy
	if strategy != "full" && strategy != "pilot" {
		return nil, fmt.Errorf("invalid strategy: %s. Must be 'full' or 'pilot'", strategy)
	}

	// Validate rules if strategy is pilot-based
	if strategy == "pilot" && rules == "" {
		return nil, fmt.Errorf("rules are required for pilot rollout")
	}

	// Set initial phase and status
	currentPhase := "pilot"
	if strategy == "full" {
		currentPhase = "full"
	}

	rollout := &database.Rollout{
		AppID:        app.ID,
		ConfigID:     configID,
		Strategy:     strategy,
		CurrentPhase: currentPhase,
		Rules:        rules,
		Status:       "active",
		StartedAt:    &time.Time{},
	}

	*rollout.StartedAt = time.Now()

	if err := s.db.Create(rollout).Error; err != nil {
		return nil, err
	}

	return rollout, nil
}

func (s *RolloutService) GetRolloutStatus(appName, environment string) (*database.Rollout, error) {
	var rollout database.Rollout
	err := s.db.Joins("JOIN apps ON rollouts.app_id = apps.id").
		Where("apps.name = ? AND apps.environment = ? AND rollouts.status = 'active'", appName, environment).
		Order("rollouts.created_at DESC").
		First(&rollout).Error
	
	if err != nil {
		return nil, err
	}
	
	return &rollout, nil
}

func (s *RolloutService) PauseRollout(appName, environment string) error {
	rollout, err := s.GetRolloutStatus(appName, environment)
	if err != nil {
		return err
	}

	rollout.Status = "paused"
	return s.db.Save(rollout).Error
}

func (s *RolloutService) ResumeRollout(appName, environment string) error {
	rollout, err := s.GetRolloutStatus(appName, environment)
	if err != nil {
		return err
	}

	rollout.Status = "active"
	return s.db.Save(rollout).Error
}

func (s *RolloutService) CompleteRollout(appName, environment string) error {
	rollout, err := s.GetRolloutStatus(appName, environment)
	if err != nil {
		return err
	}

	rollout.Status = "completed"
	completedAt := time.Now()
	rollout.CompletedAt = &completedAt
	return s.db.Save(rollout).Error
}

// PromoteToFull promotes a pilot rollout to full rollout
func (s *RolloutService) PromoteToFull(appName, environment string) error {
	rollout, err := s.GetRolloutStatus(appName, environment)
	if err != nil {
		return err
	}

	if rollout.Strategy != "pilot" {
		return fmt.Errorf("can only promote pilot rollouts to full")
	}

	if rollout.CurrentPhase != "pilot" {
		return fmt.Errorf("rollout is already in full phase")
	}

	rollout.CurrentPhase = "full"
	rollout.Rules = "" // No rules needed for full rollout
	return s.db.Save(rollout).Error
}

func (s *RolloutService) GetAppByName(appName string) (*database.App, error) {
	var app database.App
	err := s.db.Where("name = ?", appName).First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (s *RolloutService) GetAppByNameAndEnvironment(appName, environment string) (*database.App, error) {
	var app database.App
	err := s.db.Where("name = ? AND environment = ?", appName, environment).First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}
