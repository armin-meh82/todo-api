package apperrors

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Handle(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error: err.Error(),
		})

	case errors.Is(err, ErrUnauthorized):
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error: err.Error(),
		})

	case errors.Is(err, ErrForbidden):
		c.JSON(http.StatusForbidden, ErrorResponse{
			Error: err.Error(),
		})

	case errors.Is(err, ErrConflict):
		c.JSON(http.StatusConflict, ErrorResponse{
			Error: err.Error(),
		})

	case errors.Is(err, ErrInvalidInput):
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: err.Error(),
		})

	default:
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: "internal server error",
		})
	}
}
