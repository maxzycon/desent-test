package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/maxzycon/desent-test/internal/api/dto"
	"github.com/maxzycon/desent-test/pkg/consts"
	"github.com/maxzycon/desent-test/pkg/httputil"
	"github.com/sirupsen/logrus"
)

func (r *controller) handlerRolePagination(c *fiber.Ctx) (err error) {
	payload := new(dto.RolePaginationPayload)
	err = c.QueryParser(payload)
	if err != nil {
		logrus.Errorf("error query parser %v", err)
		return httputil.WriteErrorResponse(c, err)
	}

	resp, err := r.service.RolePagination(c.Context(), payload)
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	return httputil.WriteSuccessResponse(c, resp)
}

func (r *controller) handlerCreateRole(c *fiber.Ctx) (err error) {
	payload := new(dto.PayloadCreateRole)
	err = c.BodyParser(payload)
	if err != nil {
		logrus.Errorf("error body parser %v", err)
		return httputil.WriteErrorResponse(c, err)
	}

	err = r.service.CreateRole(c.Context(), payload)
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	return httputil.WriteSuccessResponse(c, consts.OK)
}

func (r *controller) handlerUpdateRoleByID(c *fiber.Ctx) (err error) {
	id, err := c.ParamsInt("id")
	if err != nil {
		logrus.Errorf("error params parser %v", err)
		return httputil.WriteErrorResponse(c, err)
	}

	payload := new(dto.PayloadCreateRole)
	err = c.BodyParser(payload)
	if err != nil {
		logrus.Errorf("error body parser %v", err)
		return httputil.WriteErrorResponse(c, err)
	}

	err = r.service.UpdateRole(c.Context(), payload, int64(id))
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	return httputil.WriteSuccessResponse(c, consts.OK)
}

func (r *controller) handlerDeleteRoleByID(c *fiber.Ctx) (err error) {
	id, err := c.ParamsInt("id")
	if err != nil {
		logrus.Errorf("error params parser %v", err)
		return httputil.WriteErrorResponse(c, err)
	}

	err = r.service.DeleteRole(c.Context(), int64(id))
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	return httputil.WriteSuccessResponse(c, consts.OK)
}

func (r *controller) handlerGetRoleByID(c *fiber.Ctx) (err error) {
	id, err := c.ParamsInt("id")
	if err != nil {
		logrus.Errorf("error params parser %v", err)
		return httputil.WriteErrorResponse(c, err)
	}

	resp, err := r.service.GetRoleByID(c.Context(), int64(id))
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	return httputil.WriteSuccessResponse(c, resp)
}

func (r *controller) handlerGetRolePluck(c *fiber.Ctx) (err error) {
	resp, err := r.service.GetRolePluck(c.Context())
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	return httputil.WriteSuccessResponse(c, resp)
}
