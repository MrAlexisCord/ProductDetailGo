package seeds

import (
	"gorm.io/gorm"
	"github.com/shopspring/decimal"
	"project/internal/infrastructure/persistence/models"
)

// SeedMinimalData crea datos mínimos para testing del Item Detail API
func SeedMinimalData(db *gorm.DB) error {
	// Crear una categoría simple
	category := models.Category{
		ID:       1,
		Name:     "Electrónicos",
		Slug:     "electronicos",
		Path:     "/electronicos",
		Level:    0,
		IsActive: true,
	}
	db.FirstOrCreate(&category, "id = ?", category.ID)

	// Crear una marca simple
	brand := models.Brand{
		ID:       1,
		Name:     "Apple",
		Slug:     "apple",
		IsActive: true,
	}
	db.FirstOrCreate(&brand, "id = ?", brand.ID)

	// Crear un seller simple
	seller := models.Seller{
		ID:              1,
		BusinessName:    "TecnoStore",
		DisplayName:     "TecnoStore",
		Email:           "test@tecnostore.com",
		ReputationLevel: "gold",
		ReputationScore: 4.5,
		IsVerified:      true,
		IsActive:        true,
	}
	db.FirstOrCreate(&seller, "id = ?", seller.ID)

	// Crear productos simples para testing
	products := []models.Product{
		{
			ID:                "MLU123456789",
			Title:             "iPhone 15 Pro Max 256GB",
			CategoryID:        1,
			BrandID:           int64Ptr(1),
			SellerID:          1,
			Price:             decimal.NewFromFloat(1599999),
			Currency:          "ARS",
			AvailableQuantity: 10,
			Permalink:         "/MLU-123456789-iphone-15-pro-max",
			Status:            "active",
		},
		{
			ID:                "MLU234567890",
			Title:             "Samsung Galaxy S24 Ultra",
			CategoryID:        1,
			SellerID:          1,
			Price:             decimal.NewFromFloat(1299999),
			Currency:          "ARS",
			AvailableQuantity: 5,
			Permalink:         "/MLU-234567890-samsung-galaxy-s24",
			Status:            "active",
		},
	}

	for _, product := range products {
		db.FirstOrCreate(&product, "id = ?", product.ID)
	}

	return nil
}