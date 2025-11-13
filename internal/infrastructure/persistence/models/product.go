package models

import (
	"time"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// Product representa el modelo principal de productos (estilo MercadoLibre)
type Product struct {
	ID                string          `gorm:"primaryKey;size:36" json:"id"` // MLU123456789 format
	Title             string          `gorm:"size:200;not null;index" json:"title"`
	Subtitle          *string         `gorm:"size:300" json:"subtitle,omitempty"`
	Description       *string         `gorm:"type:text" json:"description,omitempty"`
	
	// Referencias a otras entidades
	CategoryID        int64           `gorm:"not null;index" json:"category_id"`
	BrandID           *int64          `gorm:"index" json:"brand_id,omitempty"`
	SellerID          int64           `gorm:"not null;index" json:"seller_id"`
	
	// Características del producto
	Condition         string          `gorm:"size:20;default:new" json:"condition"` // new, used, refurbished
	ListingType       string          `gorm:"size:20;default:gold_special" json:"listing_type"` // gold_special, gold, silver, free
	
	// Precios
	Price             decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"price"`
	OriginalPrice     *decimal.Decimal `gorm:"type:decimal(12,2)" json:"original_price,omitempty"`
	Currency          string          `gorm:"size:3;default:USD" json:"currency"`
	
	// Inventario
	AvailableQuantity int32           `gorm:"default:0" json:"available_quantity"`
	SoldQuantity      int32           `gorm:"default:0" json:"sold_quantity"`
	
	// SEO y URLs
	Permalink         string          `gorm:"size:255;uniqueIndex;not null" json:"permalink"` // /MLU-123456789-iphone-15-pro-max
	
	// Estado
	Status            string          `gorm:"size:20;default:active;index" json:"status"` // active, paused, closed
	
	// Métricas
	ViewCount         int64           `gorm:"default:0" json:"view_count"`
	FavoriteCount     int64           `gorm:"default:0" json:"favorite_count"`
	
	// Tiempo de vida del listing
	StartTime         time.Time       `gorm:"default:CURRENT_TIMESTAMP" json:"start_time"`
	EndTime           *time.Time      `json:"end_time,omitempty"`
	
	CreatedAt         time.Time       `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time       `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt         gorm.DeletedAt  `gorm:"index" json:"deleted_at,omitempty"`

	// Relaciones
	Category          Category            `gorm:"foreignKey:CategoryID" json:"category"`
	Brand             *Brand              `gorm:"foreignKey:BrandID" json:"brand,omitempty"`
	Seller            Seller              `gorm:"foreignKey:SellerID" json:"seller"`
	Images            []ProductImage      `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"images,omitempty"`
	Attributes        []ProductAttribute  `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"attributes,omitempty"`
	Variations        []ProductVariation  `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"variations,omitempty"`
	Reviews           []ProductReview     `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"reviews,omitempty"`
	Questions         []ProductQuestion   `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"questions,omitempty"`
	ShippingOptions   []ShippingOption    `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"shipping_options,omitempty"`
}

func (Product) TableName() string {
	return "products"
}

// IsOnSale determina si el producto tiene descuento
func (p *Product) IsOnSale() bool {
	return p.OriginalPrice != nil && p.OriginalPrice.GreaterThan(p.Price)
}

// GetDiscountPercentage calcula el porcentaje de descuento
func (p *Product) GetDiscountPercentage() float64 {
	if !p.IsOnSale() {
		return 0
	}
	
	discount := p.OriginalPrice.Sub(p.Price)
	percentage := discount.Div(*p.OriginalPrice).Mul(decimal.NewFromInt(100))
	result, _ := percentage.Float64()
	return result
}

// IsInStock verifica si hay stock disponible
func (p *Product) IsInStock() bool {
	return p.AvailableQuantity > 0 && p.Status == "active"
}

// GetStockStatus devuelve el estado del stock
func (p *Product) GetStockStatus() string {
	if p.AvailableQuantity == 0 {
		return "out_of_stock"
	} else if p.AvailableQuantity <= 5 {
		return "low_stock"
	} else {
		return "in_stock"
	}
}