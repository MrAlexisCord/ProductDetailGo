package wrappers

// BaseWrapperResponse represents the standard API response wrapper
// @Description Standard response wrapper for all API endpoints 
// equivalent to the .NET BaseWrapperResponse<T>
type BaseWrapperResponse[T any] struct {
	// Success indicator
	Succeeded bool `json:"succeeded" example:"true"`
	// Success or error message
	Message *string `json:"message,omitempty" example:"Operation completed successfully"`
	// List of error messages (when Succeeded is false)
	Errors []string `json:"errors,omitempty" example:"[]"`
	// Response data (when Succeeded is true)
	Data *T `json:"data,omitempty"`
}

// WrapperResponse concrete implementation of BaseWrapperResponse
type WrapperResponse[T any] struct {
	BaseWrapperResponse[T]
}

// NewSuccessResponse creates a successful response with data
func NewSuccessResponse[T any](data T, message ...string) *WrapperResponse[T] {
	response := &WrapperResponse[T]{
		BaseWrapperResponse: BaseWrapperResponse[T]{
			Succeeded: true,
			Data:      &data,
		},
	}
	if len(message) > 0 && message[0] != "" {
		response.Message = &message[0]
	}
	return response
}

// NewErrorResponse creates an error response with message
func NewErrorResponse[T any](message string, errors ...string) *WrapperResponse[T] {
	response := &WrapperResponse[T]{
		BaseWrapperResponse: BaseWrapperResponse[T]{
			Succeeded: false,
			Message:   &message,
		},
	}
	if len(errors) > 0 {
		response.Errors = errors
	} else {
		response.Errors = []string{}
	}
	return response
}

// NewValidationErrorResponse creates a validation error response
func NewValidationErrorResponse[T any](errors []string) *WrapperResponse[T] {
	message := "Validation failed"
	return &WrapperResponse[T]{
		BaseWrapperResponse: BaseWrapperResponse[T]{
			Succeeded: false,
			Message:   &message,
			Errors:    errors,
		},
	}
}

// StringPtr returns a pointer to the given string value
// Helper function for working with optional string fields
func StringPtr(s string) *string {
	return &s
}