package services

import (
	"config-server/internal/database"
	"encoding/json"
	"errors"
	"strings"

	"github.com/xeipuuv/gojsonschema"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type SchemaService struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewSchemaService(db *gorm.DB, logger *zap.Logger) *SchemaService {
	return &SchemaService{
		db:     db,
		logger: logger,
	}
}

func (s *SchemaService) DefineSchema(appName, environment, schema string) (*database.AppSchema, error) {
	// Validate JSON schema format
	if err := s.validateJSONSchema(schema); err != nil {
		return nil, err
	}

	// Get app by name and environment
	app, err := s.getAppByNameAndEnvironment(appName, environment)
	if err != nil {
		return nil, err
	}

	// Check if schema already exists
	var existingSchema database.AppSchema
	err = s.db.Where("app_id = ?", app.ID).First(&existingSchema).Error

	if err == nil {
		// Schema exists, update it
		existingSchema.Schema = schema
		if err := s.db.Save(&existingSchema).Error; err != nil {
			return nil, err
		}
		return &existingSchema, nil
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		// Schema doesn't exist, create new one
		newSchema := &database.AppSchema{
			AppID:  app.ID,
			Schema: schema,
		}
		if err := s.db.Create(newSchema).Error; err != nil {
			return nil, err
		}
		return newSchema, nil
	}

	return nil, err
}

func (s *SchemaService) GetSchema(appName, environment string) (*database.AppSchema, error) {
	app, err := s.getAppByNameAndEnvironment(appName, environment)
	if err != nil {
		return nil, err
	}

	var schema database.AppSchema
	err = s.db.Where("app_id = ?", app.ID).First(&schema).Error
	if err != nil {
		return nil, err
	}

	return &schema, nil
}

func (s *SchemaService) ValidateDataAgainstSchema(appName, environment, data string) error {
	schema, err := s.GetSchema(appName, environment)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("no schema defined for this application")
		}
		return err
	}

	// Parse the data to validate it's valid JSON
	var jsonData interface{}
	if err := json.Unmarshal([]byte(data), &jsonData); err != nil {
		return errors.New("invalid JSON data")
	}

	// Parse the schema to validate it's valid JSON Schema
	var jsonSchema interface{}
	if err := json.Unmarshal([]byte(schema.Schema), &jsonSchema); err != nil {
		return errors.New("invalid JSON schema")
	}

	// Create JSON Schema loader
	schemaLoader := gojsonschema.NewStringLoader(schema.Schema)
	documentLoader := gojsonschema.NewStringLoader(data)

	// Validate the data against the schema
	result, err := gojsonschema.Validate(schemaLoader, documentLoader)
	if err != nil {
		return errors.New("schema validation error: " + err.Error())
	}

	if !result.Valid() {
		// Build detailed error message
		var errorDetails []string
		for _, err := range result.Errors() {
			errorDetails = append(errorDetails, err.String())
		}
		return errors.New("data validation failed: " + strings.Join(errorDetails, "; "))
	}

	return nil
}

func (s *SchemaService) validateJSONSchema(schema string) error {
	var jsonSchema interface{}
	if err := json.Unmarshal([]byte(schema), &jsonSchema); err != nil {
		return errors.New("invalid JSON schema format")
	}
	return nil
}

func (s *SchemaService) getAppByName(appName string) (*database.App, error) {
	var app database.App
	err := s.db.Where("name = ?", appName).First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (s *SchemaService) getAppByNameAndEnvironment(appName, environment string) (*database.App, error) {
	var app database.App
	err := s.db.Where("name = ? AND environment = ?", appName, environment).First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}
