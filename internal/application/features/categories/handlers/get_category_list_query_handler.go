package handlers

import (
	"context"
	"fmt"

	"project/internal/application/contracts"
	contracts_persistence "project/internal/application/contracts/persistence"
	"project/internal/application/features/categories/queries"
)

// GetCategoryListQueryHandler maneja la consulta de lista de categorías
type GetCategoryListQueryHandler struct {
	unitOfWork contracts_persistence.IUnitOfWork
	logger     contracts.Logger
}

// NewGetCategoryListQueryHandler crea una nueva instancia del handler
func NewGetCategoryListQueryHandler(unitOfWork contracts_persistence.IUnitOfWork, logger contracts.Logger) *GetCategoryListQueryHandler {
	return &GetCategoryListQueryHandler{
		unitOfWork: unitOfWork,
		logger:     logger,
	}
}

// Handle ejecuta la consulta de lista de categorías
func (h *GetCategoryListQueryHandler) Handle(ctx context.Context, query *queries.GetCategoryListQuery) (queries.GetCategoryListResponse, error) {
	h.logger.Info("Getting category list", "parent_id", query.ParentID, "level", query.Level)

	h.unitOfWork.BeginTransaction(ctx)
	defer func() {
		if r := recover(); r != nil {
			h.unitOfWork.RollbackTransaction(ctx)
			h.logger.Error("Panic in GetCategoryListQueryHandler", "error", r)
		}
	}()

	// Query base
	db := h.unitOfWork.GetDatabase().
		Select(`
			categories.id, categories.name, categories.path, categories.level, categories.parent_id,
			COUNT(products.id) as product_count,
			CASE WHEN children.parent_id IS NOT NULL THEN true ELSE false END as has_children
		`).
		Table("categories").
		Joins("LEFT JOIN products ON categories.id = products.category_id AND products.deleted_at IS NULL").
		Joins("LEFT JOIN categories children ON categories.id = children.parent_id").
		Where("categories.deleted_at IS NULL AND categories.is_active = ?", true).
		Group("categories.id, categories.name, categories.path, categories.level, categories.parent_id, children.parent_id")

	// Aplicar filtros
	if query.ParentID != nil {
		db = db.Where("categories.parent_id = ?", *query.ParentID)
	} else if query.Level != nil {
		db = db.Where("categories.level = ?", *query.Level)
	} else {
		// Por defecto, obtener categorías de nivel superior
		db = db.Where("categories.parent_id IS NULL")
	}

	// Orden por nombre
	db = db.Order("categories.name ASC")

	// Ejecutar consulta principal
	var categoryRows []struct {
		ID           int    `gorm:"column:id"`
		Name         string `gorm:"column:name"`
		Path         string `gorm:"column:path"`
		Level        int    `gorm:"column:level"`
		ParentID     *int   `gorm:"column:parent_id"`
		ProductCount int    `gorm:"column:product_count"`
		HasChildren  bool   `gorm:"column:has_children"`
	}

	if err := db.Find(&categoryRows).Error; err != nil {
		h.unitOfWork.RollbackTransaction(ctx)
		h.logger.Error("Failed to fetch categories", "error", err)
		return queries.GetCategoryListResponse{}, fmt.Errorf("failed to fetch categories: %w", err)
	}

	h.unitOfWork.CommitTransaction(ctx)

	// Mapear resultados
	categories := make([]queries.CategoryDTO, len(categoryRows))
	for i, row := range categoryRows {
		categories[i] = queries.CategoryDTO{
			ID:           row.ID,
			Name:         row.Name,
			Path:         row.Path,
			Level:        row.Level,
			ParentID:     row.ParentID,
			ProductCount: row.ProductCount,
			HasChildren:  row.HasChildren,
		}
	}

	response := queries.GetCategoryListResponse{
		Categories: categories,
	}

	h.logger.Info("Category list retrieved successfully", "count", len(categories))

	return response, nil
}

// getChildCategories obtiene las subcategorías de una categoría
func (h *GetCategoryListQueryHandler) getChildCategories(parentID int) ([]queries.CategoryDTO, error) {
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