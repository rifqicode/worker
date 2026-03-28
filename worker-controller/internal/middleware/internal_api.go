package middleware

import (
	"net/http"
	"strings"
	"worker-controller/pkg/utils"

	"github.com/gin-gonic/gin"
)

func InternalAPIKeyMiddleware(expectedKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.TrimSpace(expectedKey) == "" {
			utils.ErrorResponse(c, http.StatusServiceUnavailable, "Internal API key is not configured")
			c.Abort()
			return
		}

		providedKey := strings.TrimSpace(c.GetHeader("X-API-Key"))
		if providedKey == "" || providedKey != expectedKey {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid internal API key")
			c.Abort()
			return
		}

		c.Next()
	}
}
