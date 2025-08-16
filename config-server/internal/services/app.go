package services

import (
	"config-server/internal/database"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type AppService struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewAppService(db *gorm.DB, logger *zap.Logger) *AppService {
	return &AppService{
		db:     db,
		logger: logger,
	}
}

func (s *AppService) ListApps() ([]database.App, error) {
	var apps []database.App
	err := s.db.Preload("Tokens").Preload("Configs").Find(&apps).Error
	return apps, err
}

func (s *AppService) CreateApp(name, environment string) (*database.App, error) {
	app := &database.App{
		Name:        name,
		Environment: environment,
	}

	if err := s.db.Create(app).Error; err != nil {
		return nil, err
	}

	return app, nil
}

func (s *AppService) GetApp(name string) (*database.App, error) {
	var app database.App
	err := s.db.Where("name = ?", name).Preload("Tokens").Preload("Configs").First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (s *AppService) GetAppByNameAndEnvironment(name, environment string) (*database.App, error) {
	var app database.App
	err := s.db.Where("name = ? AND environment = ?", name, environment).Preload("Tokens").Preload("Configs").First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (s *AppService) ListTokens(appName, environment string) ([]database.AppToken, error) {
	app, err := s.GetAppByNameAndEnvironment(appName, environment)
	if err != nil {
		return nil, err
	}

	var tokens []database.AppToken
	err = s.db.Where("app_id = ?", app.ID).Find(&tokens).Error
	return tokens, err
}

func (s *AppService) GenerateToken(appName, environment string) (*database.AppToken, error) {
	app, err := s.GetAppByNameAndEnvironment(appName, environment)
	if err != nil {
		return nil, err
	}

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, err
	}

	appToken := &database.AppToken{
		AppID: app.ID,
		Token: hex.EncodeToString(tokenBytes),
	}

	if err := s.db.Create(appToken).Error; err != nil {
		return nil, err
	}

	return appToken, nil
}

func (s *AppService) RemoveToken(appName, environment, token string) error {
	app, err := s.GetAppByNameAndEnvironment(appName, environment)
	if err != nil {
		return err
	}

	return s.db.Where("app_id = ? AND token = ?", app.ID, token).Delete(&database.AppToken{}).Error
}

func (s *AppService) ValidateToken(token string) (*database.App, error) {
	var appToken database.AppToken
	err := s.db.Where("token = ?", token).Preload("App").First(&appToken).Error
	if err != nil {
		return nil, err
	}

	return &appToken.App, nil
}

func (s *AppService) ListClients() ([]database.Client, error) {
	var clients []database.Client
	err := s.db.Preload("App").Find(&clients).Error
	return clients, err
}

func (s *AppService) UpdateClientHeartbeat(appName, environment, token, metadata, version string) error {
	app, err := s.GetAppByNameAndEnvironment(appName, environment)
	if err != nil {
		return err
	}

	var client database.Client
	err = s.db.Where("app_id = ? AND token = ?", app.ID, token).First(&client).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		client = database.Client{
			AppID:    app.ID,
			Token:    token,
			Metadata: metadata,
			Version:  version,
			LastSeen: time.Now(),
		}
		return s.db.Create(&client).Error
	} else if err != nil {
		return err
	}

	client.Metadata = metadata
	client.Version = version
	client.LastSeen = time.Now()

	return s.db.Save(&client).Error
}

func (s *AppService) UpdateTokenLastUsed(token string) error {
	now := time.Now()
	return s.db.Model(&database.AppToken{}).
		Where("token = ?", token).
		Update("last_used", now).Error
}
