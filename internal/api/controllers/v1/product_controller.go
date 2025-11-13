package v1

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"project/internal/application/contracts"
	"project/internal/application/features/products/commands"
	"project/internal/application/features/products/queries"
	"project/internal/application/wrappers"
)

// ProductController maneja los endpoints relacionados con productos
type ProductController struct {
	mediator contracts.Mediator
	logger   contracts.Logger
}

// NewProductController crea una nueva instancia del controlador de productos
func NewProductController(mediator contracts.Mediator, logger contracts.Logger) *ProductController {
	return &ProductController{
		mediator: mediator,
		logger:   logger,
	}
}

// GetProductDetail obtiene los detalles completos de un producto
// @Summary Obtener detalles de producto
// @Description Obtiene todos los detalles de un producto incluyendo imágenes, atributos, shipping, etc.
// @Tags Products
// @Accept json
// @Produce json
// @Param id path string true "ID del producto (ej: MLU123456789)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /products/{id} [get]
func (c *ProductController) GetProductDetail(ctx *gin.Context) {
	c.logger.Info("Product detail endpoint called", "product_id", ctx.Param("id"))

	// Validar parámetro de entrada
	productID := strings.TrimSpace(ctx.Param("id"))
	if productID == "" || productID == "-" {
		c.logger.Warn("Missing product ID parameter")
		ctx.JSON(http.StatusBadRequest, gin.H{
			"succeeded": false,
			"message":   "Product ID is required",
			"errors":    []string{"Missing product ID in URL path"},
		})
		return
	}

	// Crear query
	query := &queries.GetProductDetailQuery{
		ProductID: productID,
	}

	// Ejecutar a través del mediador
	response, err := contracts.Send[*queries.GetProductDetailQuery, queries.GetProductDetailResponse](c.mediator, ctx.Request.Context(), query)
	if err != nil {
		c.logger.Error("Failed to get product details", "product_id", productID, "error", err)
		
		// Determinar status code basado en el error
		statusCode := http.StatusInternalServerError
		if err.Error() == "product not found" {
			statusCode = http.StatusNotFound
		}
		
		ctx.JSON(statusCode, gin.H{
			"succeeded": false,
			"message":   "Failed to retrieve product details",
			"errors":    []string{err.Error()},
		})
		return
	}

	c.logger.Info("Product details retrieved successfully", "product_id", productID, "succeeded", true)
	
	// Aplicar wrapper de respuesta
	wrappedResponse := wrappers.NewSuccessResponse(response, "Product details retrieved successfully")
	ctx.JSON(http.StatusOK, wrappedResponse)
}

// GetProductList obtiene una lista de productos con filtros y paginación
// @Summary Listar productos
// @Description Obtiene una lista de productos con soporte para filtros y paginación
// @Tags Products
// @Accept json
// @Produce json
// @Param search query string false "Texto de búsqueda en título y descripción"
// @Param category_id query int false "Filtrar por categoría"
// @Param brand_id query int false "Filtrar por marca"
// @Param seller_id query int false "Filtrar por vendedor"
// @Param min_price query number false "Precio mínimo"
// @Param max_price query number false "Precio máximo"
// @Param sort_by query string false "Ordenamiento" Enums(price_asc, price_desc, name_asc, name_desc, newest, rating, sold)
// @Param page query int false "Número de página" default(1)
// @Param limit query int false "Elementos por página (máx 100)" default(20)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /products [get]
func (c *ProductController) GetProductList(ctx *gin.Context) {
	c.logger.Info("Product list endpoint called")

	// Crear query y hacer binding de parámetros
	var query queries.GetProductListQuery
	if err := ctx.ShouldBindQuery(&query); err != nil {
		c.logger.Warn("Invalid query parameters", "error", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"succeeded": false,
			"message":   "Invalid query parameters",
			"errors":    []string{err.Error()},
		})
		return
	}

	// Validar parámetros
	if query.Limit > 100 {
		query.Limit = 100
	}
	if query.Page <= 0 {
		query.Page = 1
	}

	c.logger.Info("Product list query", 
		"search", query.Search,
		"category_id", query.CategoryID,
		"brand_id", query.BrandID,
		"page", query.Page,
		"limit", query.Limit)

	// Ejecutar a través del mediador
	response, err := contracts.Send[*queries.GetProductListQuery, queries.GetProductListResponse](c.mediator, ctx.Request.Context(), &query)
	if err != nil {
		c.logger.Error("Failed to get product list", "error", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"succeeded": false,
			"message":   "Failed to retrieve product list",
			"errors":    []string{err.Error()},
		})
		return
	}

	c.logger.Info("Product list retrieved successfully", 
		"count", len(response.Products), 
		"total", response.Pagination.Total,
		"page", response.Pagination.Page)

	// Aplicar wrapper de respuesta
	wrappedResponse := wrappers.NewSuccessResponse(response, "Products retrieved successfully")
	ctx.JSON(http.StatusOK, wrappedResponse)
}

// CreateProduct crea un nuevo producto
// @Summary Crear producto
// @Description Crea un nuevo producto con validaciones de integridad referencial usando CQRS Command Side
// @Tags Products
// @Accept json
// @Produce json
// @Param product body commands.CreateProductCommand true "Datos del producto a crear"
// @Success 201 {object} wrappers.WrapperResponse[commands.CreateProductResponse] "Producto creado exitosamente"
// @Failure 400 {object} wrappers.WrapperResponse[any] "Errores de validación de entrada"
// @Failure 422 {object} wrappers.WrapperResponse[any] "Errores de validación de negocio (categoría/marca no existe)"
// @Failure 500 {object} wrappers.WrapperResponse[any] "Error interno del servidor"
// @Router /products [post]
func (c *ProductController) CreateProduct(ctx *gin.Context) {
	c.logger.Info("Create product endpoint called")

	// Crear comando y hacer binding del JSON request
	var command commands.CreateProductCommand
	if err := ctx.ShouldBindJSON(&command); err != nil {
		c.logger.Warn("Invalid JSON request", "error", err)
		errorResponse := wrappers.NewErrorResponse[any](
			"Invalid request data",
			err.Error(),
		)
		ctx.JSON(http.StatusBadRequest, errorResponse)
		return
	}

	c.logger.Info("Create product command", 
		"title", command.Title,
		"category_id", command.CategoryID,
		"brand_id", command.BrandID,
		"seller_id", command.SellerID,
		"price", command.Price.String())

	// Ejecutar comando a través del mediador CQRS
	response, err := contracts.Send[*commands.CreateProductCommand, commands.CreateProductResponse](
		c.mediator, 
		ctx.Request.Context(), 
		&command,
	)
	if err != nil {
		c.logger.Error("Failed to create product", "error", err)
		
		// Determinar código de estado basado en el tipo de error
		statusCode := http.StatusInternalServerError
		if strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "inactive") {
			statusCode = http.StatusUnprocessableEntity
		} else if strings.Contains(err.Error(), "validation") {
			statusCode = http.StatusBadRequest
		}
		
		errorResponse := wrappers.NewErrorResponse[any](
			"Failed to create product",
			err.Error(),
		)
		ctx.JSON(statusCode, errorResponse)
		return
	}

	c.logger.Info("Product created successfully", 
		"product_id", response.ProductID,
		"status", response.Status)

	// Aplicar wrapper de respuesta exitosa
	wrappedResponse := wrappers.NewSuccessResponse(response, "Product created successfully")
	ctx.JSON(http.StatusCreated, wrappedResponse)
}