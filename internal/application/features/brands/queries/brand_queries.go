package queries

import "project/internal/application/models/paging"

// GetBrandListQuery query para obtener lista de marcas
type GetBrandListQuery struct {
	Search   string `form:"search" json:"search" binding:"omitempty"`
	Popular  *bool  `form:"popular" json:"popular" binding:"omitempty"`
	Page     int    `form:"page" json:"page" binding:"omitempty,min=1"`
	Limit    int    `form:"limit" json:"limit" binding:"omitempty,min=1,max=100"`
}

// GetBrandListResponse respuesta de la consulta de marcas
type GetBrandListResponse struct {
	Brands     []BrandDTO                `json:"brands"`
	Pagination paging.PaginationInfo     `json:"pagination"`
}

// GetBrandDetailQuery query para obtener detalle de una marca
type GetBrandDetailQuery struct {
	BrandID int `json:"brand_id" binding:"required"`
}

// GetBrandDetailResponse respuesta del detalle de marca
type GetBrandDetailResponse struct {
	Brand BrandDetailDTO `json:"brand"`
}

// BrandDTO DTO básico de marca para listados
type BrandDTO struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	LogoURL      string `json:"logo_url,omitempty"`
	Description  string `json:"description"`
	ProductCount int    `json:"product_count"`
	IsPopular    bool   `json:"is_popular"`
}

// BrandDetailDTO DTO detallado de marca
type BrandDetailDTO struct {
	ID           int                    `json:"id"`
	Name         string                 `json:"name"`
	LogoURL      string                 `json:"logo_url,omitempty"`
	Description  string                 `json:"description"`
	Website      string                 `json:"website,omitempty"`
	ProductCount int                    `json:"product_count"`
	IsPopular    bool                   `json:"is_popular"`
	IsActive     bool                   `json:"is_active"`
	Categories   []BrandCategoryDTO     `json:"categories"`
	PriceRanges  []BrandPriceRangeDTO   `json:"price_ranges"`
}

// BrandCategoryDTO categorías donde la marca tiene productos
type BrandCategoryDTO struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Path         string `json:"path"`
	ProductCount int    `json:"product_count"`
}

// BrandPriceRangeDTO rangos de precios de productos de la marca
type BrandPriceRangeDTO struct {
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Count int     `json:"count"`
}