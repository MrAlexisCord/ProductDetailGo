package queries

import "project/internal/application/models/paging"

// GetProductListQuery query para obtener lista de productos con filtros
type GetProductListQuery struct {
	// Filtros de búsqueda
	Search     string `form:"search" json:"search" binding:"omitempty"`
	CategoryID *int   `form:"category_id" json:"category_id" binding:"omitempty"`
	BrandID    *int   `form:"brand_id" json:"brand_id" binding:"omitempty"`
	SellerID   *int   `form:"seller_id" json:"seller_id" binding:"omitempty"`
	
	// Filtros de precio
	MinPrice *float64 `form:"min_price" json:"min_price" binding:"omitempty"`
	MaxPrice *float64 `form:"max_price" json:"max_price" binding:"omitempty"`
	
	// Ordenamiento
	SortBy string `form:"sort_by" json:"sort_by" binding:"omitempty"` // price_asc, price_desc, name_asc, name_desc, newest, rating
	
	// Paginación
	Page  int `form:"page" json:"page" binding:"omitempty,min=1"`
	Limit int `form:"limit" json:"limit" binding:"omitempty,min=1,max=100"`
}

// GetProductListResponse respuesta de la consulta de productos
type GetProductListResponse struct {
	Products   []ProductSummaryDTO        `json:"products"`
	Pagination paging.PaginationInfo      `json:"pagination"`
	Facets     ProductSearchFacetsDTO     `json:"facets"`
}

// ProductSummaryDTO DTO resumido de producto para listados
type ProductSummaryDTO struct {
	ID           string                  `json:"id"`
	Title        string                  `json:"title"`
	Price        float64                 `json:"price"`
	OriginalPrice *float64               `json:"original_price,omitempty"`
	Currency     string                  `json:"currency"`
	Condition    string                  `json:"condition"`
	ThumbnailURL string                  `json:"thumbnail_url"`
	Rating       *float64               `json:"rating,omitempty"`
	ReviewCount  int                     `json:"review_count"`
	SoldQuantity int                     `json:"sold_quantity"`
	FreeShipping bool                   `json:"free_shipping"`
	Category     ProductCategorySummary `json:"category"`
	Brand        *ProductBrandSummary   `json:"brand,omitempty"`
	Seller       ProductSellerSummary   `json:"seller"`
	IsPromoted   bool                   `json:"is_promoted"`
}

// ProductCategorySummary información resumida de categoría
type ProductCategorySummary struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

// ProductBrandSummary información resumida de marca
type ProductBrandSummary struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Logo string `json:"logo,omitempty"`
}

// ProductSellerSummary información resumida de vendedor
type ProductSellerSummary struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	Reputation string  `json:"reputation"`
	Rating     float64 `json:"rating"`
	IsOfficial bool    `json:"is_official"`
}

// ProductSearchFacetsDTO facetas para filtros de búsqueda
type ProductSearchFacetsDTO struct {
	Categories []FacetItemDTO `json:"categories"`
	Brands     []FacetItemDTO `json:"brands"`
	PriceRanges []PriceRangeDTO `json:"price_ranges"`
}

// FacetItemDTO item de faceta con conteo
type FacetItemDTO struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// PriceRangeDTO rango de precios con conteo
type PriceRangeDTO struct {
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Count int     `json:"count"`
}

// GetRequestName returns the name of this request
func (q GetProductListQuery) GetRequestName() string {
	return "GetProductListQuery"
}

// Validate validates the query
func (q GetProductListQuery) Validate() error {
	return nil
}