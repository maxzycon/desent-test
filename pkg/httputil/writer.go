package httputil

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/maxzycon/desent-test/pkg/dto"
	"github.com/maxzycon/desent-test/pkg/errors"
)

func WriteSuccessResponse(e *fiber.Ctx, payload interface{}) error {
	return WriteResponse(e, &dto.ResponseParam{
		Status: http.StatusOK,
		Payload: dto.BaseResponse{
			Data: payload,
		},
	})
}

func WriteErrorResponse(e *fiber.Ctx, er error) error {
	errResp := errors.GetErrorResponse(er)
	return WriteResponse(e, &dto.ResponseParam{
		Status: int(errResp.HTTPCode),
		Payload: dto.BaseResponse{
			Error: &dto.ErrorResponse{
				Code:    errResp.Code,
				Message: er.Error(),
			},
		},
	})
}

func WriteResponse(e *fiber.Ctx, param *dto.ResponseParam) error {
	return e.Status(param.Status).JSON(param.Payload)
}
