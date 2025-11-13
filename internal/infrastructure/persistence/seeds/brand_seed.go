package seeds

import (
	"gorm.io/gorm"
	"project/internal/infrastructure/persistence/models"
)

// SeedBrands inserta marcas conocidas que representan calidad y confianza
func SeedBrands(db *gorm.DB) error {
	// Helper function para crear string pointers
	stringPtr := func(s string) *string {
		return &s
	}

	brands := []models.Brand{
		// Electrónicos
		{Name: "Apple", Slug: "apple", LogoURL: stringPtr("https://logo.apple.com/apple-logo.png"), Description: stringPtr("Think Different"), IsActive: true},
		{Name: "Samsung", Slug: "samsung", LogoURL: stringPtr("https://logo.samsung.com/samsung-logo.png"), Description: stringPtr("Innovación tecnológica"), IsActive: true},
		{Name: "Sony", Slug: "sony", LogoURL: stringPtr("https://logo.sony.com/sony-logo.png"), Description: stringPtr("Entretenimiento y tecnología"), IsActive: true},
		{Name: "LG", Slug: "lg", LogoURL: stringPtr("https://logo.lg.com/lg-logo.png"), Description: stringPtr("Life's Good"), IsActive: true},
		{Name: "HP", Slug: "hp", LogoURL: stringPtr("https://logo.hp.com/hp-logo.png"), Description: stringPtr("Tecnología de confianza"), IsActive: true},
		{Name: "Lenovo", Slug: "lenovo", LogoURL: stringPtr("https://logo.lenovo.com/lenovo-logo.png"), Description: stringPtr("For those who do"), IsActive: true},
		{Name: "Xiaomi", Slug: "xiaomi", LogoURL: stringPtr("https://logo.xiaomi.com/xiaomi-logo.png"), Description: stringPtr("Innovation for everyone"), IsActive: true},
		{Name: "Huawei", Slug: "huawei", LogoURL: stringPtr("https://logo.huawei.com/huawei-logo.png"), Description: stringPtr("Make it possible"), IsActive: true},

		// Electrodomésticos y Hogar
		{Name: "Whirlpool", Slug: "whirlpool", LogoURL: stringPtr("https://logo.whirlpool.com/whirlpool-logo.png"), Description: stringPtr("Electrodomésticos confiables"), IsActive: true},
		{Name: "Electrolux", Slug: "electrolux", LogoURL: stringPtr("https://logo.electrolux.com/electrolux-logo.png"), Description: stringPtr("Shape living for the better"), IsActive: true},
		{Name: "IKEA", Slug: "ikea", LogoURL: stringPtr("https://logo.ikea.com/ikea-logo.png"), Description: stringPtr("Muebles para todos"), IsActive: true},
		{Name: "Black & Decker", Slug: "black-decker", LogoURL: stringPtr("https://logo.blackdecker.com/bd-logo.png"), Description: stringPtr("Herramientas de calidad"), IsActive: true},

		// Moda
		{Name: "Nike", Slug: "nike", LogoURL: stringPtr("https://logo.nike.com/nike-logo.png"), Description: stringPtr("Just Do It"), IsActive: true},
		{Name: "Adidas", Slug: "adidas", LogoURL: stringPtr("https://logo.adidas.com/adidas-logo.png"), Description: stringPtr("Impossible is Nothing"), IsActive: true},
		{Name: "Zara", Slug: "zara", LogoURL: stringPtr("https://logo.zara.com/zara-logo.png"), Description: stringPtr("Moda rápida"), IsActive: true},
		{Name: "H&M", Slug: "hm", LogoURL: stringPtr("https://logo.hm.com/hm-logo.png"), Description: stringPtr("Fashion and Quality"), IsActive: true},
		{Name: "Levi's", Slug: "levis", LogoURL: stringPtr("https://logo.levis.com/levis-logo.png"), Description: stringPtr("Quality never goes out of style"), IsActive: true},

		// Deportes
		{Name: "Puma", Slug: "puma", LogoURL: stringPtr("https://logo.puma.com/puma-logo.png"), Description: stringPtr("Forever Faster"), IsActive: true},
		{Name: "Under Armour", Slug: "under-armour", LogoURL: stringPtr("https://logo.underarmour.com/ua-logo.png"), Description: stringPtr("I WILL"), IsActive: true},
		{Name: "Wilson", Slug: "wilson", LogoURL: stringPtr("https://logo.wilson.com/wilson-logo.png"), Description: stringPtr("Equipo deportivo"), IsActive: true},

		// Automotriz
		{Name: "Toyota", Slug: "toyota", LogoURL: stringPtr("https://logo.toyota.com/toyota-logo.png"), Description: stringPtr("Let's Go Places"), IsActive: true},
		{Name: "Honda", Slug: "honda", LogoURL: stringPtr("https://logo.honda.com/honda-logo.png"), Description: stringPtr("The Power of Dreams"), IsActive: true},
		{Name: "Ford", Slug: "ford", LogoURL: stringPtr("https://logo.ford.com/ford-logo.png"), Description: stringPtr("Built Ford Tough"), IsActive: true},

		// Marcas genéricas para pruebas
		{Name: "GenericTech", Slug: "generictech", LogoURL: stringPtr("https://via.placeholder.com/150"), Description: stringPtr("Tecnología accesible"), IsActive: true},
		{Name: "HomeBasics", Slug: "homebasics", LogoURL: stringPtr("https://via.placeholder.com/150"), Description: stringPtr("Lo esencial para el hogar"), IsActive: true},
		{Name: "FashionPlus", Slug: "fashionplus", LogoURL: stringPtr("https://via.placeholder.com/150"), Description: stringPtr("Moda para todos"), IsActive: true},
	}

	for i := range brands {
		if err := db.Create(&brands[i]).Error; err != nil {
			return err
		}
	}

	return nil
}