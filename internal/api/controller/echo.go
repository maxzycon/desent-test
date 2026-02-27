package controller

import (
	"github.com/gofiber/fiber/v2"
)

func (r *controller) handlerEcho(c *fiber.Ctx) error {
	type TempPy struct {
		Message string `json:"message"`
		Number  int    `json:"number"`
		Nested  struct {
			Key string `json:"key"`
		} `json:"nested"`
	}

	var tmpPy TempPy

	if err := c.BodyParser(&tmpPy); err != nil {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{})
	}

	if tmpPy.Message == "" {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{})
	}

	return c.JSON(tmpPy)
}
