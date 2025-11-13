package handlers

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"
	"project/internal/application/contracts"
	contracts_persistence "project/internal/application/contracts/persistence"
	"project/internal/application/features/products/queries"
	"project/internal/application/models/paging"
)

// GetProductListQueryHandler maneja la consulta de lista de productos
type GetProductListQueryHandler struct {
	unitOfWork contracts_persistence.IUnitOfWork
	logger     contracts.Logger
}

// NewGetProductListQueryHandler crea una nueva instancia del handler
func NewGetProductListQueryHandler(unitOfWork contracts_persistence.IUnitOfWork, logger contracts.Logger) *GetProductListQueryHandler {
	return &GetProductListQueryHandler{
		unitOfWork: unitOfWork,
		logger:     logger,
	}
}

// Handle ejecuta la consulta de lista de productos
func (h *GetProductListQueryHandler) Handle(ctx context.Context, query *queries.GetProductListQuery) (queries.GetProductListResponse, error) {
	h.logger.Info("Getting product list", "query", query)

	// Valores por defecto para paginación
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.Limit <= 0 || query.Limit > 100 {
		query.Limit = 20
	}

	// Iniciar transacción para consistencia
	h.unitOfWork.BeginTransaction(ctx)
	defer func() {
		if r := recover(); r != nil {
			h.unitOfWork.RollbackTransaction(ctx)
			h.logger.Error("Panic in GetProductListQueryHandler", "error", r)
		}
	}()

	// Construir query base con joins necesarios
	db := h.unitOfWork.GetDatabase().
		Select(`
			products.id, products.title, products.price, products.original_price,
			products.currency, products.condition, products.sold_quantity,
			products.status, products.available_quantity,
			categories.id as category_id, categories.name as category_name, categories.path as category_path,
			brands.id as brand_id, brands.name as brand_name,
			sellers.id as seller_id, sellers.display_name as seller_name
		`).
		Table("products").
		Joins("LEFT JOIN categories ON products.category_id = categories.id").
		Joins("LEFT JOIN brands ON products.brand_id = brands.id").
		Joins("LEFT JOIN sellers ON products.seller_id = sellers.id").
		Where("products.deleted_at IS NULL")

	// Aplicar filtros
	db = h.applyFilters(db, query)

	// Aplicar ordenamiento
	db = h.applySorting(db, query.SortBy)

	// Contar total para paginación
	var total int64
	countQuery := db
	if err := countQuery.Count(&total).Error; err != nil {
		h.unitOfWork.RollbackTransaction(ctx)
		h.logger.Error("Failed to count products", "error", err)
		return queries.GetProductListResponse{}, fmt.Errorf("failed to count products: %w", err)
	}

	// Aplicar paginación
	offset := (query.Page - 1) * query.Limit
	db = db.Offset(offset).Limit(query.Limit)

	// Ejecutar consulta
	var productRows []struct {
		ID              string   `gorm:"column:id"`
		Title           string   `gorm:"column:title"`
		Price           float64  `gorm:"column:price"`
		OriginalPrice   *float64 `gorm:"column:original_price"`
		Currency        string   `gorm:"column:currency"`
		Condition       string   `gorm:"column:condition"`
		SoldQuantity    int      `gorm:"column:sold_quantity"`
		Status          string   `gorm:"column:status"`
		AvailableQuantity int32  `gorm:"column:available_quantity"`
		CategoryID      int      `gorm:"column:category_id"`
		CategoryName    string   `gorm:"column:category_name"`
		CategoryPath    string   `gorm:"column:category_path"`
		BrandID           *int     `gorm:"column:brand_id"`
		BrandName         *string  `gorm:"column:brand_name"`
		SellerID          int      `gorm:"column:seller_id"`
		SellerName        string   `gorm:"column:seller_name"`
	}

	if err := db.Find(&productRows).Error; err != nil {
		h.unitOfWork.RollbackTransaction(ctx)
		h.logger.Error("Failed to fetch products", "error", err)
		return queries.GetProductListResponse{}, fmt.Errorf("failed to fetch products: %w", err)
	}

	// Obtener facetas para filtros
	facets, err := h.getFacets(h.unitOfWork, query)
	if err != nil {
		h.logger.Warn("Failed to get facets", "error", err)
		// Continuar sin facetas
	}

	h.unitOfWork.CommitTransaction(ctx)

	// Mapear resultados
	products := make([]queries.ProductSummaryDTO, len(productRows))
	for i, row := range productRows {
		products[i] = queries.ProductSummaryDTO{
			ID:            row.ID,
			Title:         row.Title,
			Price:         row.Price,
			OriginalPrice: row.OriginalPrice,
			Currency:      row.Currency,
			Condition:     row.Condition,
			ThumbnailURL:  "", // Campo no disponible en el modelo actual
			Rating:        nil, // Campo no disponible en el modelo actual
			ReviewCount:   0,  // Campo no disponible en el modelo actual
			SoldQuantity:  row.SoldQuantity,
			FreeShipping:  false, // Campo no disponible en el modelo actual
			IsPromoted:    false, // Campo no disponible en el modelo actual
			Category: queries.ProductCategorySummary{
				ID:   row.CategoryID,
				Name: row.CategoryName,
				Path: row.CategoryPath,
			},
			Seller: queries.ProductSellerSummary{
				ID:         row.SellerID,
				Name:       row.SellerName,
				Reputation: "",     // Campo no disponible en el modelo actual
				Rating:     0.0,    // Campo no disponible en el modelo actual
				IsOfficial: false,  // Campo no disponible en el modelo actual
			},
		}

		// Agregar información de marca si existe
		if row.BrandID != nil && row.BrandName != nil {
			products[i].Brand = &queries.ProductBrandSummary{
				ID:   *row.BrandID,
				Name: *row.BrandName,
			}
		}
	}

	// Crear información de paginación
	pagination := paging.PaginationInfo{
		Page:       query.Page,
		PageSize:   query.Limit,
		Total:      total,
		TotalPages: int((total + int64(query.Limit) - 1) / int64(query.Limit)),
	}
	pagination.HasNext = query.Page < pagination.TotalPages
	pagination.HasPrevious = query.Page > 1

	response := queries.GetProductListResponse{
		Products:   products,
		Pagination: pagination,
		Facets:     facets,
	}

	h.logger.Info("Product list retrieved successfully", 
		"count", len(products), 
		"total", total, 
		"page", query.Page)

	return response, nil
}

// applyFilters aplica los filtros a la consulta
func (h *GetProductListQueryHandler) applyFilters(db *gorm.DB, query *queries.GetProductListQuery) *gorm.DB {
	// Búsqueda por texto
	if query.Search != "" {
		searchTerm := "%" + strings.ToLower(query.Search) + "%"
		db = db.Where(
			"LOWER(products.title) LIKE ? OR LOWER(products.description) LIKE ?", 
			searchTerm, searchTerm)
	}

	// Filtro por categoría
	if query.CategoryID != nil {
		db = db.Where("products.category_id = ?", *query.CategoryID)
	}

	// Filtro por marca
	if query.BrandID != nil {
		db = db.Where("products.brand_id = ?", *query.BrandID)
	}

	// Filtro por vendedor
	if query.SellerID != nil {
		db = db.Where("products.seller_id = ?", *query.SellerID)
	}

	// Filtros de precio
	if query.MinPrice != nil {
		db = db.Where("products.price >= ?", *query.MinPrice)
	}
	if query.MaxPrice != nil {
		db = db.Where("products.price <= ?", *query.MaxPrice)
	}

	return db
}

// applySorting aplica el ordenamiento a la consulta
func (h *GetProductListQueryHandler) applySorting(db *gorm.DB, sortBy string) *gorm.DB {
	switch sortBy {
	case "price_asc":
		return db.Order("products.price ASC")
	case "price_desc":
		return db.Order("products.price DESC")
	case "name_asc":
		return db.Order("products.title ASC")
	case "name_desc":
		return db.Order("products.title DESC")
	case "newest":
		return db.Order("products.created_at DESC")
	case "rating":
		// Campo no disponible, usar sold_quantity como alternativa
		return db.Order("products.sold_quantity DESC")
	case "sold":
		return db.Order("products.sold_quantity DESC")
	default:
		// Orden por defecto: más vendidos primero (campos disponibles)
		return db.Order("products.sold_quantity DESC, products.created_at DESC")
	}
}

// getFacets obtiene las facetas para filtros
func (h *GetProductListQueryHandler) getFacets(unitOfWork contracts_persistence.IUnitOfWork, query *queries.GetProductListQuery) (queries.ProductSearchFacetsDTO, error) {
	var facets queries.ProductSearchFacetsDTO

	// Obtener facetas de categorías
	var categoryFacets []queries.FacetItemDTO
	err := unitOfWork.GetDatabase().
		Select("categories.id, categories.name, COUNT(products.id) as count").
		Table("categories").
		Joins("LEFT JOIN products ON categories.id = products.category_id").
		Where("products.deleted_at IS NULL").
		Group("categories.id, categories.name").
		Having("COUNT(products.id) > 0").
		Order("count DESC").
		Limit(10).
		Find(&categoryFacets).Error
	if err != nil {
		return facets, fmt.Errorf("failed to get category facets: %w", err)
	}
	facets.Categories = categoryFacets

	// Obtener facetas de marcas
	var brandFacets []queries.FacetItemDTO
	err = unitOfWork.GetDatabase().
		Select("brands.id, brands.name, COUNT(products.id) as count").
		Table("brands").
		Joins("LEFT JOIN products ON brands.id = products.brand_id").
		Where("products.deleted_at IS NULL").
		Group("brands.id, brands.name").
		Having("COUNT(products.id) > 0").
		Order("count DESC").
		Limit(10).
		Find(&brandFacets).Error
	if err != nil {
		return facets, fmt.Errorf("failed to get brand facets: %w", err)
	}
	facets.Brands = brandFacets

	return facets, nil
}