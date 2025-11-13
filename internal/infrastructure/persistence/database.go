package persistence

import (
	"fmt"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"project/internal/application/contracts"
	"project/internal/infrastructure/persistence/migrations"
	"project/internal/infrastructure/persistence/seeds"
)

// Database wraps the GORM DB instance
type Database struct {
	DB     *gorm.DB
	logger contracts.Logger
}

// NewInMemoryDB creates a new in-memory SQLite database
// This replicates the .NET Entity Framework setup but with GORM
func NewInMemoryDB(appLogger contracts.Logger) (*Database, error) {
	// Configure GORM logger to be less verbose
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	}
	
	// Create in-memory SQLite database (equivalent to UseSqlServer with in-memory provider in .NET)
	db, err := gorm.Open(sqlite.Open(":memory:"), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to in-memory database: %w", err)
	}
	
	appLogger.Info("In-memory database connection established")
	
	database := &Database{
		DB:     db,
		logger: appLogger,
	}
	
	// Auto-migrate tables (equivalent to EF migrations in .NET)
	if err := database.migrate(); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}
	
	appLogger.Info("Database migration completed successfully")
	return database, nil
}

// NewDatabase creates a new file-based SQLite database with auto-migrations
func NewDatabase(databasePath string, appLogger contracts.Logger) (*Database, error) {
	// Configure GORM logger
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	}
	
	// Create file-based SQLite database
	db, err := gorm.Open(sqlite.Open(databasePath), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	
	appLogger.Info("Database connection established", "path", databasePath)
	
	database := &Database{
		DB:     db,
		logger: appLogger,
	}
	
	// FASE 1: Ejecutar migraciones automáticamente al iniciar la aplicación
	appLogger.Info("🔧 Starting database auto-migration...")
	
	if err := database.migrate(); err != nil {
		return nil, fmt.Errorf("auto migration failed: %w", err)
	}
	
	appLogger.Info("✅ Auto-migration completed successfully")
	
	// FASE 2: Verificar si necesitamos datos semilla
	isEmpty, err := database.IsDatabaseEmpty()
	if err != nil {
		return nil, fmt.Errorf("failed to check if database is empty: %w", err)
	}
	
	if isEmpty {
		appLogger.Info("🌱 Database is empty, starting seed process...")
		if err := database.SeedWithMasterData(); err != nil {
			appLogger.Error("Seeding failed, but continuing...", "error", err)
		}
	} else {
		appLogger.Info("📦 Database already contains data, skipping seed")
	}
	
	return database, nil
}

// migrate runs auto-migration for all entities
// This is equivalent to running EF migrations in .NET
func (db *Database) migrate() error {
	// Ejecutar auto-migración de todas las entidades usando el sistema profesional
	if err := migrations.AutoMigrate(db.DB); err != nil {
		db.logger.Error("Auto-migration failed", "error", err)
		return err
	}
	
	// Crear índices personalizados para optimizar queries
	if err := migrations.CreateIndexes(db.DB); err != nil {
		db.logger.Error("Index creation failed", "error", err)
		return err
	}
	
	// Crear triggers para consistencia de datos
	if err := migrations.CreateTriggers(db.DB); err != nil {
		db.logger.Error("Trigger creation failed", "error", err)
		return err
	}
	
	db.logger.Debug("Auto-migration, indexes and triggers completed")
	return nil
}

// SeedWithMasterData ejecuta el proceso completo de seeding
func (db *Database) SeedWithMasterData() error {
	return seeds.SeedMasterData(db.DB, db.logger)
}

// IsDatabaseSeeded verifica si la base de datos ya tiene datos
func (db *Database) IsDatabaseSeeded() (bool, error) {
	return seeds.IsDatabaseSeeded(db.DB)
}

// IsDatabaseEmpty verifica si la base de datos está vacía para decidir si hacer seed
func (db *Database) IsDatabaseEmpty() (bool, error) {
	var count int64
	
	// Verificar si hay productos (tabla principal del negocio)
	if err := db.DB.Table("products").Count(&count).Error; err != nil {
		return false, err
	}
	
	return count == 0, nil
}

// Close closes the database connection
func (db *Database) Close() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}
	
	if err := sqlDB.Close(); err != nil {
		db.logger.Error("Failed to close database connection", "error", err)
		return err
	}
	
	db.logger.Info("Database connection closed")
	return nil
}

// SeedData is a legacy function kept for compatibility (now unused)
func (db *Database) SeedData() error {
	// This function has been replaced by the new seeding system
	db.logger.Debug("Legacy seed function called - use SeedWithMasterData instead")
	return nil
}