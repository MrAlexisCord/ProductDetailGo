package seeds

import (
	"gorm.io/gorm"
	"project/internal/infrastructure/persistence/models"
)

// SeedCategories inserta las categorías principales con jerarquía
func SeedCategories(db *gorm.DB) error {
	categories := []models.Category{
		// Nivel 1: Categorías principales
		{Name: "Electrónicos", Slug: "electronicos", Level: 1, IsActive: true, Path: "electronicos"},
		{Name: "Hogar", Slug: "hogar", Level: 1, IsActive: true, Path: "hogar"},
		{Name: "Moda", Slug: "moda", Level: 1, IsActive: true, Path: "moda"},
		{Name: "Deportes", Slug: "deportes", Level: 1, IsActive: true, Path: "deportes"},
		{Name: "Libros", Slug: "libros", Level: 1, IsActive: true, Path: "libros"},
		{Name: "Automóviles", Slug: "automoviles", Level: 1, IsActive: true, Path: "automoviles"},
	}

	// Crear categorías principales
	for i := range categories {
		if err := db.Create(&categories[i]).Error; err != nil {
			return err
		}
	}

	// Nivel 2: Subcategorías de Electrónicos
	electronicosID := categories[0].ID
	electronicsSubcategories := []models.Category{
		{Name: "Smartphones", Slug: "smartphones", ParentID: &electronicosID, Level: 2, IsActive: true, Path: "electronicos/smartphones"},
		{Name: "Laptops", Slug: "laptops", ParentID: &electronicosID, Level: 2, IsActive: true, Path: "electronicos/laptops"},
		{Name: "Televisores", Slug: "televisores", ParentID: &electronicosID, Level: 2, IsActive: true, Path: "electronicos/televisores"},
		{Name: "Auriculares", Slug: "auriculares", ParentID: &electronicosID, Level: 2, IsActive: true, Path: "electronicos/auriculares"},
		{Name: "Tablets", Slug: "tablets", ParentID: &electronicosID, Level: 2, IsActive: true, Path: "electronicos/tablets"},
	}

	for i := range electronicsSubcategories {
		if err := db.Create(&electronicsSubcategories[i]).Error; err != nil {
			return err
		}
	}

	// Nivel 2: Subcategorías de Hogar
	hogarID := categories[1].ID
	homeSubcategories := []models.Category{
		{Name: "Electrodomésticos", Slug: "electrodomesticos", ParentID: &hogarID, Level: 2, IsActive: true, Path: "hogar/electrodomesticos"},
		{Name: "Muebles", Slug: "muebles", ParentID: &hogarID, Level: 2, IsActive: true, Path: "hogar/muebles"},
		{Name: "Decoración", Slug: "decoracion", ParentID: &hogarID, Level: 2, IsActive: true, Path: "hogar/decoracion"},
		{Name: "Cocina", Slug: "cocina", ParentID: &hogarID, Level: 2, IsActive: true, Path: "hogar/cocina"},
	}

	for i := range homeSubcategories {
		if err := db.Create(&homeSubcategories[i]).Error; err != nil {
			return err
		}
	}

	// Nivel 2: Subcategorías de Moda
	modaID := categories[2].ID
	fashionSubcategories := []models.Category{
		{Name: "Ropa Hombre", Slug: "ropa-hombre", ParentID: &modaID, Level: 2, IsActive: true, Path: "moda/ropa-hombre"},
		{Name: "Ropa Mujer", Slug: "ropa-mujer", ParentID: &modaID, Level: 2, IsActive: true, Path: "moda/ropa-mujer"},
		{Name: "Zapatos", Slug: "zapatos", ParentID: &modaID, Level: 2, IsActive: true, Path: "moda/zapatos"},
		{Name: "Accesorios", Slug: "accesorios", ParentID: &modaID, Level: 2, IsActive: true, Path: "moda/accesorios"},
	}

	for i := range fashionSubcategories {
		if err := db.Create(&fashionSubcategories[i]).Error; err != nil {
			return err
		}
	}

	return nil
}