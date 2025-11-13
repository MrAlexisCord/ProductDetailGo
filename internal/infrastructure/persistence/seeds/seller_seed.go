package seeds

import (
	"time"
	"gorm.io/gorm"
	"project/internal/infrastructure/persistence/models"
)

// SeedSellers crea vendedores de ejemplo con diferentes niveles de reputación
func SeedSellers(db *gorm.DB) error {
	sellers := []models.Seller{
		{
			ID:              1,
			BusinessName:    "TecnoStore Argentina S.A.",
			DisplayName:     "TecnoStore",
			Email:           "contacto@tecnostore.com.ar",
			Phone:           stringPtr("+54911234567"),
			ReputationLevel: "platinum",
			ReputationScore: 4.9,
			TotalSales:      5420,
			SellerSince:     time.Date(2018, 3, 15, 0, 0, 0, 0, time.UTC),
			Location:        "CABA, Buenos Aires",
			IsVerified:      true,
			IsActive:        true,
		},
		{
			ID:              2,
			BusinessName:    "ElectroMax S.R.L.",
			DisplayName:     "ElectroMax",
			Email:           "ventas@electromax.com.ar",
			Phone:           stringPtr("+54911345678"),
			ReputationLevel: "gold",
			ReputationScore: 4.7,
			TotalSales:      2180,
			SellerSince:     time.Date(2019, 7, 22, 0, 0, 0, 0, time.UTC),
			Location:        "Córdoba, Córdoba",
			IsVerified:      true,
			IsActive:        true,
		},
		{
			ID:              3,
			BusinessName:    "Digital Plaza",
			DisplayName:     "Digital Plaza",
			Email:           "info@digitalplaza.com",
			Phone:           stringPtr("+54911456789"),
			ReputationLevel: "gold",
			ReputationScore: 4.5,
			TotalSales:      1850,
			SellerSince:     time.Date(2020, 1, 10, 0, 0, 0, 0, time.UTC),
			Location:        "Rosario, Santa Fe",
			IsVerified:      true,
			IsActive:        true,
		},
		{
			ID:              4,
			BusinessName:    "Hogar y Diseño S.A.",
			DisplayName:     "HogarDesign",
			Email:           "ventas@hogardesign.com.ar",
			Phone:           stringPtr("+54911567890"),
			ReputationLevel: "silver",
			ReputationScore: 4.2,
			TotalSales:      890,
			SellerSince:     time.Date(2020, 9, 5, 0, 0, 0, 0, time.UTC),
			Location:        "Mendoza, Mendoza",
			IsVerified:      true,
			IsActive:        true,
		},
		{
			ID:              5,
			BusinessName:    "Fashion Forward",
			DisplayName:     "FashionFwd",
			Email:           "contacto@fashionforward.com.ar",
			Phone:           stringPtr("+54911678901"),
			ReputationLevel: "silver",
			ReputationScore: 4.1,
			TotalSales:      650,
			SellerSince:     time.Date(2021, 4, 18, 0, 0, 0, 0, time.UTC),
			Location:        "La Plata, Buenos Aires",
			IsVerified:      true,
			IsActive:        true,
		},
		{
			ID:              6,
			BusinessName:    "Deportes Extremos",
			DisplayName:     "DeportesXtrm",
			Email:           "info@deportesextremos.com",
			Phone:           stringPtr("+54911789012"),
			ReputationLevel: "bronze",
			ReputationScore: 3.9,
			TotalSales:      320,
			SellerSince:     time.Date(2021, 11, 8, 0, 0, 0, 0, time.UTC),
			Location:        "Bariloche, Río Negro",
			IsVerified:      false,
			IsActive:        true,
		},
		{
			ID:              7,
			BusinessName:    "Libros y Cultura",
			DisplayName:     "LibrosCultura",
			Email:           "ventas@libroscultura.com.ar",
			Phone:           stringPtr("+54911890123"),
			ReputationLevel: "bronze",
			ReputationScore: 3.7,
			TotalSales:      185,
			SellerSince:     time.Date(2022, 2, 14, 0, 0, 0, 0, time.UTC),
			Location:        "Tucumán, Tucumán",
			IsVerified:      false,
			IsActive:        true,
		},
		{
			ID:              8,
			BusinessName:    "AutoRepuestos del Sur",
			DisplayName:     "AutoSur",
			Email:           "contacto@autosur.com.ar",
			Phone:           stringPtr("+54911901234"),
			ReputationLevel: "bronze",
			ReputationScore: 3.8,
			TotalSales:      420,
			SellerSince:     time.Date(2022, 6, 30, 0, 0, 0, 0, time.UTC),
			Location:        "Mar del Plata, Buenos Aires",
			IsVerified:      false,
			IsActive:        true,
		},
	}

	// Usar Create para manejar automáticamente los timestamps
	for _, seller := range sellers {
		if err := db.FirstOrCreate(&seller, "email = ?", seller.Email).Error; err != nil {
			return err
		}
	}

	return nil
}