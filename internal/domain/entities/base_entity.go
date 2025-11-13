package entities

import (
	"time"
)

// BaseEntity representa la entidad base equivalente a la de .NET
// Todas las entidades del dominio heredan de esta base
// @Description Base entity with common fields for all domain entities
type BaseEntity struct {
	// Unique identifier
	ID        uint      `json:"id" gorm:"primaryKey" example:"1"`
	// Creation timestamp
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime" example:"2023-11-11T10:00:00Z"`
	// Last update timestamp
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime" example:"2023-11-11T10:30:00Z"`
}