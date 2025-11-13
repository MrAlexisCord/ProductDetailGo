// Package fixtures provides test data fixtures for unit tests
package fixtures

import (
	"project/internal/application/features/products/queries"
	"project/internal/application/wrappers"
	"project/internal/infrastructure/persistence/models"
)

// ProductDetailFixtures provides product detail test data
type ProductDetailFixtures struct{}

// NewProductDetailFixtures creates a new ProductDetailFixtures instance
func NewProductDetailFixtures() *ProductDetailFixtures {
	return &ProductDetailFixtures{}
}

// ValidProductDetailResponse returns a complete product detail response for testing
func (f *ProductDetailFixtures) ValidProductDetailResponse() *wrappers.BaseWrapperResponse[queries.GetProductDetailResponse] {
	productDetail := f.ValidProductDetailData()
	message := "Product details retrieved successfully"
	return &wrappers.BaseWrapperResponse[queries.GetProductDetailResponse]{
		Data:      &productDetail,
		Succeeded: true,
		Message:   &message,
		Errors:    nil,
	}
}

// ValidProductDetailData returns just the query response data (for mediator mocking)
func (f *ProductDetailFixtures) ValidProductDetailData() queries.GetProductDetailResponse {
	return queries.GetProductDetailResponse{
		ID:                "MLU123456789",
		Title:             "iPhone 15 Pro Max 256GB Natural Titanium",
		Subtitle:          stringPtr("Apple iPhone 15 Pro Max con increíble sistema de cámaras"),
		Description:       stringPtr("El iPhone 15 Pro Max más avanzado hasta la fecha con chip A17 Pro, sistema de cámaras profesional y titanio de grado aeroespacial."),
		Price:             1299.99,
		OriginalPrice:     floatPtr(1399.99),
		Currency:          "USD",
		AvailableQuantity: 25,
		SoldQuantity:      150,
		Condition:         "new",
		Status:            "active",
		Permalink:         "https://articulo.mercadolibre.com.uy/MLU123456789-iphone-15-pro-max",
		ViewCount:         1250,
		FavoriteCount:     85,
		IsOnSale:          true,
		DiscountPercentage: 7.14,
		StockStatus:       "available",
		
		Category: queries.CategorySummary{
			ID:   1,
			Name: "Smartphones",
		},
		
		Brand: &queries.BrandSummary{
			ID:   2,
			Name: "Apple",
		},
		
		Seller: queries.SellerSummary{
			ID:              10,
			DisplayName:     "TechStore Uruguay",
			ReputationLevel: "platinum",
			ReputationScore: 4.9,
			IsVerified:      true,
		},
		
		Images: []queries.ProductImageSummary{
			{
				ID:        1,
				URL:       "https://http2.mlstatic.com/iphone-15-pro-max-1.jpg",
				AltText:   stringPtr("iPhone 15 Pro Max frontal"),
				IsPrimary: true,
			},
			{
				ID:        2,
				URL:       "https://http2.mlstatic.com/iphone-15-pro-max-2.jpg",
				AltText:   stringPtr("iPhone 15 Pro Max posterior"),
				IsPrimary: false,
			},
		},
		
		Attributes: []queries.ProductAttributeSummary{
			{
				ID:             1,
				AttributeName:  "Storage",
				AttributeValue: "256GB",
			},
			{
				ID:             2,
				AttributeName:  "Color",
				AttributeValue: "Natural Titanium",
			},
			{
				ID:             3,
				AttributeName:  "Screen Size",
				AttributeValue: "6.7 inches",
			},
		},
		
		ShippingOptions: []queries.ShippingOptionSummary{
			{
				ID:             1,
				ShippingMethod: "Standard",
				Cost:           0,
				Currency:       "USD",
				EstimatedDays:  intPtr(3),
				IsFree:         true,
				Description:    stringPtr("Envío gratis por compras superiores a $100"),
			},
			{
				ID:             2,
				ShippingMethod: "Express",
				Cost:           15.99,
				Currency:       "USD",
				EstimatedDays:  intPtr(1),
				IsFree:         false,
				Description:    stringPtr("Entrega al día siguiente"),
			},
		},
	}
}

// ValidProductDetailQuery returns a valid product detail query
func (f *ProductDetailFixtures) ValidProductDetailQuery() *queries.GetProductDetailQuery {
	return &queries.GetProductDetailQuery{
		ProductID: "MLU123456789",
	}
}

// ProductNotFoundQuery returns a query for a non-existent product
func (f *ProductDetailFixtures) ProductNotFoundQuery() *queries.GetProductDetailQuery {
	return &queries.GetProductDetailQuery{
		ProductID: "MLU999999999",
	}
}

// InvalidProductDetailQuery returns an invalid query (empty product ID)
func (f *ProductDetailFixtures) InvalidProductDetailQuery() *queries.GetProductDetailQuery {
	return &queries.GetProductDetailQuery{
		ProductID: "",
	}
}

// ProductDetailErrorResponse returns an error response for testing
func (f *ProductDetailFixtures) ProductDetailErrorResponse(message string, errors []string) *wrappers.BaseWrapperResponse[queries.GetProductDetailResponse] {
	msgPtr := &message
	return &wrappers.BaseWrapperResponse[queries.GetProductDetailResponse]{
		Data:      nil,
		Succeeded: false,
		Message:   msgPtr,
		Errors:    errors,
	}
}

// ProductWithoutOptionalFields returns a product with minimal required fields
func (f *ProductDetailFixtures) ProductWithoutOptionalFields() *wrappers.BaseWrapperResponse[queries.GetProductDetailResponse] {
	productDetail := queries.GetProductDetailResponse{
		ID:                "MLU987654321",
		Title:             "Basic Product Title",
		Price:             99.99,
		Currency:          "USD",
		AvailableQuantity: 1,
		SoldQuantity:      0,
		Condition:         "new",
		Status:            "active",
		Permalink:         "https://articulo.mercadolibre.com.uy/MLU987654321-basic-product",
		ViewCount:         1,
		FavoriteCount:     0,
		IsOnSale:          false,
		DiscountPercentage: 0,
		StockStatus:       "available",
		
		Category: queries.CategorySummary{
			ID:   99,
			Name: "Other",
		},
		
		Seller: queries.SellerSummary{
			ID:              99,
			DisplayName:     "Basic Seller",
			ReputationLevel: "bronze",
			ReputationScore: 3.0,
			IsVerified:      false,
		},
		
		Images:          []queries.ProductImageSummary{},
		Attributes:      []queries.ProductAttributeSummary{},
		ShippingOptions: []queries.ShippingOptionSummary{},
	}

	message := "Product details retrieved successfully"
	return &wrappers.BaseWrapperResponse[queries.GetProductDetailResponse]{
		Data:      &productDetail,
		Succeeded: true,
		Message:   &message,
		Errors:    nil,
	}
}

// ModelProductFixture returns a GORM model for database testing
func (f *ProductDetailFixtures) ModelProductFixture() models.Product {
	return models.Product{
		// This would need to be implemented based on the actual Product model
		// For now, returning empty struct as placeholder
	}
}

// Helper functions for pointer creation
func stringPtr(s string) *string {
	return &s
}

func floatPtr(f float64) *float64 {
	return &f
}

func intPtr(i int) *int {
	return &i
}

// ProductListFixtures provides product list test data
type ProductListFixtures struct{}

// NewProductListFixtures creates a new ProductListFixtures instance
func NewProductListFixtures() *ProductListFixtures {
	return &ProductListFixtures{}
}

// ValidProductListQuery returns a valid product list query
func (f *ProductListFixtures) ValidProductListQuery() *queries.GetProductListQuery {
	return &queries.GetProductListQuery{
		Search:     "",
		CategoryID: nil,
		BrandID:    nil,
		SellerID:   nil,
		MinPrice:   nil,
		MaxPrice:   nil,
		SortBy:     "",
		Page:       1,
		Limit:      20,
	}
}

// ProductListQueryWithFilters returns a query with multiple filters
func (f *ProductListFixtures) ProductListQueryWithFilters() *queries.GetProductListQuery {
	categoryID := 1
	brandID := 2
	minPrice := 100.0
	maxPrice := 500.0
	
	return &queries.GetProductListQuery{
		Search:     "iPhone",
		CategoryID: &categoryID,
		BrandID:    &brandID,
		SellerID:   nil,
		MinPrice:   &minPrice,
		MaxPrice:   &maxPrice,
		SortBy:     "price_asc",
		Page:       1,
		Limit:      10,
	}
}

// InvalidProductListQuery returns a query with invalid parameters
func (f *ProductListFixtures) InvalidProductListQuery() *queries.GetProductListQuery {
	return &queries.GetProductListQuery{
		Page:  -1,
		Limit: 150, // Over maximum
	}
}