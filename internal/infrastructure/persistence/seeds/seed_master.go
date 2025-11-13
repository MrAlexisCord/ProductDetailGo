package seeds

import (
	"gorm.io/gorm"
	"project/internal/application/contracts"
)

// SeedMasterData ejecuta todo el proceso de seeding en orden
func SeedMasterData(db *gorm.DB, logger contracts.Logger) error {
	logger.Info("🌱 Starting minimal database seeding for fast development...")

	// Solo datos mínimos para testing rápido
	if err := SeedMinimalData(db); err != nil {
		logger.Error("Failed to seed minimal data", "error", err)
		return err
	}

	logger.Info("✅ Minimal database seeding completed successfully!")
	return nil
}

// IsDatabaseSeeded verifica si ya hay datos en la base de datos
func IsDatabaseSeeded(db *gorm.DB) (bool, error) {
	var count int64
	
	// Verificar si hay categorías
	if err := db.Table("categories").Count(&count).Error; err != nil {
		return false, err
	}
	
	return count > 0, nil
}