package models

import (
	"github.com/shopspring/decimal"
	"time"
	"gorm.io/gorm"
)

// ProductImage representa las imágenes de los productos
type ProductImage struct {
	ID        int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	ProductID string         `gorm:"size:36;not null;index" json:"product_id"`
	URL       string         `gorm:"size:500;not null" json:"url"`
	AltText   *string        `gorm:"size:200" json:"alt_text,omitempty"`
	IsPrimary bool           `gorm:"default:false" json:"is_primary"`
	SortOrder int            `gorm:"default:0" json:"sort_order"`
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relaciones
	Product Product `gorm:"foreignKey:ProductID" json:"product"`
}

func (ProductImage) TableName() string {
	return "product_images"
}

// ProductAttribute representa atributos dinámicos de productos (Color, Memoria, etc.)
type ProductAttribute struct {
	ID            int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	ProductID     string         `gorm:"size:36;not null;index" json:"product_id"`
	AttributeName string         `gorm:"size:100;not null" json:"attribute_name"`
	AttributeValue string        `gorm:"size:200;not null" json:"attribute_value"`
	AttributeType string         `gorm:"size:20;default:text" json:"attribute_type"` // text, number, boolean, list
	IsVariation   bool           `gorm:"default:false" json:"is_variation"` // Si afecta variaciones
	SortOrder     int            `gorm:"default:0" json:"sort_order"`
	CreatedAt     time.Time      `gorm:"autoCreateTime" json:"created_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relaciones
	Product Product `gorm:"foreignKey:ProductID" json:"product"`
}

func (ProductAttribute) TableName() string {
	return "product_attributes"
}

// ProductVariation representa variaciones de productos (SKUs diferentes)
type ProductVariation struct {
	ID                int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	ProductID         string         `gorm:"size:36;not null;index" json:"product_id"`
	SKU               string         `gorm:"size:100;uniqueIndex;not null" json:"sku"`
	VariationName     *string        `gorm:"size:100" json:"variation_name,omitempty"`
	Price             *decimal.Decimal `gorm:"type:decimal(12,2)" json:"price,omitempty"`
	AvailableQuantity int32          `gorm:"default:0" json:"available_quantity"`
	Attributes        string         `gorm:"type:json" json:"attributes"` // JSON: {"color": "blue", "storage": "256gb"}
	IsActive          bool           `gorm:"default:true" json:"is_active"`
	CreatedAt         time.Time      `gorm:"autoCreateTime" json:"created_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relaciones
	Product Product `gorm:"foreignKey:ProductID" json:"product"`
}

func (ProductVariation) TableName() string {
	return "product_variations"
}

// ProductReview representa las reseñas de productos
type ProductReview struct {
	ID               int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	ProductID        string         `gorm:"size:36;not null;index" json:"product_id"`
	CustomerName     string         `gorm:"size:100;not null" json:"customer_name"`
	CustomerAvatar   *string        `gorm:"size:255" json:"customer_avatar,omitempty"`
	Rating           int            `gorm:"not null;check:rating >= 1 AND rating <= 5" json:"rating"`
	Title            *string        `gorm:"size:150" json:"title,omitempty"`
	Comment          *string        `gorm:"type:text" json:"comment,omitempty"`
	VerifiedPurchase bool           `gorm:"default:false" json:"verified_purchase"`
	HelpfulVotes     int            `gorm:"default:0" json:"helpful_votes"`
	TotalVotes       int            `gorm:"default:0" json:"total_votes"`
	CreatedAt        time.Time      `gorm:"autoCreateTime" json:"created_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relaciones
	Product Product `gorm:"foreignKey:ProductID" json:"product"`
}

func (ProductReview) TableName() string {
	return "product_reviews"
}

// GetHelpfulnessRatio calcula el ratio de votos útiles
func (r *ProductReview) GetHelpfulnessRatio() float64 {
	if r.TotalVotes == 0 {
		return 0
	}
	return float64(r.HelpfulVotes) / float64(r.TotalVotes)
}

// ProductQuestion representa preguntas y respuestas sobre productos
type ProductQuestion struct {
	ID          int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	ProductID   string         `gorm:"size:36;not null;index" json:"product_id"`
	Question    string         `gorm:"type:text;not null" json:"question"`
	Answer      *string        `gorm:"type:text" json:"answer,omitempty"`
	AskedBy     string         `gorm:"size:100;not null" json:"asked_by"`
	AnsweredBy  *string        `gorm:"size:100" json:"answered_by,omitempty"`
	AnsweredAt  *time.Time     `json:"answered_at,omitempty"`
	IsAnswered  bool           `gorm:"default:false" json:"is_answered"`
	HelpfulVotes int           `gorm:"default:0" json:"helpful_votes"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relaciones
	Product Product `gorm:"foreignKey:ProductID" json:"product"`
}

func (ProductQuestion) TableName() string {
	return "product_questions"
}