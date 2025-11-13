package models

import (
	"time"
	"gorm.io/gorm"
)

// Category representa las categorías jerárquicas de productos (estilo MercadoLibre)
type Category struct {
	ID        int64           `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string          `gorm:"size:100;not null" json:"name"`
	Slug      string          `gorm:"size:100;uniqueIndex;not null" json:"slug"`
	ParentID  *int64          `gorm:"index" json:"parent_id,omitempty"`
	Level     int             `gorm:"default:0" json:"level"`
	Path      string          `gorm:"size:500;index" json:"path"` // /electronics/phones/smartphones
	IsActive  bool            `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time       `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time       `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt  `gorm:"index" json:"deleted_at,omitempty"`

	// Relaciones
	Parent   *Category  `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Children []Category `gorm:"foreignKey:ParentID" json:"children,omitempty"`
	Products []Product  `gorm:"foreignKey:CategoryID" json:"products,omitempty"`
}

func (Category) TableName() string {
	return "categories"
}

// BeforeCreate hook para generar el path automáticamente
func (c *Category) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ParentID != nil {
		var parent Category
		if err := tx.First(&parent, *c.ParentID).Error; err != nil {
			return err
		}
		c.Path = parent.Path + "/" + c.Slug
		c.Level = parent.Level + 1
	} else {
		c.Path = "/" + c.Slug
		c.Level = 0
	}
	return nil
}