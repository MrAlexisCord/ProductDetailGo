package v1

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"project/internal/application/contracts"
	"project/internal/application/features/categories/queries"
	"project/internal/application/wrappers"
)

// CategoryController maneja los endpoints relacionados con categorías
type CategoryController struct {
	mediator contracts.Mediator
	logger   contracts.Logger
}

// NewCategoryController crea una nueva instancia del controlador de categorías
func NewCategoryController(mediator contracts.Mediator, logger contracts.Logger) *CategoryController {
	return &CategoryController{
		mediator: mediator,
		logger:   logger,
	}
}

// GetCategoryList obtiene la lista de categorías con filtros opcionales
// @Summary Listar categorías
// @Description Obtiene una lista de categorías, opcionalmente filtrada por categoría padre o nivel
// @Tags Categories
// @Accept json
// @Produce json
// @Param parent_id query int false "ID de la categoría padre (para obtener subcategorías)"
// @Param level query int false "Nivel de categorías a obtener (0=raíz, 1=nivel1, etc.)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /categories [get]
func (c *CategoryController) GetCategoryList(ctx *gin.Context) {
	c.logger.Info("Category list endpoint called")

	// Crear query y hacer binding de parámetros
	var query queries.GetCategoryListQuery
	if err := ctx.ShouldBindQuery(&query); err != nil {
		c.logger.Warn("Invalid query parameters", "error", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"succeeded": false,
			"message":   "Invalid query parameters",
			"errors":    []string{err.Error()},
		})
		return
	}

	c.logger.Info("Category list query", 
		"parent_id", query.ParentID,
		"level", query.Level)

	// Ejecutar a través del mediador
	response, err := contracts.Send[*queries.GetCategoryListQuery, queries.GetCategoryListResponse](c.mediator, ctx.Request.Context(), &query)
	if err != nil {
		c.logger.Error("Failed to get category list", "error", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"succeeded": false,
			"message":   "Failed to retrieve category list",
			"errors":    []string{err.Error()},
		})
		return
	}

	c.logger.Info("Category list retrieved successfully", "count", len(response.Categories))
	
	// Aplicar wrapper de respuesta
	wrappedResponse := wrappers.NewSuccessResponse(response, "Categories retrieved successfully")
	ctx.JSON(http.StatusOK, wrappedResponse)
}

// GetCategoryDetail obtiene los detalles completos de una categoría
// @Summary Obtener detalles de categoría
// @Description Obtiene todos los detalles de una categoría incluyendo subcategorías, breadcrumbs y marcas populares
// @Tags Categories
// @Accept json
// @Produce json
// @Param id path int true "ID de la categoría"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /categories/{id} [get]
func (c *CategoryController) GetCategoryDetail(ctx *gin.Context) {
	c.logger.Info("Category detail endpoint called", "category_id", ctx.Param("id"))

	// Validar parámetro de entrada
	categoryIDStr := ctx.Param("id")
	if categoryIDStr == "" {
		c.logger.Warn("Missing category ID parameter")
		ctx.JSON(http.StatusBadRequest, gin.H{
			"succeeded": false,
			"message":   "Category ID is required",
			"errors":    []string{"Missing category ID in URL path"},
		})
		return
	}

	// Convertir ID a entero
	categoryID, err := strconv.Atoi(categoryIDStr)
	if err != nil {
		c.logger.Warn("Invalid category ID format", "category_id", categoryIDStr)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"succeeded": false,
			"message":   "Invalid category ID format",
			"errors":    []string{"Category ID must be a valid integer"},
		})
		return
	}

	// Crear query
	query := &queries.GetCategoryDetailQuery{
		CategoryID: categoryID,
	}

	// Ejecutar a través del mediador
	response, err := contracts.Send[*queries.GetCategoryDetailQuery, queries.GetCategoryDetailResponse](c.mediator, ctx.Request.Context(), query)
	if err != nil {
		c.logger.Error("Failed to get category details", "category_id", categoryID, "error", err)
		
		// Determinar status code basado en el error
		statusCode := http.StatusInternalServerError
		if err.Error() == "category not found" {
			statusCode = http.StatusNotFound
		}
		
		ctx.JSON(statusCode, gin.H{
			"succeeded": false,
			"message":   "Failed to retrieve category details",
			"errors":    []string{err.Error()},
		})
		return
	}

	c.logger.Info("Category details retrieved successfully", "category_id", categoryID)
	
	// Aplicar wrapper de respuesta
	wrappedResponse := wrappers.NewSuccessResponse(response, "Category details retrieved successfully")
	ctx.JSON(http.StatusOK, wrappedResponse)
}