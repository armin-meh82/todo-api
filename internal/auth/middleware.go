package auth

import (
	"github.com/armin-meh82/todo-api/internal/apperrors"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(secret string) gin.HandlerFunc {

	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			apperrors.Handle(
				c,
				apperrors.ErrUnauthorized,
			)

			c.Abort()
			return
		}

		parts := strings.SplitN(
			authHeader,
			" ",
			2,
		)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {

			apperrors.Handle(
				c,
				apperrors.ErrUnauthorized,
			)

			c.Abort()
			return
		}

		claims, err := ValidateJWT(
			parts[1],
			secret,
		)

		if err != nil {
			apperrors.Handle(
				c,
				apperrors.ErrUnauthorized,
			)

			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)

		c.Next()
	}
}
