package handlers

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"project/internal/application/contracts"
	contracts_persistence "project/internal/application/contracts/persistence"
	"project/internal/application/features/products/commands"
	"project/internal/infrastructure/persistence/models"
)

// CreateProductCommandHandler implementa contracts.CommandHandler
// Maneja la creación de productos siguiendo CQRS Command Side
type CreateProductCommandHandler struct {
	unitOfWork contracts_persistence.IUnitOfWork
	logger     contracts.Logger
}

// NewCreateProductCommandHandler crea una nueva instancia
func NewCreateProductCommandHandler(
	unitOfWork contracts_persistence.IUnitOfWork,
	logger contracts.Logger,
) *CreateProductCommandHandler {
	return &CreateProductCommandHandler{
		unitOfWork: unitOfWork,
		logger:     logger,
	}
}

// Handle ejecuta el comando de creación (CQRS Command Side)
func (h *CreateProductCommandHandler) Handle(ctx context.Context, command *commands.CreateProductCommand) (commands.CreateProductResponse, error) {
	h.logger.Info("Processing CreateProductCommand", "title", command.Title, "category_id", command.CategoryID)

	// PASO 1: Iniciar transacción (Unit of Work pattern)
	h.unitOfWork.BeginTransaction(ctx)
	defer func() {
		if r := recover(); r != nil {
			h.unitOfWork.RollbackTransaction(ctx)
			h.logger.Error("Panic in CreateProductCommandHandler", "error", r)
		}
	}()

	// PASO 2: Validaciones de integridad referencial (Business Rules)
	if err := h.validateReferentialIntegrity(ctx, command); err != nil {
		h.unitOfWork.RollbackTransaction(ctx)
		h.logger.Error("Referential integrity validation failed", "error", err)
		return commands.CreateProductResponse{}, err
	}

	// PASO 3: Generar ID único y crear entidad de dominio
	productID := h.generateProductID()
	product := h.mapCommandToEntity(command, productID)

	// PASO 4: Persistir en base de datos
	if err := h.unitOfWork.GetDatabase().Create(product).Error; err != nil {
		h.unitOfWork.RollbackTransaction(ctx)
		h.logger.Error("Failed to create product", "error", err, "product_id", productID)
		return commands.CreateProductResponse{}, fmt.Errorf("failed to create product: %w", err)
	}

	// PASO 5: Commit transacción
	h.unitOfWork.CommitTransaction(ctx)

	h.logger.Info("Product created successfully", "product_id", productID, "title", command.Title)

	return commands.CreateProductResponse{
		ProductID: productID,
		Message:   "Product created successfully",
		Status:    "active",
	}, nil
}

// validateReferentialIntegrity implementa validaciones de negocio CQRS
func (h *CreateProductCommandHandler) validateReferentialIntegrity(ctx context.Context, command *commands.CreateProductCommand) error {
	db := h.unitOfWork.GetDatabase()

	// Validar categoría existe y está activa
	h.logger.Debug("Validating category", "category_id", command.CategoryID)
	var categoryCount int64
	if err := db.Model(&models.Category{}).
		Where("id = ? AND deleted_at IS NULL AND is_active = ?", int64(command.CategoryID), true).
		Count(&categoryCount).Error; err != nil {
		return fmt.Errorf("error validating category: %w", err)
	}
	if categoryCount == 0 {
		return fmt.Errorf("category with ID %d not found or inactive", command.CategoryID)
	}

	// Validar marca existe y está activa (si se proporciona)
	if command.BrandID != nil {
		h.logger.Debug("Validating brand", "brand_id", *command.BrandID)
		var brandCount int64
		if err := db.Model(&models.Brand{}).
			Where("id = ? AND deleted_at IS NULL AND is_active = ?", *command.BrandID, true).
			Count(&brandCount).Error; err != nil {
			return fmt.Errorf("error validating brand: %w", err)
		}
		if brandCount == 0 {
			return fmt.Errorf("brand with ID %d not found or inactive", *command.BrandID)
		}
	}

	// Validar seller existe y está activo
	h.logger.Debug("Validating seller", "seller_id", command.SellerID)
	var sellerCount int64
	if err := db.Model(&models.Seller{}).
		Where("id = ? AND deleted_at IS NULL AND is_active = ?", int64(command.SellerID), true).
		Count(&sellerCount).Error; err != nil {
		return fmt.Errorf("error validating seller: %w", err)
	}
	if sellerCount == 0 {
		return fmt.Errorf("seller with ID %d not found or inactive", command.SellerID)
	}

	h.logger.Debug("Referential integrity validation passed")
	return nil
}

// generateProductID genera ID único estilo MercadoLibre
func (h *CreateProductCommandHandler) generateProductID() string {
	timestamp := time.Now().UnixNano() / 1e6
	random := rand.Intn(999)
	return fmt.Sprintf("MLU%d%03d", timestamp, random)
}

// mapCommandToEntity convierte Command a entidad de dominio
func (h *CreateProductCommandHandler) mapCommandToEntity(command *commands.CreateProductCommand, productID string) *models.Product {
	now := time.Now()

	// Generar permalink a partir del título
	permalink := fmt.Sprintf("/MLU-%s-%s", productID[3:], h.slugify(command.Title))

	return &models.Product{
		ID:                productID,
		Title:             command.Title,
		Subtitle:          command.Subtitle,
		Description:       command.Description,
		CategoryID:        int64(command.CategoryID),
		BrandID:           command.BrandID,
		SellerID:          int64(command.SellerID),
		Price:             command.Price,
		OriginalPrice:     command.OriginalPrice,
		Currency:          command.Currency,
		AvailableQuantity: int32(command.AvailableQuantity),
		SoldQuantity:      0,
		Condition:         command.Condition,
		ListingType:       command.ListingType,
		Status:            "active",
		Permalink:         permalink,
		ViewCount:         0,
		FavoriteCount:     0,
		StartTime:         now,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
}

// slugify convierte texto a formato URL-friendly
func (h *CreateProductCommandHandler) slugify(text string) string {
	// Implementación simple para generar slug
	// En producción se podría usar una librería más robusta
	slug := ""
	for _, r := range text {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			slug += string(r)
		} else if r == ' ' && len(slug) > 0 && slug[len(slug)-1] != '-' {
			slug += "-"
		}
	}
	if len(slug) > 50 {
		slug = slug[:50]
	}
	return slug
}