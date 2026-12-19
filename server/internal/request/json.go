package request

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/response"
)

// MaxJSONBodyBytes is the maximum allowed size for JSON request bodies (1 MiB).
const MaxJSONBodyBytes int64 = 1 << 20

// BindJSON bounds the request body to MaxJSONBodyBytes, decodes it as JSON into
// dst, and writes a standardized error response when binding fails.
// It returns false if an error response was written.
func BindJSON(c *gin.Context, dst any) bool {
	if c.Request.Body != nil {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxJSONBodyBytes)
	}

	if err := c.ShouldBindJSON(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			response.Error(c, http.StatusRequestEntityTooLarge, "Request body too large")
			return false
		}

		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return false
	}

	return true
}
