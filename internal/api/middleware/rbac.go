// FILE: middleware/rbac.go
package middleware

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/maxzycon/desent-test/internal/config"
	"github.com/maxzycon/desent-test/pkg/consts"
	"github.com/maxzycon/desent-test/pkg/errors"
	"github.com/maxzycon/desent-test/pkg/httputil"
	"github.com/sirupsen/logrus"
)

// PermissionChecker interface - define what middleware needs
type PermissionChecker interface {
	HasPermission(ctx context.Context, userID int64, permission string) (bool, error)
	HasAnyPermission(ctx context.Context, userID int64, permissions []string) (bool, error)
}

type RBACMiddleware struct {
	permissionService PermissionChecker // Use local interface
}

// Accept the interface, not concrete type
func NewRBACMiddleware(svc PermissionChecker) *RBACMiddleware {
	return &RBACMiddleware{permissionService: svc}
}

func (m *RBACMiddleware) HasPermissions(permissions ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, err := GetUserFromContext(c.Context())
		if err != nil {
			return httputil.WriteErrorResponse(c, errors.ErrUnauthorized)
		}

		conf := config.Get()

		if conf.AppEnv == consts.APP_ENV_DEV {
			return c.Next()
		}

		// Use the service to check permissions
		hasPermission, err := m.permissionService.HasAnyPermission(
			c.Context(),
			int64(user.ID),
			permissions,
		)
		if err != nil {
			logrus.WithError(err).Error("failed to check permissions")
			return httputil.WriteErrorResponse(c, errors.ErrInternalServer)
		}

		if !hasPermission {
			return httputil.WriteErrorResponse(c, errors.ErrForbidden)
		}

		return c.Next()
	}
}
