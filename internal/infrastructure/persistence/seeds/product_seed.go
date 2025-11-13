package seeds

import (
	"fmt"
	"time"
	"gorm.io/gorm"
	"github.com/shopspring/decimal"
	"project/internal/infrastructure/persistence/models"
)

// SeedProducts crea productos de ejemplo en múltiples categorías
func SeedProducts(db *gorm.DB) error {
	// Primero crear productos básicos
	if err := seedBasicProducts(db); err != nil {
		return err
	}

	// Luego agregar imágenes, atributos y otros datos relacionados
	if err := seedProductRelations(db); err != nil {
		return err
	}

	return nil
}

// seedBasicProducts crea la información básica de productos
func seedBasicProducts(db *gorm.DB) error {
	products := []models.Product{
		// SMARTPHONES (CategoryID: 4 - basado en category_seed.go)
		{
			ID:                "MLU123456789",
			Title:             "iPhone 15 Pro Max 256GB Titanio Natural",
			Subtitle:          stringPtr("El iPhone más avanzado hasta ahora. Con chip A17 Pro y cámara de 48MP"),
			Description:       stringPtr("Sumérgete en la innovación con el iPhone 15 Pro Max. Diseñado con titanio de grado aeroespacial, el chip A17 Pro revolucionario y un sistema de cámaras profesional que te permite capturar cada momento con una calidad excepcional."),
			CategoryID:        4,
			BrandID:           int64Ptr(1), // Apple
			SellerID:          1,          // TecnoStore
			Condition:         "new",
			ListingType:       "gold_special",
			Price:             decimal.NewFromFloat(1599999),
			OriginalPrice:     decimalPtr("1799999"),
			Currency:          "ARS",
			AvailableQuantity: 15,
			SoldQuantity:      87,
			Permalink:         "/MLU-123456789-iphone-15-pro-max-256gb-titanio-natural",
			Status:            "active",
			ViewCount:         15420,
			FavoriteCount:     342,
			StartTime:         time.Now().AddDate(0, -2, 0),
		},
		{
			ID:                "MLU234567890",
			Title:             "Samsung Galaxy S24 Ultra 512GB Titanium Black",
			Subtitle:          stringPtr("Potencia extrema con S Pen integrado y zoom 100x"),
			Description:       stringPtr("Experimenta la máxima productividad y creatividad con el Galaxy S24 Ultra. Con su S Pen integrado, pantalla Dynamic AMOLED 2X de 6.8'' y sistema de cámaras con zoom de hasta 100x."),
			CategoryID:        4,
			BrandID:           int64Ptr(2), // Samsung
			SellerID:          2,          // ElectroMax
			Condition:         "new",
			ListingType:       "gold_special",
			Price:             decimal.NewFromFloat(1299999),
			Currency:          "ARS",
			AvailableQuantity: 8,
			SoldQuantity:      45,
			Permalink:         "/MLU-234567890-samsung-galaxy-s24-ultra-512gb-titanium-black",
			Status:            "active",
			ViewCount:         8943,
			FavoriteCount:     198,
			StartTime:         time.Now().AddDate(0, -1, -15),
		},

		// LAPTOPS (CategoryID: 3)
		{
			ID:                "MLU345678901",
			Title:             "MacBook Air M2 13\" 256GB Midnight",
			Subtitle:          stringPtr("El chip M2 lleva la laptop Air a nuevas alturas"),
			Description:       stringPtr("Increíblemente delgada y liviana, la MacBook Air M2 ofrece un rendimiento excepcional con hasta 18 horas de autonomía. Perfecta para trabajo, creatividad y entretenimiento."),
			CategoryID:        3,
			BrandID:           int64Ptr(1), // Apple
			SellerID:          1,          // TecnoStore
			Condition:         "new",
			ListingType:       "gold_special",
			Price:             decimal.NewFromFloat(1199999),
			Currency:          "ARS",
			AvailableQuantity: 12,
			SoldQuantity:      28,
			Permalink:         "/MLU-345678901-macbook-air-m2-13-256gb-midnight",
			Status:            "active",
			ViewCount:         6754,
			FavoriteCount:     156,
			StartTime:         time.Now().AddDate(0, -1, -10),
		},

		// MUEBLES (CategoryID: 8 - Muebles de Sala)
		{
			ID:                "MLU456789012",
			Title:             "Sofá Esquinero 5 Cuerpos Chenille Gris Oslo",
			Subtitle:          stringPtr("Moderno sofá esquinero con chaise longue y cojines incluidos"),
			Description:       stringPtr("Sofá esquinero de diseño moderno, tapizado en chenille de alta calidad. Incluye cojines decorativos y estructura reforzada para mayor durabilidad."),
			CategoryID:        8,
			BrandID:           nil, // Sin marca específica
			SellerID:          4,   // HogarDesign
			Condition:         "new",
			ListingType:       "gold",
			Price:             decimal.NewFromFloat(189999),
			OriginalPrice:     decimalPtr("229999"),
			Currency:          "ARS",
			AvailableQuantity: 3,
			SoldQuantity:      12,
			Permalink:         "/MLU-456789012-sofa-esquinero-5-cuerpos-chenille-gris-oslo",
			Status:            "active",
			ViewCount:         2847,
			FavoriteCount:     89,
			StartTime:         time.Now().AddDate(0, 0, -20),
		},

		// DEPORTES (CategoryID: 10)
		{
			ID:                "MLU567890123",
			Title:             "Zapatillas Nike Air Max 270 Hombre Negro/Blanco",
			Subtitle:          stringPtr("Máxima comodidad con la unidad Air más grande de Nike"),
			Description:       stringPtr("Las Nike Air Max 270 combinan el heritage de Air Max con elementos modernos para crear un look único. La unidad Air Max de 270 grados ofrece comodidad durante todo el día."),
			CategoryID:        10,
			BrandID:           int64Ptr(3), // Nike
			SellerID:          6,          // DeportesXtrm
			Condition:         "new",
			ListingType:       "silver",
			Price:             decimal.NewFromFloat(89999),
			Currency:          "ARS",
			AvailableQuantity: 25,
			SoldQuantity:      67,
			Permalink:         "/MLU-567890123-zapatillas-nike-air-max-270-hombre-negro-blanco",
			Status:            "active",
			ViewCount:         4521,
			FavoriteCount:     124,
			StartTime:         time.Now().AddDate(0, 0, -5),
		},

		// LIBRO (CategoryID: 11)
		{
			ID:                "MLU678901234",
			Title:             "Cien Años de Soledad - Gabriel García Márquez",
			Subtitle:          stringPtr("Edición especial del clásico de la literatura latinoamericana"),
			Description:       stringPtr("La obra maestra de Gabriel García Márquez en una edición especial conmemorativa. Un viaje mágico por la historia de la familia Buendía en el pueblo ficticio de Macondo."),
			CategoryID:        11,
			BrandID:           nil, // Sin marca
			SellerID:          7,   // LibrosCultura
			Condition:         "new",
			ListingType:       "free",
			Price:             decimal.NewFromFloat(12999),
			Currency:          "ARS",
			AvailableQuantity: 50,
			SoldQuantity:      156,
			Permalink:         "/MLU-678901234-cien-anos-de-soledad-gabriel-garcia-marquez",
			Status:            "active",
			ViewCount:         1943,
			FavoriteCount:     78,
			StartTime:         time.Now().AddDate(0, 0, -30),
		},
	}

	for _, product := range products {
		if err := db.FirstOrCreate(&product, "id = ?", product.ID).Error; err != nil {
			return err
		}
	}

	return nil
}

// seedProductRelations crea las relaciones (imágenes, atributos, etc.) para los productos
func seedProductRelations(db *gorm.DB) error {
	// Crear imágenes para iPhone 15 Pro Max
	if err := seedProductImages(db, "MLU123456789", []string{
		"https://http2.mlstatic.com/D_NQ_NP_2X_847234-MLA71783088423_092023-F.webp",
		"https://http2.mlstatic.com/D_NQ_NP_2X_921318-MLA71783088426_092023-F.webp",
		"https://http2.mlstatic.com/D_NQ_NP_2X_654789-MLA71783088429_092023-F.webp",
	}); err != nil {
		return err
	}

	// Crear atributos para iPhone 15 Pro Max
	if err := seedProductAttributes(db, "MLU123456789", map[string]string{
		"Memoria interna": "256 GB",
		"Color":          "Titanio Natural",
		"Sistema operativo": "iOS 17",
		"Pantalla":       "6.7\"",
		"Cámara principal": "48 MP",
		"Resistencia al agua": "IP68",
	}); err != nil {
		return err
	}

	// Crear shipping options para todos los productos
	productIDs := []string{"MLU123456789", "MLU234567890", "MLU345678901", "MLU456789012", "MLU567890123", "MLU678901234"}
	for _, productID := range productIDs {
		if err := SeedShippingOptionsForProduct(db, productID); err != nil {
			return err
		}
	}

	return nil
}

// seedProductImages crea imágenes para un producto
func seedProductImages(db *gorm.DB, productID string, imageURLs []string) error {
	for i, url := range imageURLs {
		image := models.ProductImage{
			ProductID: productID,
			URL:       url,
			AltText:   stringPtr(fmt.Sprintf("Imagen %d del producto", i+1)),
			IsPrimary: i == 0,
			SortOrder: i,
		}

		if err := db.FirstOrCreate(&image, "product_id = ? AND url = ?", 
			image.ProductID, image.URL).Error; err != nil {
			return err
		}
	}
	return nil
}

// seedProductAttributes crea atributos para un producto
func seedProductAttributes(db *gorm.DB, productID string, attributes map[string]string) error {
	for name, value := range attributes {
		attr := models.ProductAttribute{
			ProductID:     productID,
			AttributeName: name,
			AttributeValue: value,
		}

		if err := db.FirstOrCreate(&attr, "product_id = ? AND attribute_name = ?", 
			attr.ProductID, attr.AttributeName).Error; err != nil {
			return err
		}
	}
	return nil
}