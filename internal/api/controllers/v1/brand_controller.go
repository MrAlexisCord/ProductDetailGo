package v1

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"project/internal/application/contracts"
)

// BrandController maneja los endpoints relacionados con marcas
type BrandController struct {
	mediator contracts.Mediator
	logger   contracts.Logger
}

// NewBrandController crea una nueva instancia del controlador de marcas
func NewBrandController(mediator contracts.Mediator, logger contracts.Logger) *BrandController {
	return &BrandController{
		mediator: mediator,
		logger:   logger,
	}
}

// GetBrandList obtiene la lista de marcas con filtros opcionales
// @Summary Listar marcas
// @Description Obtiene una lista de marcas con filtros opcionales
// @Tags Brands
// @Accept json
// @Produce json
// @Param search query string false "Búsqueda por nombre de marca"
// @Param popular query bool false "Filtrar solo marcas populares"
// @Param page query int false "Número de página" default(1)
// @Param limit query int false "Elementos por página (máx 100)" default(20)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /brands [get]
func (c *BrandController) GetBrandList(ctx *gin.Context) {
	c.logger.Info("Brand list endpoint called")

	// Obtener parámetros de consulta
	search := ctx.Query("search")
	popularStr := ctx.Query("popular")
	pageStr := ctx.DefaultQuery("page", "1")
	limitStr := ctx.DefaultQuery("limit", "20")

	c.logger.Info("Brand list parameters", 
		"search", search, 
		"popular", popularStr,
		"page", pageStr,
		"limit", limitStr)

	// Convertir parámetros
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		limit = 20
	}

	popular := popularStr == "true"

	// Datos mock con filtrado
	allBrands := []gin.H{
		{"id": 1, "name": "Samsung", "product_count": 150, "is_popular": true},
		{"id": 2, "name": "Apple", "product_count": 95, "is_popular": true},
		{"id": 3, "name": "Sony", "product_count": 120, "is_popular": true},
		{"id": 4, "name": "LG", "product_count": 85, "is_popular": false},
		{"id": 5, "name": "Xiaomi", "product_count": 75, "is_popular": false},
		{"id": 6, "name": "Huawei", "product_count": 60, "is_popular": false},
	}

	// Filtrar por búsqueda
	var filteredBrands []gin.H
	for _, brand := range allBrands {
		brandName := brand["name"].(string)
		
		// Filtro por búsqueda
		if search != "" && !contains(strings.ToLower(brandName), strings.ToLower(search)) {
			continue
		}

		// Filtro por popular
		if popular && !brand["is_popular"].(bool) {
			continue
		}

		filteredBrands = append(filteredBrands, brand)
	}

	// Calcular paginación
	total := len(filteredBrands)
	totalPages := (total + limit - 1) / limit
	
	startIndex := (page - 1) * limit
	endIndex := startIndex + limit
	
	if startIndex >= total {
		filteredBrands = []gin.H{}
	} else {
		if endIndex > total {
			endIndex = total
		}
		filteredBrands = filteredBrands[startIndex:endIndex]
	}

	ctx.JSON(http.StatusOK, gin.H{
		"succeeded": true,
		"message":   "Brands retrieved successfully",
		"data": gin.H{
			"brands": filteredBrands,
			"pagination": gin.H{
				"page":         page,
				"page_size":    limit,
				"total":        total,
				"total_pages":  totalPages,
				"has_next":     page < totalPages,
				"has_previous": page > 1,
			},
		},
	})
}

// GetBrandDetail obtiene los detalles completos de una marca
// @Summary Obtener detalles de marca
// @Description Obtiene todos los detalles de una marca incluyendo categorías y rangos de precios
// @Tags Brands
// @Accept json
// @Produce json
// @Param id path int true "ID de la marca"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /brands/{id} [get]
func (c *BrandController) GetBrandDetail(ctx *gin.Context) {
	c.logger.Info("Brand detail endpoint called", "brand_id", ctx.Param("id"))

	// Validar parámetro de entrada
	brandIDStr := ctx.Param("id")
	if brandIDStr == "" {
		c.logger.Warn("Missing brand ID parameter")
		ctx.JSON(http.StatusBadRequest, gin.H{
			"succeeded": false,
			"message":   "Brand ID is required",
			"errors":    []string{"Missing brand ID in URL path"},
		})
		return
	}

	// Convertir ID a entero
	brandID, err := strconv.Atoi(brandIDStr)
	if err != nil {
		c.logger.Warn("Invalid brand ID format", "brand_id", brandIDStr)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"succeeded": false,
			"message":   "Invalid brand ID format",
			"errors":    []string{"Brand ID must be a valid integer"},
		})
		return
	}

	c.logger.Info("Brand detail query", "brand_id", brandID)

	// Datos mock de marcas
	brands := map[int]gin.H{
		1: {
			"id":            1,
			"name":          "Samsung",
			"logo_url":      "https://example.com/samsung-logo.png",
			"description":   "Samsung Electronics Co., Ltd. es una empresa multinacional de tecnología.",
			"website":       "https://www.samsung.com",
			"product_count": 150,
			"is_popular":    true,
			"is_active":     true,
			"categories": []gin.H{
				{"id": 1, "name": "Smartphones", "path": "Electronics/Smartphones", "product_count": 45},
				{"id": 2, "name": "Televisores", "path": "Electronics/TV", "product_count": 30},
				{"id": 3, "name": "Electrodomésticos", "path": "Home/Appliances", "product_count": 75},
			},
			"price_ranges": []gin.H{
				{"min": 0, "max": 500, "count": 25},
				{"min": 500, "max": 1000, "count": 45},
				{"min": 1000, "max": 2000, "count": 60},
				{"min": 2000, "max": 5000, "count": 20},
			},
		},
		2: {
			"id":            2,
			"name":          "Apple",
			"logo_url":      "https://example.com/apple-logo.png",
			"description":   "Apple Inc. es una empresa multinacional estadounidense de tecnología.",
			"website":       "https://www.apple.com",
			"product_count": 95,
			"is_popular":    true,
			"is_active":     true,
			"categories": []gin.H{
				{"id": 1, "name": "Smartphones", "path": "Electronics/Smartphones", "product_count": 25},
				{"id": 4, "name": "Laptops", "path": "Electronics/Computers", "product_count": 35},
				{"id": 5, "name": "Tablets", "path": "Electronics/Tablets", "product_count": 35},
			},
			"price_ranges": []gin.H{
				{"min": 500, "max": 1000, "count": 10},
				{"min": 1000, "max": 2000, "count": 35},
				{"min": 2000, "max": 5000, "count": 50},
			},
		},
		3: {
			"id":            3,
			"name":          "Sony",
			"logo_url":      "https://example.com/sony-logo.png",
			"description":   "Sony Corporation es una empresa multinacional japonesa de electrónica.",
			"website":       "https://www.sony.com",
			"product_count": 120,
			"is_popular":    true,
			"is_active":     true,
			"categories": []gin.H{
				{"id": 2, "name": "Televisores", "path": "Electronics/TV", "product_count": 40},
				{"id": 6, "name": "Auriculares", "path": "Electronics/Audio", "product_count": 50},
				{"id": 7, "name": "Cámaras", "path": "Electronics/Photography", "product_count": 30},
			},
			"price_ranges": []gin.H{
				{"min": 0, "max": 500, "count": 40},
				{"min": 500, "max": 1000, "count": 50},
				{"min": 1000, "max": 2000, "count": 30},
			},
		},
	}

	// Buscar la marca
	brand, exists := brands[brandID]
	if !exists {
		c.logger.Warn("Brand not found", "brand_id", brandID)
		ctx.JSON(http.StatusNotFound, gin.H{
			"succeeded": false,
			"message":   "Brand not found",
			"errors":    []string{"No brand found with the specified ID"},
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"succeeded": true,
		"message":   "Brand details retrieved successfully",
		"data": gin.H{
			"brand": brand,
		},
	})
}

// contains es una función helper para verificar si una cadena contiene otra
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}