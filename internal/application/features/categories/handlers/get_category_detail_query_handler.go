package handlers

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"project/internal/application/contracts"
	contracts_persistence "project/internal/application/contracts/persistence"
	"project/internal/application/features/categories/queries"
)

// GetCategoryDetailQueryHandler maneja la consulta de detalle de categoría
type GetCategoryDetailQueryHandler struct {
	unitOfWork contracts_persistence.IUnitOfWork
	logger     contracts.Logger
}

// NewGetCategoryDetailQueryHandler crea una nueva instancia del handler
func NewGetCategoryDetailQueryHandler(unitOfWork contracts_persistence.IUnitOfWork, logger contracts.Logger) *GetCategoryDetailQueryHandler {
	return &GetCategoryDetailQueryHandler{
		unitOfWork: unitOfWork,
		logger:     logger,
	}
}

// Handle ejecuta la consulta de detalle de categoría
func (h *GetCategoryDetailQueryHandler) Handle(ctx context.Context, query *queries.GetCategoryDetailQuery) (queries.GetCategoryDetailResponse, error) {
	h.logger.Info("Getting category detail", "category_id", query.CategoryID)

	h.unitOfWork.BeginTransaction(ctx)
	defer func() {
		if r := recover(); r != nil {
			h.unitOfWork.RollbackTransaction(ctx)
			h.logger.Error("Panic in GetCategoryDetailQueryHandler", "error", r)
		}
	}()

	// Obtener información básica de la categoría
	var categoryRow struct {
		ID           int    `gorm:"column:id"`
		Name         string `gorm:"column:name"`
		Path         string `gorm:"column:path"`
		Level        int    `gorm:"column:level"`
		ParentID     *int   `gorm:"column:parent_id"`
		ProductCount int    `gorm:"column:product_count"`
		IsActive     bool   `gorm:"column:is_active"`
	}

	err := h.unitOfWork.GetDatabase().
		Select(`
			categories.id, categories.name, categories.path,
			categories.level, categories.parent_id, categories.is_active,
			COUNT(products.id) as product_count
		`).
		Table("categories").
		Joins("LEFT JOIN products ON categories.id = products.category_id AND products.deleted_at IS NULL").
		Where("categories.id = ? AND categories.deleted_at IS NULL", query.CategoryID).
		Group("categories.id, categories.name, categories.path, categories.level, categories.parent_id, categories.is_active").
		First(&categoryRow).Error

	if err != nil {
		h.unitOfWork.RollbackTransaction(ctx)
		if err == gorm.ErrRecordNotFound {
			h.logger.Warn("Category not found", "category_id", query.CategoryID)
			return queries.GetCategoryDetailResponse{}, fmt.Errorf("category not found")
		}
		h.logger.Error("Failed to fetch category", "error", err, "category_id", query.CategoryID)
		return queries.GetCategoryDetailResponse{}, fmt.Errorf("failed to fetch category: %w", err)
	}

	// Obtener subcategorías
	children, err := h.getChildCategories(query.CategoryID)
	if err != nil {
		h.logger.Warn("Failed to get child categories", "category_id", query.CategoryID, "error", err)
	}

	// Obtener categoría padre si existe
	var parent *queries.CategoryParentDTO
	if categoryRow.ParentID != nil {
		parent, err = h.getParentCategory(*categoryRow.ParentID)
		if err != nil {
			h.logger.Warn("Failed to get parent category", "parent_id", *categoryRow.ParentID, "error", err)
		}
	}

	// Obtener breadcrumbs
	breadcrumbs, err := h.getBreadcrumbs(query.CategoryID)
	if err != nil {
		h.logger.Warn("Failed to get breadcrumbs", "category_id", query.CategoryID, "error", err)
	}

	// Obtener marcas más populares en la categoría
	topBrands, err := h.getTopBrands(query.CategoryID)
	if err != nil {
		h.logger.Warn("Failed to get top brands", "category_id", query.CategoryID, "error", err)
	}

	h.unitOfWork.CommitTransaction(ctx)

	// Mapear respuesta
	categoryDetail := queries.CategoryDetailDTO{
		ID:           categoryRow.ID,
		Name:         categoryRow.Name,
		Path:         categoryRow.Path,
		Description:  "", // Campo no disponible en el modelo actual
		Level:        categoryRow.Level,
		ParentID:     categoryRow.ParentID,
		ProductCount: categoryRow.ProductCount,
		IsActive:     categoryRow.IsActive,
		Children:     children,
		Parent:       parent,
		Breadcrumbs:  breadcrumbs,
		TopBrands:    topBrands,
	}

	response := queries.GetCategoryDetailResponse{
		Category: categoryDetail,
	}

	h.logger.Info("Category detail retrieved successfully", "category_id", query.CategoryID)

	return response, nil
}

// getChildCategories obtiene las subcategorías
func (h *GetCategoryDetailQueryHandler) getChildCategories(parentID int) ([]queries.CategoryDTO, error) {
	var childRows []struct {
		ID           int    `gorm:"column:id"`
		Name         string `gorm:"column:name"`
		Path         string `gorm:"column:path"`
		Level        int    `gorm:"column:level"`
		ProductCount int    `gorm:"column:product_count"`
		HasChildren  bool   `gorm:"column:has_children"`
	}

	err := h.unitOfWork.GetDatabase().
		Select(`
			categories.id, categories.name, categories.path, categories.level,
			COUNT(products.id) as product_count,
			CASE WHEN children.parent_id IS NOT NULL THEN true ELSE false END as has_children
		`).
		Table("categories").
		Joins("LEFT JOIN products ON categories.id = products.category_id AND products.deleted_at IS NULL").
		Joins("LEFT JOIN categories children ON categories.id = children.parent_id").
		Where("categories.parent_id = ? AND categories.deleted_at IS NULL AND categories.is_active = ?", parentID, true).
		Group("categories.id, categories.name, categories.path, categories.level, children.parent_id").
		Order("categories.name ASC").
		Limit(20).
		Find(&childRows).Error

	if err != nil {
		return nil, fmt.Errorf("failed to fetch child categories: %w", err)
	}

	children := make([]queries.CategoryDTO, len(childRows))
	for i, row := range childRows {
		children[i] = queries.CategoryDTO{
			ID:           row.ID,
			Name:         row.Name,
			Path:         row.Path,
			Level:        row.Level,
			ParentID:     &parentID,
			ProductCount: row.ProductCount,
			HasChildren:  row.HasChildren,
		}
	}

	return children, nil
}

// getParentCategory obtiene información de la categoría padre
func (h *GetCategoryDetailQueryHandler) getParentCategory(parentID int) (*queries.CategoryParentDTO, error) {
	var parentRow struct {
		ID   int    `gorm:"column:id"`
		Name string `gorm:"column:name"`
		Path string `gorm:"column:path"`
	}

	err := h.unitOfWork.GetDatabase().
		Select("id, name, path").
		Table("categories").
		Where("id = ? AND deleted_at IS NULL", parentID).
		First(&parentRow).Error

	if err != nil {
		return nil, fmt.Errorf("failed to fetch parent category: %w", err)
	}

	return &queries.CategoryParentDTO{
		ID:   parentRow.ID,
		Name: parentRow.Name,
		Path: parentRow.Path,
	}, nil
}

// getBreadcrumbs obtiene la cadena de breadcrumbs
func (h *GetCategoryDetailQueryHandler) getBreadcrumbs(categoryID int) ([]queries.CategoryBreadcrumbDTO, error) {
	// Consulta recursiva para obtener la jerarquía completa
	query := `
		WITH RECURSIVE category_hierarchy AS (
			-- Caso base: categoría actual
			SELECT id, name, path, parent_id, 0 as depth
			FROM categories 
			WHERE id = ? AND deleted_at IS NULL
			
			UNION ALL
			
			-- Caso recursivo: padres
			SELECT c.id, c.name, c.path, c.parent_id, ch.depth + 1
			FROM categories c
			INNER JOIN category_hierarchy ch ON c.id = ch.parent_id
			WHERE c.deleted_at IS NULL
		)
		SELECT id, name, path FROM category_hierarchy 
		ORDER BY depth DESC
	`

	var breadcrumbRows []struct {
		ID   int    `gorm:"column:id"`
		Name string `gorm:"column:name"`
		Path string `gorm:"column:path"`
	}

	err := h.unitOfWork.GetDatabase().Raw(query, categoryID).Find(&breadcrumbRows).Error
	if err != nil {
		// Fallback: consulta simple sin recursión
		err = h.unitOfWork.GetDatabase().
			Select("id, name, path").
			Table("categories").
			Where("id = ? AND deleted_at IS NULL", categoryID).
			Find(&breadcrumbRows).Error
		if err != nil {
			return nil, fmt.Errorf("failed to fetch breadcrumbs: %w", err)
		}
	}

	breadcrumbs := make([]queries.CategoryBreadcrumbDTO, len(breadcrumbRows))
	for i, row := range breadcrumbRows {
		breadcrumbs[i] = queries.CategoryBreadcrumbDTO{
			ID:   row.ID,
			Name: row.Name,
			Path: row.Path,
		}
	}

	return breadcrumbs, nil
}

// getTopBrands obtiene las marcas más populares en la categoría
func (h *GetCategoryDetailQueryHandler) getTopBrands(categoryID int) ([]queries.CategoryBrandDTO, error) {
	var brandRows []struct {
		ID           int    `gorm:"column:id"`
		Name         string `gorm:"column:name"`
		ProductCount int    `gorm:"column:product_count"`
	}

	err := h.unitOfWork.GetDatabase().
		Select("brands.id, brands.name, COUNT(products.id) as product_count").
		Table("brands").
		Joins("INNER JOIN products ON brands.id = products.brand_id").
		Where("products.category_id = ? AND products.deleted_at IS NULL AND brands.deleted_at IS NULL", categoryID).
		Group("brands.id, brands.name").
		Having("COUNT(products.id) > 0").
		Order("product_count DESC").
		Limit(10).
		Find(&brandRows).Error

	if err != nil {
		return nil, fmt.Errorf("failed to fetch top brands: %w", err)
	}

	brands := make([]queries.CategoryBrandDTO, len(brandRows))
	for i, row := range brandRows {
		brands[i] = queries.CategoryBrandDTO{
			ID:           row.ID,
			Name:         row.Name,
			ProductCount: row.ProductCount,
		}
	}

	return brands, nil
}