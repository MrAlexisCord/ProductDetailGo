package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"project/internal/application/wrappers"
)

// NotFoundMiddleware handles 404 Not Found errors
// Equivalent to .NET NotFoundMiddleware
func NotFoundMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Check if the status is 404 and response hasn't started
		if c.Writer.Status() == http.StatusNotFound && !c.Writer.Written() {
			message := "El recurso que estás buscando no existe."
			
			response := wrappers.BaseWrapperResponse[string]{
				Succeeded: false,
				Message:   &message,
				Errors:    []string{message},
			}

			c.JSON(http.StatusNotFound, response)
			c.Abort()
		}
	}
}