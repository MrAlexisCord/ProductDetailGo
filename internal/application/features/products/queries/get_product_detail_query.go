package queries

import "errors"

// GetProductDetailQuery representa la query para obtener detalles de un producto
type GetProductDetailQuery struct {
	ProductID string `json:"product_id" validate:"required"`
}

// GetRequestName returns the name of this request
func (q GetProductDetailQuery) GetRequestName() string {
	return "GetProductDetailQuery"
}

// Validate validates the query
func (q GetProductDetailQuery) Validate() error {
	if q.ProductID == "" {
		return errors.New("product_id is required")
	}
	return nil
}

// GetProductDetailResponse representa la respuesta con detalles completos del producto
type GetProductDetailResponse struct {
	ID                string                          `json:"id"`
	Title             string                          `json:"title"`
	Subtitle          *string                         `json:"subtitle,omitempty"`
	Description       *string                         `json:"description,omitempty"`
	Price             float64                         `json:"price"`
	OriginalPrice     *float64                        `json:"original_price,omitempty"`
	Currency          string                          `json:"currency"`
	AvailableQuantity int32                           `json:"available_quantity"`
	SoldQuantity      int32                           `json:"sold_quantity"`
	Condition         string                          `json:"condition"`
	Status            string                          `json:"status"`
	Permalink         string                          `json:"permalink"`
	ViewCount         int64                           `json:"view_count"`
	FavoriteCount     int64                           `json:"favorite_count"`
	IsOnSale          bool                            `json:"is_on_sale"`
	DiscountPercentage float64                       `json:"discount_percentage"`
	StockStatus       string                          `json:"stock_status"`
	
	// Entidades relacionadas
	Category          CategorySummary                 `json:"category"`
	Brand             *BrandSummary                   `json:"brand,omitempty"`
	Seller            SellerSummary                   `json:"seller"`
	Images            []ProductImageSummary           `json:"images"`
	Attributes        []ProductAttributeSummary       `json:"attributes"`
	ShippingOptions   []ShippingOptionSummary         `json:"shipping_options"`
}

// DTOs para entidades relacionadas
type CategorySummary struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type BrandSummary struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type SellerSummary struct {
	ID              int64   `json:"id"`
	DisplayName     string  `json:"display_name"`
	ReputationLevel string  `json:"reputation_level"`
	ReputationScore float32 `json:"reputation_score"`
	IsVerified      bool    `json:"is_verified"`
}

type ProductImageSummary struct {
	ID        int64   `json:"id"`
	URL       string  `json:"url"`
	AltText   *string `json:"alt_text,omitempty"`
	IsPrimary bool    `json:"is_primary"`
}

type ProductAttributeSummary struct {
	ID             int64  `json:"id"`
	AttributeName  string `json:"attribute_name"`
	AttributeValue string `json:"attribute_value"`
}

type ShippingOptionSummary struct {
	ID             int64   `json:"id"`
	ShippingMethod string  `json:"shipping_method"`
	Cost           float64 `json:"cost"`
	Currency       string  `json:"currency"`
	EstimatedDays  *int    `json:"estimated_days,omitempty"`
	IsFree         bool    `json:"is_free"`
	Description    *string `json:"description,omitempty"`
}