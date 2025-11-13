package migrations

import (
	"fmt"
	"project/internal/infrastructure/persistence/models"
	"gorm.io/gorm"
)

// AutoMigrate ejecuta migraciones automáticas basadas en modelos GORM
// Equivalente a Add-Migration y Update-Database en .NET Entity Framework
func AutoMigrate(db *gorm.DB) error {
	// Migrar todas las entidades en orden de dependencias
	entities := []interface{}{
		// Tablas principales sin dependencias
		&models.Category{},
		&models.Brand{},
		&models.Seller{},
		&models.Location{},
		
		// Tabla principal de productos (depende de category, brand, seller)
		&models.Product{},
		
		// Tablas relacionadas con productos (dependen de product)
		&models.ProductImage{},
		&models.ProductAttribute{},
		&models.ProductVariation{},
		&models.ProductReview{},
		&models.ProductQuestion{},
		&models.ShippingOption{},
	}
	
	for _, entity := range entities {
		if err := db.AutoMigrate(entity); err != nil {
			return fmt.Errorf("failed to migrate %T: %w", entity, err)
		}
	}
	
	return nil
}

// CreateIndexes crea índices personalizados que no se pueden definir en tags GORM
func CreateIndexes(db *gorm.DB) error {
	indexes := []string{
		// Índices de búsqueda optimizados
		"CREATE INDEX IF NOT EXISTS idx_products_search ON products(title, status) WHERE status = 'active'",
		"CREATE INDEX IF NOT EXISTS idx_categories_hierarchy ON categories(path, level)",
		"CREATE INDEX IF NOT EXISTS idx_reviews_rating ON product_reviews(product_id, rating, created_at DESC)",
		"CREATE INDEX IF NOT EXISTS idx_products_price_range ON products(price, currency) WHERE status = 'active'",
		
		// Índices compuestos para consultas frecuentes
		"CREATE INDEX IF NOT EXISTS idx_products_category_brand ON products(category_id, brand_id, status)",
		"CREATE INDEX IF NOT EXISTS idx_products_seller_status ON products(seller_id, status, created_at DESC)",
		
		// Índices para paginación eficiente
		"CREATE INDEX IF NOT EXISTS idx_products_listing_order ON products(listing_type, created_at DESC) WHERE status = 'active'",
		"CREATE INDEX IF NOT EXISTS idx_reviews_helpful ON product_reviews(product_id, helpful_votes DESC, created_at DESC)",
		
		// Índices para métricas y analytics
		"CREATE INDEX IF NOT EXISTS idx_products_metrics ON products(view_count, favorite_count, sold_quantity)",
		"CREATE INDEX IF NOT EXISTS idx_seller_reputation ON sellers(reputation_level, reputation_score DESC, total_sales DESC)",
	}
	
	for _, indexSQL := range indexes {
		if err := db.Exec(indexSQL).Error; err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
	}
	
	return nil
}

// CreateTriggers crea triggers para mantener consistencia de datos
func CreateTriggers(db *gorm.DB) error {
	triggers := []string{
		// Trigger para actualizar la reputación del vendedor automáticamente
		`CREATE TRIGGER IF NOT EXISTS update_seller_reputation 
		 AFTER INSERT ON product_reviews 
		 BEGIN 
		   UPDATE sellers 
		   SET reputation_score = (
		     SELECT AVG(CAST(rating AS REAL)) 
		     FROM product_reviews pr 
		     JOIN products p ON pr.product_id = p.id 
		     WHERE p.seller_id = NEW.seller_id
		   )
		   WHERE id = (
		     SELECT seller_id FROM products WHERE id = NEW.product_id
		   );
		 END`,
		
		// Trigger para actualizar contadores de venta
		`CREATE TRIGGER IF NOT EXISTS update_sold_quantity
		 AFTER UPDATE OF available_quantity ON products
		 WHEN OLD.available_quantity > NEW.available_quantity
		 BEGIN
		   UPDATE products 
		   SET sold_quantity = sold_quantity + (OLD.available_quantity - NEW.available_quantity)
		   WHERE id = NEW.id;
		 END`,
	}
	
	for _, triggerSQL := range triggers {
		if err := db.Exec(triggerSQL).Error; err != nil {
			return fmt.Errorf("failed to create trigger: %w", err)
		}
	}
	
	return nil
}