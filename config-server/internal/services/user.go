package services

import (
	"config-server/internal/database"
	"errors"
	"fmt"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewUserService(db *gorm.DB, logger *zap.Logger) *UserService {
	return &UserService{
		db:     db,
		logger: logger,
	}
}

func (s *UserService) CreateUser(username, password, role string) (*database.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &database.User{
		Username: username,
		Password: string(hashedPassword),
		Role:     role,
	}

	if err := s.db.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) ChangePassword(userID uint, newPassword string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.db.Model(&database.User{}).Where("id = ?", userID).Update("password", string(hashedPassword)).Error
}

func (s *UserService) GetUserByID(userID uint) (*database.User, error) {
	var user database.User
	err := s.db.First(&user, userID).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserService) GetUserByUsername(username string) (*database.User, error) {
	var user database.User
	err := s.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserService) ListUsers() ([]database.User, error) {
	var users []database.User
	err := s.db.Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (s *UserService) DeleteUser(userID uint, currentUserID uint) error {
	// Prevent user from deleting themselves
	if userID == currentUserID {
		return errors.New("cannot delete your own account")
	}

	// Check if user exists
	var user database.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return err
	}

	// Prevent deletion of the last admin user
	if user.Role == "admin" {
		var adminCount int64
		s.db.Model(&database.User{}).Where("role = ?", "admin").Count(&adminCount)
		if adminCount <= 1 {
			return errors.New("cannot delete the last admin user")
		}
	}

	return s.db.Delete(&user).Error
}

func (s *UserService) CreateDefaultAdmin() error {
	if s.db == nil {
		return errors.New("database connection not initialized")
	}

	var count int64
	s.db.Model(&database.User{}).Count(&count)

	if count > 0 {
		return nil
	}

	_, err := s.CreateUser("admin", "admin", "admin")
	if err != nil {
		return fmt.Errorf("failed to create default admin user: %w", err)
	}

	return nil
}
