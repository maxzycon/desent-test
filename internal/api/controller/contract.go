package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/maxzycon/desent-test/internal/api/middleware"
	"github.com/maxzycon/desent-test/internal/api/service"
	"github.com/maxzycon/desent-test/internal/config"
)

const (
	// ----- Users
	UsersCreate       = "/users"
	UsersGetAll       = "/users"
	UsersGetByID      = "/users/:id"
	UsersUpdate       = "/users/:id"
	UsersUpdateStatus = "/users_update_status"
	UsersDelete       = "/users/:id"
)

type ControllerParams struct {
	V1        fiber.Router
	OpenApiV1 fiber.Router
	Conf      *config.Config
	Service   service.GlobalServices
	Rbac      *middleware.RBACMiddleware
}

type controller struct {
	v1      fiber.Router
	openApi fiber.Router
	conf    *config.Config
	service service.GlobalServices
	rbac    *middleware.RBACMiddleware
}

func New(params *ControllerParams) *controller {
	return &controller{
		v1:      params.V1,
		openApi: params.OpenApiV1,
		conf:    params.Conf,
		service: params.Service,
		rbac:    params.Rbac,
	}
}

func (c *controller) Init() {
	// c.openApi.Get("/profile", c.handlerProfile)
	c.openApi.Post("/auth/token", c.handlerLogin)
	c.openApi.Post("/refresh_token", c.handlerRefreshToken)

	// ----- Role
	role := c.openApi.Group("/role", middleware.JWTProtected(c.conf))
	role.Get("/pluck", c.handlerGetRolePluck)
	role.Get("/pagination", c.handlerRolePagination)
	role.Post("/create", c.handlerCreateRole)
	role.Get("/get/:id", c.handlerGetRoleByID)
	role.Put("/update/:id", c.handlerUpdateRoleByID)
	role.Delete("/delete/:id", c.handlerDeleteRoleByID)

	// ----- Book
	book := c.openApi.Group("/books", middleware.JWTProtected(c.conf))
	book.Get("/", c.handlerGetBookPluck)
	book.Get("/pagination", c.handlerBookPagination)
	book.Post("/", c.handlerCreateBook)
	book.Get("/:id", c.handlerGetBookByID)
	book.Put("/:id", c.handlerUpdateBookByID)
	book.Delete("/:id", c.handlerDeleteBookByID)

	// ----- Ping
	c.openApi.Get("/ping", c.handlerping)
	c.openApi.Post("/echo", c.handlerEcho)
}
