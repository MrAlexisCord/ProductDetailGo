package wrappers_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"project/internal/application/wrappers"
)

// TestWrapperResponse tests the response wrapper functionality
// Critical for Item Detail API consistent response format
func TestWrapperResponse(t *testing.T) {
	t.Run("NewSuccessResponse", func(t *testing.T) {
		tests := []struct {
			name           string
			data           interface{}
			message        []string
			validateResult func(*testing.T, *wrappers.WrapperResponse[interface{}])
		}{
			{
				name:    "WithValidData_ShouldCreateSuccessWrapper",
				data:    map[string]interface{}{"id": "MLU123", "title": "Test Product"},
				message: []string{"Operation completed successfully"},
				validateResult: func(t *testing.T, result *wrappers.WrapperResponse[interface{}]) {
					assert.True(t, result.Succeeded)
					assert.NotNil(t, result.Data)
					assert.Equal(t, "Operation completed successfully", *result.Message)
					assert.Nil(t, result.Errors)
					
					// Validate data content - now Data is interface{}, so we can assert
					data := *result.Data
					dataMap, ok := data.(map[string]interface{})
					require.True(t, ok, "Expected data to be map[string]interface{}")
					assert.Equal(t, "MLU123", dataMap["id"])
					assert.Equal(t, "Test Product", dataMap["title"])
				},
			},
			{
				name:    "WithDataAndNoMessage_ShouldCreateSuccessWrapperWithoutMessage",
				data:    "simple string data",
				message: []string{},
				validateResult: func(t *testing.T, result *wrappers.WrapperResponse[interface{}]) {
					assert.True(t, result.Succeeded)
					assert.NotNil(t, result.Data)
					assert.Nil(t, result.Message)
					assert.Nil(t, result.Errors)
					
					assert.Equal(t, "simple string data", *result.Data)
				},
			},
			{
				name:    "WithEmptyStringMessage_ShouldCreateSuccessWrapperWithoutMessage",
				data:    123,
				message: []string{""},
				validateResult: func(t *testing.T, result *wrappers.WrapperResponse[interface{}]) {
					assert.True(t, result.Succeeded)
					assert.NotNil(t, result.Data)
					assert.Nil(t, result.Message)
					assert.Nil(t, result.Errors)
					
					assert.Equal(t, 123, *result.Data)
				},
			},
			{
				name:    "WithNilData_ShouldCreateSuccessWrapperWithNilData",
				data:    nil,
				message: []string{"Success with nil data"},
				validateResult: func(t *testing.T, result *wrappers.WrapperResponse[interface{}]) {
					assert.True(t, result.Succeeded)
					assert.NotNil(t, result.Data) // Data pointer exists
					assert.Nil(t, *result.Data)   // But points to nil
					assert.Equal(t, "Success with nil data", *result.Message)
					assert.Nil(t, result.Errors)
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				// Act
				var result *wrappers.WrapperResponse[interface{}]
				if len(tt.message) > 0 {
					result = wrappers.NewSuccessResponse(tt.data, tt.message...)
				} else {
					result = wrappers.NewSuccessResponse(tt.data)
				}
				
				// Assert
				require.NotNil(t, result)
				tt.validateResult(t, result)
			})
		}
	})

	t.Run("NewErrorResponse", func(t *testing.T) {
		tests := []struct {
			name           string
			message        string
			errors         []string
			validateResult func(*testing.T, *wrappers.WrapperResponse[interface{}])
		}{
			{
				name:    "WithErrorMessage_ShouldCreateErrorWrapper",
				message: "Failed to retrieve product details",
				errors:  []string{"Product not found", "Database connection failed"},
				validateResult: func(t *testing.T, result *wrappers.WrapperResponse[interface{}]) {
					assert.False(t, result.Succeeded)
					assert.Nil(t, result.Data)
					assert.Equal(t, "Failed to retrieve product details", *result.Message)
					require.NotNil(t, result.Errors)
					assert.Len(t, result.Errors, 2)
					assert.Contains(t, result.Errors, "Product not found")
					assert.Contains(t, result.Errors, "Database connection failed")
				},
			},
			{
				name:    "WithMessageAndNoErrors_ShouldCreateErrorWrapperWithEmptyErrors",
				message: "Validation failed",
				errors:  []string{},
				validateResult: func(t *testing.T, result *wrappers.WrapperResponse[interface{}]) {
					assert.False(t, result.Succeeded)
					assert.Nil(t, result.Data)
					assert.Equal(t, "Validation failed", *result.Message)
					require.NotNil(t, result.Errors)
					assert.Len(t, result.Errors, 0)
				},
			},
			{
				name:    "WithMessageOnly_ShouldCreateErrorWrapperWithEmptyErrors",
				message: "Internal server error",
				errors:  nil,
				validateResult: func(t *testing.T, result *wrappers.WrapperResponse[interface{}]) {
					assert.False(t, result.Succeeded)
					assert.Nil(t, result.Data)
					assert.Equal(t, "Internal server error", *result.Message)
					require.NotNil(t, result.Errors)
					assert.Len(t, result.Errors, 0)
				},
			},
			{
				name:    "WithSingleError_ShouldCreateErrorWrapperWithOneError",
				message: "Product ID is required",
				errors:  []string{"Missing product ID in URL path"},
				validateResult: func(t *testing.T, result *wrappers.WrapperResponse[interface{}]) {
					assert.False(t, result.Succeeded)
					assert.Nil(t, result.Data)
					assert.Equal(t, "Product ID is required", *result.Message)
					require.NotNil(t, result.Errors)
					assert.Len(t, result.Errors, 1)
					assert.Equal(t, "Missing product ID in URL path", result.Errors[0])
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				// Act
				result := wrappers.NewErrorResponse[interface{}](tt.message, tt.errors...)
				
				// Assert
				require.NotNil(t, result)
				tt.validateResult(t, result)
			})
		}
	})

	t.Run("NewValidationErrorResponse", func(t *testing.T) {
		tests := []struct {
			name           string
			errors         []string
			validateResult func(*testing.T, *wrappers.WrapperResponse[interface{}])
		}{
			{
				name:   "WithErrors_ShouldCreateValidationWrapper",
				errors: []string{"Product ID is required", "Price must be greater than 0"},
				validateResult: func(t *testing.T, result *wrappers.WrapperResponse[interface{}]) {
					assert.False(t, result.Succeeded)
					assert.Nil(t, result.Data)
					assert.Equal(t, "Validation failed", *result.Message)
					require.NotNil(t, result.Errors)
					assert.Len(t, result.Errors, 2)
					assert.Contains(t, result.Errors, "Product ID is required")
					assert.Contains(t, result.Errors, "Price must be greater than 0")
				},
			},
			{
				name:   "WithEmptyErrors_ShouldCreateValidationWrapperWithEmptyErrors",
				errors: []string{},
				validateResult: func(t *testing.T, result *wrappers.WrapperResponse[interface{}]) {
					assert.False(t, result.Succeeded)
					assert.Nil(t, result.Data)
					assert.Equal(t, "Validation failed", *result.Message)
					require.NotNil(t, result.Errors)
					assert.Len(t, result.Errors, 0)
				},
			},
			{
				name:   "WithNilErrors_ShouldCreateValidationWrapperWithNilErrors",
				errors: nil,
				validateResult: func(t *testing.T, result *wrappers.WrapperResponse[interface{}]) {
					assert.False(t, result.Succeeded)
					assert.Nil(t, result.Data)
					assert.Equal(t, "Validation failed", *result.Message)
					assert.Nil(t, result.Errors) // With nil input, Errors should be nil
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				// Act
				result := wrappers.NewValidationErrorResponse[interface{}](tt.errors)
				
				// Assert
				require.NotNil(t, result)
				tt.validateResult(t, result)
			})
		}
	})
}

// TestWrapperResponse_TypeSafety tests generic type safety
func TestWrapperResponse_TypeSafety(t *testing.T) {
	t.Run("WithSpecificType_ShouldMaintainTypeSafety", func(t *testing.T) {
		// Arrange
		type ProductData struct {
			ID    string  `json:"id"`
			Title string  `json:"title"`
			Price float64 `json:"price"`
		}

		productData := ProductData{
			ID:    "MLU123456789",
			Title: "iPhone 15 Pro Max",
			Price: 1299.99,
		}

		// Act
		successResponse := wrappers.NewSuccessResponse(productData, "Product retrieved successfully")
		errorResponse := wrappers.NewErrorResponse[ProductData]("Product not found", "Invalid product ID")

		// Assert
		require.NotNil(t, successResponse)
		assert.True(t, successResponse.Succeeded)
		require.NotNil(t, successResponse.Data)
		
		// Type safety validation
		retrievedData := *successResponse.Data
		assert.Equal(t, "MLU123456789", retrievedData.ID)
		assert.Equal(t, "iPhone 15 Pro Max", retrievedData.Title)
		assert.Equal(t, 1299.99, retrievedData.Price)

		require.NotNil(t, errorResponse)
		assert.False(t, errorResponse.Succeeded)
		assert.Nil(t, errorResponse.Data)
	})
}

// TestWrapperResponse_ItemDetailAPICompliance tests compliance with Item Detail API requirements
func TestWrapperResponse_ItemDetailAPICompliance(t *testing.T) {
	t.Run("ShouldMatchMercadoLibreAPIFormat", func(t *testing.T) {
		// Arrange - Simulate MercadoLibre Item Detail API response structure
		itemDetailData := map[string]interface{}{
			"id":                 "MLU123456789",
			"title":              "iPhone 15 Pro Max 256GB Natural Titanium",
			"price":              1299.99,
			"currency_id":        "USD",
			"available_quantity": 25,
			"condition":          "new",
			"category": map[string]interface{}{
				"id":   "MLA1055",
				"name": "Smartphones",
			},
			"seller": map[string]interface{}{
				"id":               10,
				"nickname":         "TECHSTORE_UY",
				"reputation_level": "platinum",
			},
			"pictures": []map[string]interface{}{
				{
					"id":  "123-IMG1",
					"url": "https://http2.mlstatic.com/iphone-15-pro-max-1.jpg",
				},
			},
		}

		// Act - Use correct type for map[string]interface{}
		response := wrappers.NewSuccessResponse[map[string]interface{}](itemDetailData, "Item details retrieved successfully")

		// Assert
		require.NotNil(t, response)
		assert.True(t, response.Succeeded)
		assert.Equal(t, "Item details retrieved successfully", *response.Message)
		assert.Nil(t, response.Errors)

		// Validate response structure matches expected API format
		require.NotNil(t, response.Data)
		itemData := *response.Data
		
		assert.Equal(t, "MLU123456789", itemData["id"])
		assert.Equal(t, "iPhone 15 Pro Max 256GB Natural Titanium", itemData["title"])
		assert.Equal(t, 1299.99, itemData["price"])
		
		// Validate nested structures
		category, ok := itemData["category"].(map[string]interface{})
		require.True(t, ok, "Expected category to be map[string]interface{}")
		assert.Equal(t, "MLA1055", category["id"])
		assert.Equal(t, "Smartphones", category["name"])
		
		seller, ok := itemData["seller"].(map[string]interface{})
		require.True(t, ok, "Expected seller to be map[string]interface{}")
		assert.Equal(t, 10, seller["id"]) // int type as defined in test data
		assert.Equal(t, "TECHSTORE_UY", seller["nickname"])
		
		pictures, ok := itemData["pictures"].([]map[string]interface{})
		require.True(t, ok, "Expected pictures to be []map[string]interface{}")
		assert.Len(t, pictures, 1)
		assert.Equal(t, "123-IMG1", pictures[0]["id"])
	})

	t.Run("ShouldHandleErrorsConsistentlyForItemDetailAPI", func(t *testing.T) {
		// Arrange & Act - Simulate common Item Detail API errors
		notFoundResponse := wrappers.NewErrorResponse[interface{}](
			"Item not found",
			"Item with ID MLU999999999 does not exist",
		)
		
		validationResponse := wrappers.NewValidationErrorResponse[interface{}]([]string{
			"Item ID is required",
			"Item ID format is invalid",
		})
		
		serverErrorResponse := wrappers.NewErrorResponse[interface{}](
			"Internal server error",
			"Database connection failed",
			"External service unavailable",
		)

		// Assert
		// Not Found Error
		assert.False(t, notFoundResponse.Succeeded)
		assert.Equal(t, "Item not found", *notFoundResponse.Message)
		assert.Contains(t, notFoundResponse.Errors[0], "MLU999999999")
		
		// Validation Error
		assert.False(t, validationResponse.Succeeded)
		assert.Equal(t, "Validation failed", *validationResponse.Message)
		assert.Len(t, validationResponse.Errors, 2)
		
		// Server Error
		assert.False(t, serverErrorResponse.Succeeded)
		assert.Equal(t, "Internal server error", *serverErrorResponse.Message)
		assert.Len(t, serverErrorResponse.Errors, 2)
	})
}

// TestWrapperResponse_EdgeCases tests edge cases and boundary conditions
func TestWrapperResponse_EdgeCases(t *testing.T) {
	t.Run("WithVeryLongMessage_ShouldHandleCorrectly", func(t *testing.T) {
		// Arrange
		longMessage := "This is a very long error message that might occur in real scenarios where detailed error information is provided to help developers understand what went wrong during the Item Detail API processing. " +
			"It includes detailed technical information about the failure and potential remediation steps that could be taken to resolve the issue."

		// Act
		response := wrappers.NewErrorResponse[interface{}](longMessage)

		// Assert
		assert.False(t, response.Succeeded)
		assert.Equal(t, longMessage, *response.Message)
		assert.Len(t, response.Errors, 0)
	})

	t.Run("WithManyErrors_ShouldHandleCorrectly", func(t *testing.T) {
		// Arrange
		manyErrors := make([]string, 50)
		for i := 0; i < 50; i++ {
			manyErrors[i] = fmt.Sprintf("Validation error %d: Field_%d is invalid", i+1, i+1)
		}

		// Act
		response := wrappers.NewErrorResponse[interface{}]("Multiple validation errors", manyErrors...)

		// Assert
		assert.False(t, response.Succeeded)
		assert.Equal(t, "Multiple validation errors", *response.Message)
		assert.Len(t, response.Errors, 50)
		assert.Equal(t, "Validation error 1: Field_1 is invalid", response.Errors[0])
		assert.Equal(t, "Validation error 50: Field_50 is invalid", response.Errors[49])
	})
}