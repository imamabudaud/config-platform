package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	App      AppConfig      `mapstructure:"app"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
}

type DatabaseConfig struct {
	Driver   string `mapstructure:"driver"`
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
	DSN      string `mapstructure:"dsn"`
}

type JWTConfig struct {
	Secret     string `mapstructure:"secret"`
	Expiration int    `mapstructure:"expiration"`
}

type AppConfig struct {
	Environments []string `mapstructure:"environments"`
}

func Load() *Config {
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("database.driver", "sqlite")
	viper.SetDefault("database.database", "config.db")
	viper.SetDefault("jwt.expiration", 24)
	viper.SetDefault("app.environments", []string{"dev", "staging", "production"})

	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")

	// For local development, try config.local.yaml first
	viper.SetConfigName("config.local")
	if err := viper.ReadInConfig(); err == nil {
		fmt.Println("Using local config file")
	} else {
		// Fall back to regular config
		viper.SetConfigName("config")
		if err := viper.ReadInConfig(); err != nil {
			fmt.Println("No config file found, using defaults")
		}
	}

	// Set up environment variable mapping
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.BindEnv("jwt.secret", "JWT_SECRET")
	viper.BindEnv("jwt.expiration", "JWT_EXPIRATION")
	viper.BindEnv("database.driver", "DB_DRIVER")
	viper.BindEnv("database.database", "DB_DATABASE")

	// For local development, disable automatic env to prioritize config file
	if os.Getenv("GO_ENV") != "production" {
		fmt.Println("Local development mode - using config file values")
	} else {
		viper.AutomaticEnv()
	}

	if err := viper.ReadInConfig(); err != nil {
		// Use defaults if no config file found
	}

	config := &Config{}
	if err := viper.Unmarshal(config); err != nil {
		panic(err)
	}

	// Debug logging for JWT configuration
	fmt.Printf("JWT Secret: %s\n", config.JWT.Secret)
	fmt.Printf("JWT Expiration: %d\n", config.JWT.Expiration)

	// Debug logging for App configuration
	fmt.Printf("App Environments: %v\n", config.App.Environments)

	return config
}
