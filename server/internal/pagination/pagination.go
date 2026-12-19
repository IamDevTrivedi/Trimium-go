package pagination

import (
	"math"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/validation"
)

// Metadata describes one page of a list.
type Metadata struct {
	Page        int   `json:"page"`
	Limit       int   `json:"limit"`
	TotalItems  int64 `json:"total_items"`
	TotalPages  int   `json:"total_pages"`
	HasNextPage bool  `json:"has_next_page"`
	HasPrevPage bool  `json:"has_prev_page"`
}

// NewMetadata describes page among the pages of limit items that hold totalItems items in all.
func NewMetadata(page, limit int, totalItems int64) Metadata {
	totalPages := int((totalItems + int64(limit) - 1) / int64(limit))

	return Metadata{
		Page:        page,
		Limit:       limit,
		TotalItems:  totalItems,
		TotalPages:  totalPages,
		HasNextPage: page < totalPages,
		HasPrevPage: page > validation.MinPage,
	}
}

// Offset is the number of items that page skips.
func Offset(page, limit int) int {
	// Such a page holds nothing, so the skip is capped instead of overflowing.
	if int64(page-1) > int64(math.MaxInt)/int64(limit) {
		return math.MaxInt
	}

	return (page - 1) * limit
}

// FromQuery reads the page and limit parameters of a request. An absent parameter takes its default. message is empty when both follow their rules, and names the first one that does not.
func FromQuery(c *gin.Context) (page, limit int, message string) {
	page, limit = validation.DefaultPage, validation.DefaultLimit

	if raw := c.Query("page"); raw != "" {
		if !validation.IsValidPage(raw) {
			return 0, 0, validation.PageValidationMessage()
		}
		page, _ = strconv.Atoi(raw)
	}

	if raw := c.Query("limit"); raw != "" {
		if !validation.IsValidLimit(raw) {
			return 0, 0, validation.LimitValidationMessage()
		}
		limit, _ = strconv.Atoi(raw)
	}

	return page, limit, ""
}
