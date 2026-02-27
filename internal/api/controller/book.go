package controller

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/maxzycon/desent-test/internal/api/dto"
	"github.com/maxzycon/desent-test/pkg/errors"
	"github.com/maxzycon/desent-test/pkg/httputil"
	"github.com/sirupsen/logrus"
)

type XValidator struct {
	validator *validator.Validate
}

var validate = validator.New()

type ErrorResponse struct {
	Error       bool
	FailedField string
	Tag         string
	Value       interface{}
}

func (v XValidator) Validate(data interface{}) []ErrorResponse {
	validationErrors := []ErrorResponse{}

	errs := validate.Struct(data)
	if errs != nil {
		for _, err := range errs.(validator.ValidationErrors) {
			// In this case data object is actually holding the User struct
			var elem ErrorResponse

			elem.FailedField = err.Field() // Export struct field name
			elem.Tag = err.Tag()           // Export struct tag
			elem.Value = err.Value()       // Export field value
			elem.Error = true

			validationErrors = append(validationErrors, elem)
		}
	}

	return validationErrors
}

func (r *controller) handlerBookPagination(c *fiber.Ctx) (err error) {
	payload := new(dto.BookPaginationPayload)
	err = c.QueryParser(payload)
	if err != nil {
		logrus.Errorf("error query parser %v", err)
		return httputil.WriteErrorResponse(c, err)
	}

	resp, err := r.service.BookPagination(c.Context(), payload)
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	return httputil.WriteSuccessResponse(c, resp)
}

func (r *controller) handlerCreateBook(c *fiber.Ctx) (err error) {
	payload := new(dto.PayloadCreateBook)
	err = c.BodyParser(payload)
	if err != nil {
		logrus.Errorf("error body parser %v", err)
		return httputil.WriteErrorResponse(c, err)
	}

	myValidator := &XValidator{
		validator: validate,
	}

	if errs := myValidator.Validate(payload); len(errs) > 0 && errs[0].Error {
		errMsgs := make([]string, 0)

		for _, err := range errs {
			errMsgs = append(errMsgs, fmt.Sprintf(
				"[%s]: '%v' | Needs to implement '%s'",
				err.FailedField,
				err.Value,
				err.Tag,
			))
		}

		return &fiber.Error{
			Code:    fiber.ErrBadRequest.Code,
			Message: strings.Join(errMsgs, " and "),
		}
	}

	resp, err := r.service.CreateBook(c.Context(), payload)
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(map[string]interface{}{
		"id": resp,
	})
}

func (r *controller) handlerUpdateBookByID(c *fiber.Ctx) (err error) {
	id, err := c.ParamsInt("id")
	if err != nil {
		logrus.Errorf("error params parser aa %v", err)
		return httputil.WriteErrorResponse(c, errors.ErrNotFound)
	}

	payload := new(dto.PayloadCreateBook)
	err = c.BodyParser(payload)
	if err != nil {
		logrus.Errorf("error body parser %v", err)
		return httputil.WriteErrorResponse(c, err)
	}
	myValidator := &XValidator{
		validator: validate,
	}

	if errs := myValidator.Validate(payload); len(errs) > 0 && errs[0].Error {
		errMsgs := make([]string, 0)

		for _, err := range errs {
			errMsgs = append(errMsgs, fmt.Sprintf(
				"[%s]: '%v' | Needs to implement '%s'",
				err.FailedField,
				err.Value,
				err.Tag,
			))
		}

		return &fiber.Error{
			Code:    fiber.ErrBadRequest.Code,
			Message: strings.Join(errMsgs, " and "),
		}
	}

	err = r.service.UpdateBookByID(c.Context(), payload, int64(id))
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	resp, err := r.service.GetBookByID(c.Context(), int64(id))
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	return c.JSON(resp)
}

func (r *controller) handlerDeleteBookByID(c *fiber.Ctx) (err error) {
	id, err := c.ParamsInt("id")
	if err != nil {
		logrus.Errorf("error params parser %v", err)
		return httputil.WriteErrorResponse(c, err)
	}

	err = r.service.DeleteBookByID(c.Context(), int64(id))
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	return c.JSON(map[string]interface{}{
		"message": "success",
	})
}

func (r *controller) handlerGetBookByID(c *fiber.Ctx) (err error) {
	id, err := c.ParamsInt("id")
	if err != nil {
		logrus.Errorf("error params parser %v", err)
		return httputil.WriteErrorResponse(c, errors.ErrNotFound)
	}

	resp, err := r.service.GetBookByID(c.Context(), int64(id))
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	return c.JSON(resp)
}

func (r *controller) handlerGetBookPluck(c *fiber.Ctx) (err error) {
	author := c.Query("author", "")
	limit := c.QueryInt("limit", 0)
	page := c.QueryInt("page", 1)
	resp, err := r.service.BookPluck(c.Context(), author, limit, page)
	if err != nil {
		return httputil.WriteErrorResponse(c, err)
	}

	return c.JSON(resp)
}
