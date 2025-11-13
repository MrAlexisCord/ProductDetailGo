package queries

import "errors"

// GetCategoryListQuery query para obtener lista de categorías
type GetCategoryListQuery struct {
	ParentID *int `form:"parent_id" json:"parent_id" binding:"omitempty"`
	Level    *int `form:"level" json:"level" binding:"omitempty"`
}

// GetCategoryListResponse respuesta de la consulta de categorías
type GetCategoryListResponse struct {
	Categories []CategoryDTO `json:"categories"`
}

// GetCategoryDetailQuery query para obtener detalle de una categoría
type GetCategoryDetailQuery struct {
	CategoryID int `json:"category_id" binding:"required"`
}

// GetCategoryDetailResponse respuesta del detalle de categoría
type GetCategoryDetailResponse struct {
	Category CategoryDetailDTO `json:"category"`
}

// CategoryDTO DTO básico de categoría para listados
type CategoryDTO struct {
	ID          int           `json:"id"`
	Name        string        `json:"name"`
	Path        string        `json:"path"`
	Level       int           `json:"level"`
	ParentID    *int          `json:"parent_id,omitempty"`
	ProductCount int          `json:"product_count"`
	HasChildren bool          `json:"has_children"`
	Children    []CategoryDTO `json:"children,omitempty"`
}

// CategoryDetailDTO DTO detallado de categoría
type CategoryDetailDTO struct {
	ID           int                      `json:"id"`
	Name         string                   `json:"name"`
	Path         string                   `json:"path"`
	Description  string                   `json:"description"`
	Level        int                      `json:"level"`
	ParentID     *int                     `json:"parent_id,omitempty"`
	ProductCount int                      `json:"product_count"`
	IsActive     bool                     `json:"is_active"`
	Children     []CategoryDTO            `json:"children,omitempty"`
	Parent       *CategoryParentDTO       `json:"parent,omitempty"`
	Breadcrumbs  []CategoryBreadcrumbDTO  `json:"breadcrumbs"`
	TopBrands    []CategoryBrandDTO       `json:"top_brands"`
}

// CategoryParentDTO información de categoría padre
type CategoryParentDTO struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

// CategoryBreadcrumbDTO para navegación de breadcrumbs
type CategoryBreadcrumbDTO struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

// CategoryBrandDTO marcas más populares en la categoría
type CategoryBrandDTO struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	ProductCount int    `json:"product_count"`
}

// GetRequestName returns the name of this request
func (q GetCategoryListQuery) GetRequestName() string {
	return "GetCategoryListQuery"
}

// Validate validates the query
func (q GetCategoryListQuery) Validate() error {
	return nil
}

// GetRequestName returns the name of this request
func (q GetCategoryDetailQuery) GetRequestName() string {
	return "GetCategoryDetailQuery"
}

// Validate validates the query
func (q GetCategoryDetailQuery) Validate() error {
	if q.CategoryID <= 0 {
		return errors.New("category_id must be greater than 0")
	}
	return nil
}