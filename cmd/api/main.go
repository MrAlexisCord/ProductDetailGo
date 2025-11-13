package main

import (
	"log"

	ginSwagger "github.com/swaggo/gin-swagger"
	swaggerFiles "github.com/swaggo/files"

	"project/internal/api/middleware"
	"project/internal/api/routes"
	"project/internal/application/behaviors"
	"project/internal/application/contracts"
	contracts_persistence "project/internal/application/contracts/persistence"
	productHandlers "project/internal/application/features/products/handlers"
	categoryHandlers "project/internal/application/features/categories/handlers"
	"project/internal/application/mediator"
	"project/internal/application/statics/configurations"
	"project/internal/infrastructure/config"
	"project/internal/infrastructure/persistence"
	"project/pkg/logger"
	_ "project/docs" // Generated swagger docs

	"github.com/gin-gonic/gin"
)

// @title TechnicalTestAPI
// @version 1.0
// @description API migrated from .NET Clean Architecture to Go for Detail of Products

// @host localhost:8080
// @BasePath /api/v1
func main() {
	// Load configuration first (like .NET Program.cs)
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Configure static settings (for compatibility with .NET pattern)
	configurations.ConfigureApiSettings(cfg)

	// Setup dependencies with configuration
	app, database := setupApplication(cfg)

	// Defer closing the database until the program ends
	defer database.Close()

	// Start the server with configured port
	log.Printf("Starting server on :%s", cfg.Server.Port)
	if err := app.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// setupApplication configures all dependencies manually
// This replicates the .NET Program.cs dependency injection setup
func setupApplication(cfg *config.Config) (*gin.Engine, *persistence.Database) {
	// 1. Setup logger (equivalent to AddLogging in .NET)
	appLogger := logger.New()
	appLogger.Info("Configuring application dependencies")

	// 2. Setup infrastructure (database + unit of work)
	database, unitOfWork := setupInfrastructure(cfg, appLogger)
	// Remove defer from here - will be handled in main()

	// 3. Setup mediator with pipeline behaviors (equivalent to AddMediatR + AddBehaviors in .NET)
	mediator := setupMediator(appLogger, unitOfWork)

	// 4. Setup Gin router with middleware (equivalent to AddControllers in .NET)
	router := setupServer(cfg, mediator, appLogger)

	appLogger.Info("Application configured successfully")
	return router, database
}

// setupServer configures Gin router with middleware
func setupServer(cfg *config.Config, mediator contracts.Mediator, logger contracts.Logger) *gin.Engine {
	router := gin.New()
	
	// Global middleware
	router.Use(gin.Logger())
	router.Use(middleware.ErrorHandlerMiddleware())
	router.Use(middleware.NotFoundMiddleware())
	
	// Configure CORS (using configuration)
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", cfg.ApiAuth.Origin)
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})

	// Swagger documentation (equivalent to .NET UseSwagger + UseSwaggerUI)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Setup API routes
	routes.SetupV1Routes(router, mediator, logger)

	// Add health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "migration-api-go"})
	})

	return router
}

// setupInfrastructure configures database and unit of work
// This replicates the .NET ServiceExtension pattern for Infrastructure layer
func setupInfrastructure(cfg *config.Config, logger contracts.Logger) (*persistence.Database, contracts_persistence.IUnitOfWork) {
	// Setup database with configuration - using in-memory for now
	database, err := persistence.NewInMemoryDB(logger)
	if err != nil {
		log.Fatal("Failed to setup database:", err)
	}

	// Use the new seeding system with proper data
	isEmpty, err := database.IsDatabaseEmpty()
	if err == nil && isEmpty {
		logger.Info("🌱 Database is empty, starting comprehensive seed...")
		if err := database.SeedWithMasterData(); err != nil {
			logger.Warn("Master seeding failed", "error", err)
		}
	} else {
		logger.Info("📦 Database already contains data, skipping seed")
	}

	// Setup Unit of Work (new pattern)
	unitOfWork := persistence.NewUnitOfWork(database.DB, logger)

	return database, unitOfWork
}

// setupMediator configures the mediator with all handlers and behaviors
// This replicates the .NET ServiceExtension pattern for Application layer
func setupMediator(logger contracts.Logger, unitOfWork contracts_persistence.IUnitOfWork) *mediator.PipelineMediator {
	// Create mediator instance
	med := mediator.NewPipelineMediator(logger)

	// Register pipeline behaviors (equivalent to AddTransient<IPipelineBehavior> in .NET)
	med.RegisterBehavior(behaviors.NewUnhandledExceptionBehavior(logger))
	med.RegisterBehavior(behaviors.NewValidationBehavior(logger))
	med.RegisterBehavior(behaviors.NewLoggingBehavior(logger))

	// Register product QUERY handlers (CQRS Query Side)
	productDetailHandler := productHandlers.NewGetProductDetailQueryHandler(logger, unitOfWork)
	mediator.RegisterQueryHandler(med, productDetailHandler)

	// Register product list handler
	productListHandler := productHandlers.NewGetProductListQueryHandler(unitOfWork, logger)
	mediator.RegisterQueryHandler(med, productListHandler)

	// Register product COMMAND handlers (CQRS Command Side)
	createProductHandler := productHandlers.NewCreateProductCommandHandler(unitOfWork, logger)
	mediator.RegisterCommandHandler(med, createProductHandler)

	// Register category handlers
	categoryListHandler := categoryHandlers.NewGetCategoryListQueryHandler(unitOfWork, logger)
	mediator.RegisterQueryHandler(med, categoryListHandler)

	categoryDetailHandler := categoryHandlers.NewGetCategoryDetailQueryHandler(unitOfWork, logger)
	mediator.RegisterQueryHandler(med, categoryDetailHandler)

	logger.Info("Mediator configured with behaviors and handlers")
	return med
}