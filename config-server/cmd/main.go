package main

import (
	"config-server/internal/config"
	"config-server/internal/database"
	"config-server/internal/handlers"
	"config-server/internal/middleware"
	"config-server/internal/services"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	cfg := config.Load()
	logger.Info("Configuration loaded",
		zap.String("db_driver", cfg.Database.Driver),
		zap.String("db_database", cfg.Database.Database),
		zap.String("server_port", cfg.Server.Port),
	)

	db, err := database.Connect(cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	logger.Info("Database connected successfully")

	if err := database.Migrate(db); err != nil {
		logger.Fatal("Failed to migrate database", zap.Error(err))
	}

	// Create services
	appService := services.NewAppService(db, logger)
	configService := services.NewConfigService(db, logger)
	schemaService := services.NewSchemaService(db, logger)
	rolloutService := services.NewRolloutService(db, logger)
	userService := services.NewUserService(db, logger)
	authService := services.NewAuthService(db, cfg.JWT, logger)
	validationService := services.NewValidationService(cfg)

	// Load RBAC configuration
	rbacConfigData, err := os.ReadFile("config/rbac.yaml")
	if err != nil {
		logger.Fatal("Failed to read RBAC config", zap.Error(err))
	}

	rbacService, err := services.NewRBACService(rbacConfigData)
	if err != nil {
		logger.Fatal("Failed to create RBAC service", zap.Error(err))
	}
	logger.Info("RBAC service initialized successfully")

	// Create default admin user
	if err := userService.CreateDefaultAdmin(); err != nil {
		logger.Warn("Failed to create default admin user", zap.Error(err))
	} else {
		logger.Info("Default admin user created or already exists")
	}

	router := gin.Default()

	router.Use(middleware.CORS())
	router.Use(middleware.RequestLogger(logger))

	api := router.Group("/api/v1")

	auth := api.Group("/auth")
	{
		auth.POST("/login", handlers.Login(authService))
	}

	// Public endpoint for getting available environments
	api.GET("/environments", handlers.GetEnvironments(validationService))

	apps := api.Group("/apps")
	apps.Use(middleware.AuthRequired(authService))
	apps.Use(middleware.RBACRequired(rbacService))
	{
		apps.GET("", handlers.ListApps(appService))
		apps.POST("", handlers.CreateApp(appService, validationService))

		// Schema management
		apps.POST("/:app/:env/schema", handlers.DefineSchema(schemaService))
		apps.GET("/:app/:env/schema", handlers.GetSchema(schemaService))

		// Config management - now returns all versions, latest first
		apps.GET("/:app/:env/config", handlers.ListConfigs(configService))
		apps.POST("/:app/:env/config", handlers.CreateConfig(configService, schemaService))
		apps.GET("/:app/:env/config/latest", handlers.GetLatestConfig(configService))
		apps.GET("/:app/:env/config/:version", handlers.GetConfigVersion(configService))
		apps.GET("/:app/:env/config/diff", handlers.GetConfigDiff(configService))

		// Rollout management
		apps.POST("/:app/:env/rollout", handlers.StartRollout(rolloutService))
		apps.GET("/:app/:env/rollout/status", handlers.GetRolloutStatus(rolloutService))
		apps.POST("/:app/:env/rollout/promote", handlers.PromoteRolloutToFull(rolloutService))

		// Token management
		apps.GET("/:app/:env/tokens", handlers.ListTokens(appService))
		apps.POST("/:app/:env/tokens", handlers.GenerateToken(appService))
		apps.DELETE("/:app/:env/tokens/:token", handlers.RemoveToken(appService))

		// App config management
		apps.GET("/environments", handlers.GetEnvironments(validationService))
	}

	clients := api.Group("/clients")
	clients.Use(middleware.AuthRequired(authService))
	clients.Use(middleware.RBACRequired(rbacService))
	{
		clients.GET("", handlers.ListClients(appService))
	}

	users := api.Group("/users")
	users.Use(middleware.AuthRequired(authService))
	users.Use(middleware.RBACRequired(rbacService))
	{
		users.GET("", handlers.ListUsers(userService))
		users.POST("", handlers.CreateUser(userService))
		users.PUT("/:id/password", handlers.ChangePassword(userService))
		users.DELETE("/:id", handlers.DeleteUser(userService, authService))
	}

	client := api.Group("/client")
	client.Use(middleware.ClientAuthRequired(appService))
	{
		client.GET("/:app/config", handlers.GetClientConfig(configService, rolloutService, appService))
		client.POST("/:app/heartbeat", handlers.ClientHeartbeat(appService))
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	logger.Info("Starting config server", zap.String("port", cfg.Server.Port))
	if err := router.Run(":" + cfg.Server.Port); err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
}
