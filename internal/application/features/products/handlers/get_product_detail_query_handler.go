package handlers

import (
	"context"
	"fmt"
	
	"project/internal/application/contracts"
	contracts_persistence "project/internal/application/contracts/persistence"
	"project/internal/application/features/products/queries"
	"project/internal/infrastructure/persistence/models"
)

// GetProductDetailQueryHandler maneja la obtención de detalles de productos
type GetProductDetailQueryHandler struct {
	logger  contracts.Logger
	unitOfWork contracts_persistence.IUnitOfWork
}

// NewGetProductDetailQueryHandler crea una nueva instancia del handler
func NewGetProductDetailQueryHandler(
	logger contracts.Logger,
	unitOfWork contracts_persistence.IUnitOfWork,
) *GetProductDetailQueryHandler {
	return &GetProductDetailQueryHandler{
		logger:  logger,
		unitOfWork: unitOfWork,
	}
}

// Handle ejecuta la query para obtener detalles del producto
func (h *GetProductDetailQueryHandler) Handle(ctx context.Context, request *queries.GetProductDetailQuery) (queries.GetProductDetailResponse, error) {
	h.logger.Info("Getting product details", "product_id", request.ProductID)

	// Buscar el producto con todas sus relaciones
	var product models.Product
	db := h.unitOfWork.GetDatabase().
		Preload("Category").
		Preload("Brand").
		Preload("Seller").
		Preload("Images").
		Preload("Attributes").
		Preload("ShippingOptions")

	if err := db.Where("id = ? AND status = ?", request.ProductID, "active").First(&product).Error; err != nil {
		h.logger.Error("Product not found", "product_id", request.ProductID, "error", err)
		return queries.GetProductDetailResponse{}, fmt.Errorf("product with ID %s not found", request.ProductID)
	}

	// Incrementar view count (opcional - podría ser async)
	go func() {
		h.unitOfWork.GetDatabase().Model(&product).UpdateColumn("view_count", product.ViewCount+1)
	}()

	// Mapear a DTO de respuesta
	response := h.mapProductToResponse(product)

	h.logger.Info("Product details retrieved successfully", "product_id", request.ProductID)
	
	return response, nil
}

// mapProductToResponse convierte el modelo Product a GetProductDetailResponse
func (h *GetProductDetailQueryHandler) mapProductToResponse(product models.Product) queries.GetProductDetailResponse {
	response := queries.GetProductDetailResponse{
		ID:                product.ID,
		Title:             product.Title,
		Subtitle:          product.Subtitle,
		Description:       product.Description,
		Price:             h.decimalToFloat(product.Price),
		Currency:          product.Currency,
		AvailableQuantity: product.AvailableQuantity,
		SoldQuantity:      product.SoldQuantity,
		Condition:         product.Condition,
		Status:            product.Status,
		Permalink:         product.Permalink,
		ViewCount:         product.ViewCount,
		FavoriteCount:     product.FavoriteCount,
		IsOnSale:          product.IsOnSale(),
		DiscountPercentage: product.GetDiscountPercentage(),
		StockStatus:       product.GetStockStatus(),
	}

	// Mapear precio original si existe
	if product.OriginalPrice != nil {
		originalPrice := h.decimalToFloat(*product.OriginalPrice)
		response.OriginalPrice = &originalPrice
	}

	// Mapear categoría
	response.Category = queries.CategorySummary{
		ID:   product.Category.ID,
		Name: product.Category.Name,
	}

	// Mapear marca si existe
	if product.Brand != nil {
		response.Brand = &queries.BrandSummary{
			ID:   product.Brand.ID,
			Name: product.Brand.Name,
		}
	}

	// Mapear vendedor
	response.Seller = queries.SellerSummary{
		ID:              product.Seller.ID,
		DisplayName:     product.Seller.DisplayName,
		ReputationLevel: product.Seller.ReputationLevel,
		ReputationScore: product.Seller.ReputationScore,
		IsVerified:      product.Seller.IsVerified,
	}

	// Mapear imágenes
	response.Images = make([]queries.ProductImageSummary, len(product.Images))
	for i, img := range product.Images {
		response.Images[i] = queries.ProductImageSummary{
			ID:        img.ID,
			URL:       img.URL,
			AltText:   img.AltText,
			IsPrimary: img.IsPrimary,
		}
	}

	// Mapear atributos
	response.Attributes = make([]queries.ProductAttributeSummary, len(product.Attributes))
	for i, attr := range product.Attributes {
		response.Attributes[i] = queries.ProductAttributeSummary{
			ID:             attr.ID,
			AttributeName:  attr.AttributeName,
			AttributeValue: attr.AttributeValue,
		}
	}

	// Mapear opciones de envío
	response.ShippingOptions = make([]queries.ShippingOptionSummary, len(product.ShippingOptions))
	for i, shipping := range product.ShippingOptions {
		response.ShippingOptions[i] = queries.ShippingOptionSummary{
			ID:             shipping.ID,
			ShippingMethod: shipping.ShippingMethod,
			Cost:           h.decimalToFloat(shipping.Cost),
			Currency:       shipping.Currency,
			EstimatedDays:  shipping.EstimatedDays,
			IsFree:         shipping.IsFree,
			Description:    shipping.Description,
		}
	}

	return response
}

// Helper para convertir decimal a float64
func (h *GetProductDetailQueryHandler) decimalToFloat(d interface{}) float64 {
	if d == nil {
		return 0
	}
	
	switch v := d.(type) {
	case float64:
		return v
	default:
		// Para shopspring/decimal, convertir a float64
		if dec, ok := d.(interface{ InexactFloat64() float64 }); ok {
			return dec.InexactFloat64()
		}
		return 0
	}
}