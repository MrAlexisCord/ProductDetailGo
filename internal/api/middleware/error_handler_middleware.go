package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"project/internal/application/exceptions"
	"project/internal/application/wrappers"
)

// ErrorHandlerMiddleware handles all application errors globally
// Equivalent to .NET ErrorHandlerMiddleware
func ErrorHandlerMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		if err, ok := recovered.(error); ok {
			handleError(c, err)
		} else {
			handleError(c, fmt.Errorf("%v", recovered))
		}
		c.Abort()
	})
}

// handleError processes different types of errors and returns appropriate responses
// Matches the error handling logic from .NET ErrorHandlerMiddleware
func handleError(c *gin.Context, err error) {
	// Check if response has already started
	if c.Writer.Written() {
		return
	}

	switch e := err.(type) {
	case *exceptions.NullFileException:
		response := wrappers.NewErrorResponse[string](e.Message, e.Message)
		c.JSON(http.StatusBadRequest, response)

	case *exceptions.NotFoundException:
		response := wrappers.NewErrorResponse[string](e.Message)
		c.JSON(http.StatusNotFound, response)

	case *exceptions.ApiException:
		// Custom application error
		response := wrappers.NewErrorResponse[string](e.Message)
		c.JSON(http.StatusBadRequest, response)

	case *exceptions.ValidationException:
		// Custom application error with multiple errors
		response := wrappers.NewErrorResponse[string](e.Message, e.Errors...)
		c.JSON(http.StatusBadRequest, response)

	case *exceptions.UnauthorizedException:
		response := wrappers.NewErrorResponse[string](e.Message)
		c.JSON(http.StatusUnauthorized, response)

	case *exceptions.ExternalApiException:
		response := wrappers.NewErrorResponse[string](e.Message, e.Message)
		c.JSON(http.StatusBadRequest, response)

	case *exceptions.RecordAlreadyExistException:
		response := wrappers.NewErrorResponse[string](e.Message)
		c.JSON(http.StatusConflict, response)

	default:
		// Default to internal server error
		response := wrappers.NewErrorResponse[string]("Error interno del servidor")
		c.JSON(http.StatusInternalServerError, response)
	}
}