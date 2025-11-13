package routes

import (
	"github.com/gin-gonic/gin"
	"project/internal/api/controllers/v1"
	"project/internal/application/contracts"
)

// SetupV1Routes configures all v1 API routes
// This replicates the .NET routing structure with api/v1/[controller] pattern
func SetupV1Routes(router *gin.Engine, mediator contracts.Mediator, logger contracts.Logger) {
	// Create v1 API group (equivalent to api/v1 routing in .NET)
	apiV1 := router.Group("/api/v1")

	// Product routes
	productController := v1.NewProductController(mediator, logger)
	productGroup := apiV1.Group("/products")
	{
		// GET /api/v1/products/:id - Item Detail API endpoint
		productGroup.GET("/:id", productController.GetProductDetail)
		
		// GET /api/v1/products - List products with filters and pagination
		productGroup.GET("", productController.GetProductList)
		
		// POST /api/v1/products - Create new product (CQRS Command Side)
		productGroup.POST("", productController.CreateProduct)
	}

	// Category routes
	categoryController := v1.NewCategoryController(mediator, logger)
	categoryGroup := apiV1.Group("/categories")
	{
		// GET /api/v1/categories - List categories with optional filters
		categoryGroup.GET("", categoryController.GetCategoryList)
		
		// GET /api/v1/categories/:id - Category detail with subcategories and brands
		categoryGroup.GET("/:id", categoryController.GetCategoryDetail)
	}

	// Brand routes
	brandController := v1.NewBrandController(mediator, logger)
	brandGroup := apiV1.Group("/brands")
	{
		// GET /api/v1/brands - List brands with optional filters
		brandGroup.GET("", brandController.GetBrandList)
		
		// GET /api/v1/brands/:id - Brand detail with categories and price ranges
		brandGroup.GET("/:id", brandController.GetBrandDetail)
	}

	logger.Info("V1 API routes configured successfully")
}