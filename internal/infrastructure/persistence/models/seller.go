package models

import (
	"time"
	"gorm.io/gorm"
)

// Seller representa los vendedores con sistema de reputación (estilo MercadoLibre)
type Seller struct {
	ID            int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessName  string         `gorm:"size:150;not null" json:"business_name"`
	DisplayName   string         `gorm:"size:100;not null" json:"display_name"`
	Email         string         `gorm:"size:100;uniqueIndex;not null" json:"email"`
	Phone         *string        `gorm:"size:20" json:"phone,omitempty"`
	
	// Sistema de reputación
	ReputationLevel string        `gorm:"size:20;default:bronze" json:"reputation_level"` // bronze, silver, gold, platinum
	ReputationScore float32       `gorm:"type:decimal(3,2);default:0.00" json:"reputation_score"` // 0.00 to 5.00
	TotalSales      int64         `gorm:"default:0" json:"total_sales"`
	
	// Información adicional
	SellerSince   time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"seller_since"`
	Location      string         `gorm:"size:100" json:"location"`
	IsVerified    bool           `gorm:"default:false" json:"is_verified"`
	IsActive      bool           `gorm:"default:true" json:"is_active"`
	CreatedAt     time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relaciones
	Products []Product `gorm:"foreignKey:SellerID" json:"products,omitempty"`
}

func (Seller) TableName() string {
	return "sellers"
}

// GetReputationBadge devuelve el badge basado en el nivel de reputación
func (s *Seller) GetReputationBadge() string {
	switch s.ReputationLevel {
	case "platinum":
		return "🏆"
	case "gold":
		return "🥇"
	case "silver":
		return "🥈"
	case "bronze":
		return "🥉"
	default:
		return "⭐"
	}
}

// IsHighQuality determina si es un vendedor de alta calidad
func (s *Seller) IsHighQuality() bool {
	return s.ReputationScore >= 4.0 && s.TotalSales >= 100 && s.IsVerified
}