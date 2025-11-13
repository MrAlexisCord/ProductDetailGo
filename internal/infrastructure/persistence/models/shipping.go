package models

import (
	"time"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// ShippingOption representa las opciones de envío para productos
type ShippingOption struct {
	ID            int64           `gorm:"primaryKey;autoIncrement" json:"id"`
	ProductID     string          `gorm:"size:36;not null;index" json:"product_id"`
	ShippingMethod string         `gorm:"size:50;not null" json:"shipping_method"` // standard, express, same_day
	Cost          decimal.Decimal `gorm:"type:decimal(8,2);default:0.00" json:"cost"`
	Currency      string          `gorm:"size:3;default:USD" json:"currency"`
	EstimatedDays *int            `json:"estimated_days,omitempty"`
	IsFree        bool            `gorm:"default:false" json:"is_free"`
	Description   *string         `gorm:"size:200" json:"description,omitempty"`
	IsActive      bool            `gorm:"default:true" json:"is_active"`
	CreatedAt     time.Time       `gorm:"autoCreateTime" json:"created_at"`
	DeletedAt     gorm.DeletedAt  `gorm:"index" json:"deleted_at,omitempty"`

	// Relaciones
	Product Product `gorm:"foreignKey:ProductID" json:"product"`
}

func (ShippingOption) TableName() string {
	return "shipping_options"
}

// Location representa ubicaciones para cálculo de envío
type Location struct {
	ID           int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	CountryCode  string         `gorm:"size:2;not null" json:"country_code"`
	CountryName  string         `gorm:"size:100;not null" json:"country_name"`
	StateCode    *string        `gorm:"size:10" json:"state_code,omitempty"`
	StateName    *string        `gorm:"size:100" json:"state_name,omitempty"`
	CityName     *string        `gorm:"size:100" json:"city_name,omitempty"`
	PostalCode   *string        `gorm:"size:20" json:"postal_code,omitempty"`
	Latitude     *decimal.Decimal `gorm:"type:decimal(10,8)" json:"latitude,omitempty"`
	Longitude    *decimal.Decimal `gorm:"type:decimal(11,8)" json:"longitude,omitempty"`
	IsActive     bool           `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time      `gorm:"autoCreateTime" json:"created_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func (Location) TableName() string {
	return "locations"
}

// GetFullName devuelve el nombre completo de la ubicación
func (l *Location) GetFullName() string {
	name := l.CountryName
	if l.StateName != nil {
		name = *l.StateName + ", " + name
	}
	if l.CityName != nil {
		name = *l.CityName + ", " + name
	}
	return name
}