package seeds

import (
	"gorm.io/gorm"
	"github.com/shopspring/decimal"
	"project/internal/infrastructure/persistence/models"
)

// SeedShippingAndLocations crea opciones de envío y ubicaciones para Argentina
func SeedShippingAndLocations(db *gorm.DB) error {
	// Primero crear ubicaciones de Argentina
	if err := seedLocations(db); err != nil {
		return err
	}

	// Luego crear opciones de envío base (sin productos específicos por ahora)
	return nil
}

// seedLocations crea ubicaciones principales de Argentina
func seedLocations(db *gorm.DB) error {
	locations := []models.Location{
		{
			ID:          1,
			CountryCode: "AR",
			CountryName: "Argentina",
			StateCode:   stringPtr("C"),
			StateName:   stringPtr("Ciudad Autónoma de Buenos Aires"),
			CityName:    stringPtr("Buenos Aires"),
			PostalCode:  stringPtr("1000"),
			Latitude:    decimalPtr("34.6037"),
			Longitude:   decimalPtr("58.3816"),
			IsActive:    true,
		},
		{
			ID:          2,
			CountryCode: "AR",
			CountryName: "Argentina",
			StateCode:   stringPtr("B"),
			StateName:   stringPtr("Buenos Aires"),
			CityName:    stringPtr("La Plata"),
			PostalCode:  stringPtr("1900"),
			Latitude:    decimalPtr("34.9214"),
			Longitude:   decimalPtr("57.9544"),
			IsActive:    true,
		},
		{
			ID:          3,
			CountryCode: "AR",
			CountryName: "Argentina",
			StateCode:   stringPtr("X"),
			StateName:   stringPtr("Córdoba"),
			CityName:    stringPtr("Córdoba"),
			PostalCode:  stringPtr("5000"),
			Latitude:    decimalPtr("31.4201"),
			Longitude:   decimalPtr("64.1888"),
			IsActive:    true,
		},
		{
			ID:          4,
			CountryCode: "AR",
			CountryName: "Argentina",
			StateCode:   stringPtr("S"),
			StateName:   stringPtr("Santa Fe"),
			CityName:    stringPtr("Rosario"),
			PostalCode:  stringPtr("2000"),
			Latitude:    decimalPtr("32.9442"),
			Longitude:   decimalPtr("60.6505"),
			IsActive:    true,
		},
		{
			ID:          5,
			CountryCode: "AR",
			CountryName: "Argentina",
			StateCode:   stringPtr("M"),
			StateName:   stringPtr("Mendoza"),
			CityName:    stringPtr("Mendoza"),
			PostalCode:  stringPtr("5500"),
			Latitude:    decimalPtr("32.8895"),
			Longitude:   decimalPtr("68.8458"),
			IsActive:    true,
		},
		{
			ID:          6,
			CountryCode: "AR",
			CountryName: "Argentina",
			StateCode:   stringPtr("T"),
			StateName:   stringPtr("Tucumán"),
			CityName:    stringPtr("San Miguel de Tucumán"),
			PostalCode:  stringPtr("4000"),
			Latitude:    decimalPtr("26.8083"),
			Longitude:   decimalPtr("65.2176"),
			IsActive:    true,
		},
		{
			ID:          7,
			CountryCode: "AR",
			CountryName: "Argentina",
			StateCode:   stringPtr("R"),
			StateName:   stringPtr("Río Negro"),
			CityName:    stringPtr("San Carlos de Bariloche"),
			PostalCode:  stringPtr("8400"),
			Latitude:    decimalPtr("41.1335"),
			Longitude:   decimalPtr("71.3103"),
			IsActive:    true,
		},
		{
			ID:          8,
			CountryCode: "AR",
			CountryName: "Argentina",
			StateCode:   stringPtr("B"),
			StateName:   stringPtr("Buenos Aires"),
			CityName:    stringPtr("Mar del Plata"),
			PostalCode:  stringPtr("7600"),
			Latitude:    decimalPtr("38.0055"),
			Longitude:   decimalPtr("57.5426"),
			IsActive:    true,
		},
	}

	for _, location := range locations {
		if err := db.FirstOrCreate(&location, "country_code = ? AND state_code = ? AND city_name = ?", 
			location.CountryCode, location.StateCode, location.CityName).Error; err != nil {
			return err
		}
	}

	return nil
}

// SeedShippingOptionsForProduct crea opciones de envío para un producto específico
func SeedShippingOptionsForProduct(db *gorm.DB, productID string) error {
	shippingOptions := []models.ShippingOption{
		{
			ProductID:      productID,
			ShippingMethod: "standard",
			Cost:           decimal.NewFromFloat(0),
			Currency:       "ARS",
			EstimatedDays:  intPtr(3),
			IsFree:         true,
			Description:    stringPtr("Envío gratis a todo el país"),
			IsActive:       true,
		},
		{
			ProductID:      productID,
			ShippingMethod: "express",
			Cost:           decimal.NewFromFloat(1500),
			Currency:       "ARS",
			EstimatedDays:  intPtr(1),
			IsFree:         false,
			Description:    stringPtr("Envío express - Recibilo mañana"),
			IsActive:       true,
		},
		{
			ProductID:      productID,
			ShippingMethod: "same_day",
			Cost:           decimal.NewFromFloat(3000),
			Currency:       "ARS",
			EstimatedDays:  intPtr(0),
			IsFree:         false,
			Description:    stringPtr("Envío el mismo día - Solo CABA"),
			IsActive:       true,
		},
	}

	for _, option := range shippingOptions {
		if err := db.FirstOrCreate(&option, "product_id = ? AND shipping_method = ?", 
			option.ProductID, option.ShippingMethod).Error; err != nil {
			return err
		}
	}

	return nil
}