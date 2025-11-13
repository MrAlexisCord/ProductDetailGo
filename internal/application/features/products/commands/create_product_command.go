package commands

import (
	"errors"
	"github.com/shopspring/decimal"
)

// CreateProductCommand implementa contracts.Command[CreateProductResponse]
// Representa la intención de crear un nuevo producto en el sistema
type CreateProductCommand struct {
	// Datos básicos del producto
	Title       string  `json:"title" validate:"required,min=3,max=200"`
	Subtitle    *string `json:"subtitle,omitempty" validate:"omitempty,max=500"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=5000"`

	// Referencias obligatorias (validación de integridad referencial)
	CategoryID int    `json:"category_id" validate:"required,gt=0"`
	BrandID    *int64 `json:"brand_id,omitempty" validate:"omitempty,gt=0"`
	SellerID   int    `json:"seller_id" validate:"required,gt=0"`

	// Información comercial
	Price             decimal.Decimal  `json:"price" validate:"required,gt=0"`
	OriginalPrice     *decimal.Decimal `json:"original_price,omitempty" validate:"omitempty,gt=0"`
	Currency          string           `json:"currency" validate:"required,oneof=ARS USD EUR"`
	AvailableQuantity int              `json:"available_quantity" validate:"required,gte=0"`

	// Metadatos del producto
	Condition   string `json:"condition" validate:"required,oneof=new used refurbished"`
	ListingType string `json:"listing_type" validate:"required,oneof=free classic gold gold_special"`
}

// GetRequestName implementa contracts.Command
func (c *CreateProductCommand) GetRequestName() string {
	return "CreateProductCommand"
}

// Validate implementa contracts.Command - validaciones de negocio básicas
func (c *CreateProductCommand) Validate() error {
	// Validaciones adicionales de negocio
	if c.OriginalPrice != nil && c.OriginalPrice.LessThanOrEqual(c.Price) {
		return errors.New("original_price must be greater than price")
	}
	return nil
}

// CreateProductResponse representa el resultado exitoso de la creación
type CreateProductResponse struct {
	ProductID string `json:"product_id"`
	Message   string `json:"message"`
	Status    string `json:"status"`
}