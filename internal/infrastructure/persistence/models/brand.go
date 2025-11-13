package models

import (
	"time"
	"gorm.io/gorm"
)

// Brand representa las marcas de productos
type Brand struct {
	ID          int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string         `gorm:"size:100;uniqueIndex;not null" json:"name"`
	Slug        string         `gorm:"size:100;uniqueIndex;not null" json:"slug"`
	LogoURL     *string        `gorm:"size:255" json:"logo_url,omitempty"`
	Description *string        `gorm:"size:500" json:"description,omitempty"` // Campo agregado
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relaciones
	Products []Product `gorm:"foreignKey:BrandID" json:"products,omitempty"`
}

func (Brand) TableName() string {
	return "brands"
}