package response

import (
	"math"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Body is the standard API envelope.
type Body struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

// PaginatedData wraps a paginated list response.
type PaginatedData struct {
	Items      interface{} `json:"items"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	TotalPages int         `json:"total_pages"`
}

// Success sends a 2xx JSON response.
func Success(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, Body{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error sends a 4xx/5xx JSON response.
func Error(c *gin.Context, status int, message string, errs interface{}) {
	c.JSON(status, Body{
		Success: false,
		Message: message,
		Errors:  errs,
	})
}

// ValidationError sends a 422 with structured field errors.
func ValidationError(c *gin.Context, errs interface{}) {
	c.JSON(http.StatusUnprocessableEntity, Body{
		Success: false,
		Message: "validation failed",
		Errors:  errs,
	})
}

// Paginated builds a PaginatedData response.
func Paginated(items interface{}, total int64, page, limit int) PaginatedData {
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	return PaginatedData{
		Items:      items,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}
}
