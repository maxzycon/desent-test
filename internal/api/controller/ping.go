package controller

import (
	"github.com/gofiber/fiber/v2"
)

func (r *controller) handlerping(c *fiber.Ctx) (err error) {
	return c.JSON(map[string]any{
		"success": true,
	})
}
