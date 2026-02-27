package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/maxzycon/desent-test/internal/api/dto"
	"github.com/maxzycon/desent-test/pkg/errors"
	"github.com/maxzycon/desent-test/pkg/httputil"
)

func (ctrl *controller) handlerLogin(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.WriteErrorResponse(c, errors.ErrInvalidRequest)
	}

	token, err := ctrl.service.Login(c.Context(), &req)
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	return c.JSON(map[string]interface{}{
		"token": token,
	})
}

func (ctrl *controller) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.WriteErrorResponse(c, errors.ErrInvalidRequest)
	}

	resp, err := ctrl.service.Register(c.Context(), &req)
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	return httputil.WriteSuccessResponse(c, resp)
}

func (ctrl *controller) handlerRefreshToken(c *fiber.Ctx) error {
	type RefreshTokenRequest struct {
		RefreshToken string `json:"refresh_token"`
	}

	var req RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.WriteErrorResponse(c, errors.ErrInvalidRequest)
	}

	resp, err := ctrl.service.RefreshToken(c.Context(), req.RefreshToken)
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	return httputil.WriteSuccessResponse(c, resp)
}

func (ctrl *controller) handlerProfile(c *fiber.Ctx) error {
	user, err := ctrl.service.GetProfile(c.Context())
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}
	return httputil.WriteSuccessResponse(c, user)
}
