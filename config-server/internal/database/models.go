package database

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

const UserRoleAdmin = "admin"
const UserRoleEditor = "editor"
const UserRoleViewer = "viewer"

type User struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	Username  string         `gorm:"uniqueIndex;not null" json:"username"`
	Password  string         `gorm:"not null" json:"-"`
	Role      string         `gorm:"not null;default:'viewer'" json:"role" validate:"oneof=admin editor viewer"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type App struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	Name        string         `gorm:"not null" json:"name"`
	Environment string         `gorm:"not null;default:'default'" json:"environment"`
	Tokens      []AppToken     `json:"tokens,omitempty"`
	Configs     []Config       `json:"configs,omitempty"`
	Schema      *AppSchema     `json:"schema,omitempty"`
	Rollouts    []Rollout      `json:"rollouts,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName specifies the table name for App
func (App) TableName() string {
	return "apps"
}

// BeforeCreate adds composite unique constraint check
func (a *App) BeforeCreate(tx *gorm.DB) error {
	// Check if app with same name and environment already exists
	var existingApp App
	err := tx.Where("name = ? AND environment = ?", a.Name, a.Environment).First(&existingApp).Error
	if err == nil {
		return fmt.Errorf("application with name '%s' already exists in environment '%s'", a.Name, a.Environment)
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}
	return nil
}

type AppToken struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	AppID     uint           `gorm:"not null" json:"app_id"`
	App       App            `json:"app,omitempty"`
	Token     string         `gorm:"uniqueIndex;not null" json:"token"`
	LastUsed  *time.Time     `json:"last_used,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type AppSchema struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	AppID     uint           `gorm:"uniqueIndex;not null" json:"app_id"`
	App       App            `json:"app,omitempty"`
	Schema    string         `gorm:"type:text;not null" json:"schema"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Config struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	AppID     uint           `gorm:"not null" json:"app_id"`
	App       App            `json:"app,omitempty"`
	Version   int            `gorm:"not null" json:"version"`
	Data      string         `gorm:"type:text;not null" json:"data"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Rollout struct {
	ID           uint           `gorm:"primarykey" json:"id"`
	AppID        uint           `gorm:"not null" json:"app_id"`
	App          App            `json:"app,omitempty"`
	ConfigID     uint           `gorm:"not null" json:"config_id"`
	Config       Config         `json:"config,omitempty"`
	Strategy     string         `gorm:"not null;default:'full'" json:"strategy"` // "full" or "pilot"
	Status       string         `gorm:"not null;default:'draft'" json:"status"`  // "draft", "pilot", "full", "paused", "completed", "rolled_back"
	CurrentPhase string         `gorm:"default:'pilot'" json:"current_phase"`    // "pilot" or "full"
	Rules        string         `gorm:"type:text" json:"rules,omitempty"`        // JSON rules for pilot phase
	StartedAt    *time.Time     `json:"started_at,omitempty"`
	CompletedAt  *time.Time     `json:"completed_at,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type Client struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	AppID     uint           `gorm:"not null" json:"app_id"`
	App       App            `json:"app,omitempty"`
	Token     string         `gorm:"not null" json:"token"`
	Metadata  string         `gorm:"type:text" json:"metadata,omitempty"`
	Version   string         `json:"version,omitempty"`
	LastSeen  time.Time      `json:"last_seen"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
