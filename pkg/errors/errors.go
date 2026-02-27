package errors

import (
	"errors"

	"github.com/maxzycon/desent-test/pkg/dto"
)

var (
	ErrBadRequest     = errors.New("bad request")
	ErrInternalServer = errors.New("internal server error")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrForbidden      = errors.New("forbidden")
	ErrNotFound       = errors.New("data not found")
	ErrAlreadyExists  = errors.New("data already exists")

	ErrInvalidUsernameOrPassword      = errors.New("invalid username or password")
	ErrInvalidPassword                = errors.New("invalid password")
	ErrInvalidUsername                = errors.New("invalid username")
	ErrUsernameUsed                   = errors.New("username already used")
	ErrBlockedAccount                 = errors.New("account blocked")
	ErrUnparseableRequestBody         = errors.New("unparseable request body error")
	ErrAuthTokenExpired               = errors.New("auth token expired")
	ErrAccountAlreadyIntegrate        = errors.New("mp account already integrate")
	ErrAlreadyPackedGetDeliveryNumber = errors.New("already packed and get delivery number")
	ErrAlreadyRTS                     = errors.New("already ready to ship")
	ErrNoPermission                   = errors.New("doesn't have permission")
	ErrPasswordValidation             = errors.New("password must be at least 8 characters consists of uppercase, lowercase, and a digit")
	ErrCODNotSupported                = errors.New("COD not supported")

	ErrInvalidRequest     = errors.New("invalid request")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
	ErrUsernameExists     = errors.New("username already exists")
)

var errorMappingV2 = map[string]dto.ErrorResponse{
	ErrBadRequest.Error():             {HTTPCode: 400, Code: 1001, Message: ErrBadRequest.Error()},
	ErrInternalServer.Error():         {HTTPCode: 500, Code: 1002, Message: ErrInternalServer.Error()},
	ErrUnauthorized.Error():           {HTTPCode: 401, Code: 1003, Message: ErrUnauthorized.Error()},
	ErrForbidden.Error():              {HTTPCode: 403, Code: 1004, Message: ErrForbidden.Error()},
	ErrUnparseableRequestBody.Error(): {HTTPCode: 400, Code: 1004, Message: ErrUnparseableRequestBody.Error()},
	ErrNotFound.Error():               {HTTPCode: 404, Code: 1005, Message: ErrNotFound.Error()},
	ErrAlreadyExists.Error():          {HTTPCode: 400, Code: 1006, Message: ErrAlreadyExists.Error()},

	ErrInvalidUsernameOrPassword.Error(): {HTTPCode: 400, Code: 2001, Message: ErrInvalidUsernameOrPassword.Error()},
	ErrInvalidPassword.Error():           {HTTPCode: 400, Code: 2001, Message: ErrInvalidPassword.Error()},
	ErrInvalidUsername.Error():           {HTTPCode: 400, Code: 2001, Message: ErrInvalidUsername.Error()},
	ErrUsernameUsed.Error():              {HTTPCode: 400, Code: 2001, Message: ErrUsernameUsed.Error()},
	ErrBlockedAccount.Error():            {HTTPCode: 400, Code: 2001, Message: ErrBlockedAccount.Error()},
	ErrInvalidRequest.Error():            {HTTPCode: 400, Code: 2001, Message: ErrInvalidRequest.Error()},
	ErrInvalidCredentials.Error():        {HTTPCode: 400, Code: 2001, Message: ErrInvalidCredentials.Error()},
	ErrUserNotFound.Error():              {HTTPCode: 400, Code: 2001, Message: ErrUserNotFound.Error()},
	ErrUsernameExists.Error():            {HTTPCode: 400, Code: 2001, Message: ErrUsernameExists.Error()},
	ErrCODNotSupported.Error():           {HTTPCode: 400, Code: 2001, Message: ErrCODNotSupported.Error()},

	ErrAuthTokenExpired.Error():               {HTTPCode: 403, Code: 2002, Message: ErrAuthTokenExpired.Error()},
	ErrNoPermission.Error():                   {HTTPCode: 400, Code: 2003, Message: ErrNoPermission.Error()},
	ErrPasswordValidation.Error():             {HTTPCode: 400, Code: 2005, Message: ErrPasswordValidation.Error()},
	ErrAccountAlreadyIntegrate.Error():        {HTTPCode: 400, Code: 2006, Message: ErrAccountAlreadyIntegrate.Error()},
	ErrAlreadyPackedGetDeliveryNumber.Error(): {HTTPCode: 400, Code: 2007, Message: ErrAlreadyPackedGetDeliveryNumber.Error()},
	ErrAlreadyRTS.Error():                     {HTTPCode: 400, Code: 2008, Message: ErrAlreadyRTS.Error()},
}

var errorMapping = map[error]dto.ErrorResponse{
	// general errors
	ErrBadRequest:             {HTTPCode: 400, Code: 1001, Message: ErrBadRequest.Error()},
	ErrInternalServer:         {HTTPCode: 500, Code: 1002, Message: ErrInternalServer.Error()},
	ErrUnauthorized:           {HTTPCode: 401, Code: 1003, Message: ErrUnauthorized.Error()},
	ErrForbidden:              {HTTPCode: 403, Code: 1004, Message: ErrForbidden.Error()},
	ErrUnparseableRequestBody: {HTTPCode: 400, Code: 1004, Message: ErrUnparseableRequestBody.Error()},
	ErrNotFound:               {HTTPCode: 404, Code: 1005, Message: ErrNotFound.Error()},
	ErrAlreadyExists:          {HTTPCode: 400, Code: 1006, Message: ErrAlreadyExists.Error()},

	// business logic errors
	ErrInvalidUsernameOrPassword: {HTTPCode: 400, Code: 2001, Message: ErrInvalidUsernameOrPassword.Error()},
	ErrInvalidPassword:           {HTTPCode: 400, Code: 2001, Message: ErrInvalidPassword.Error()},
	ErrInvalidUsername:           {HTTPCode: 400, Code: 2001, Message: ErrInvalidUsername.Error()},
	ErrUsernameUsed:              {HTTPCode: 400, Code: 2001, Message: ErrUsernameUsed.Error()},
	ErrBlockedAccount:            {HTTPCode: 400, Code: 2001, Message: ErrBlockedAccount.Error()},
	ErrInvalidRequest:            {HTTPCode: 400, Code: 2001, Message: ErrInvalidRequest.Error()},
	ErrInvalidCredentials:        {HTTPCode: 400, Code: 2001, Message: ErrInvalidCredentials.Error()},
	ErrUserNotFound:              {HTTPCode: 400, Code: 2001, Message: ErrUserNotFound.Error()},
	ErrUsernameExists:            {HTTPCode: 400, Code: 2001, Message: ErrUsernameExists.Error()},
	ErrCODNotSupported:           {HTTPCode: 400, Code: 2001, Message: ErrCODNotSupported.Error()},

	ErrAuthTokenExpired:               {HTTPCode: 403, Code: 2002, Message: ErrAuthTokenExpired.Error()},
	ErrNoPermission:                   {HTTPCode: 400, Code: 2003, Message: ErrNoPermission.Error()},
	ErrPasswordValidation:             {HTTPCode: 400, Code: 2005, Message: ErrPasswordValidation.Error()},
	ErrAccountAlreadyIntegrate:        {HTTPCode: 400, Code: 2006, Message: ErrAccountAlreadyIntegrate.Error()},
	ErrAlreadyPackedGetDeliveryNumber: {HTTPCode: 400, Code: 2007, Message: ErrAlreadyPackedGetDeliveryNumber.Error()},
	ErrAlreadyRTS:                     {HTTPCode: 400, Code: 2008, Message: ErrAlreadyRTS.Error()},
}

func GetErrorResponse(er error) (errRes dto.ErrorResponse) {
	key := er.Error() // convert to string

	errRes, found := errorMappingV2[key]
	if !found {
		errRes = errorMapping[ErrInternalServer]
	}
	return
}
