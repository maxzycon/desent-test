package middleware

import (
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/maxzycon/desent-test/internal/config"
	"github.com/maxzycon/desent-test/pkg/errors"
	"github.com/maxzycon/desent-test/pkg/httputil"
)

type JWTClaims struct {
	ID  int32     `json:"id"`
	Exp time.Time `json:"exp"`
}

func JWTProtected(conf *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get token from header
		auth := c.Get("Authorization")
		if auth == "" {
			return httputil.WriteErrorResponse(c, errors.ErrUnauthorized)
		}

		parts := strings.Split(auth, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return httputil.WriteErrorResponse(c, errors.ErrUnauthorized)
		}

		token := parts[1]

		if token != "dummy-token" {
			return httputil.WriteErrorResponse(c, errors.ErrUnauthorized)
		}

		return c.Next()
	}
}

// GetUserFromContext retrieves user information from context
func GetUserFromContext(ctx context.Context) (*JWTClaims, error) {
	user := ctx.Value("user")
	if user == nil {
		return nil, errors.ErrUnauthorized
	}
	return user.(*JWTClaims), nil
}
