package dto

type ErrorResponse struct {
	HTTPCode int32  `json:"-"`
	Code     int32  `json:"code"`
	Message  string `json:"message"`
}

type ErrorMapping struct {
	Status        int
	ErrorResponse ErrorResponse
}

type BaseResponse struct {
	Data  interface{}    `json:"data"`
	Error *ErrorResponse `json:"error"`
}

type ResponseParam struct {
	Status  int
	Payload BaseResponse
}

type ServeFileResponseParam struct {
	FileLocation   string
	AttachmentName string
}

type StatusPengiriman struct {
	Code        int32  `json:"code"`
	Status      string `json:"status"`
	Description string `json:"description"`
}

type StatusReturn struct {
	StatusCode  int32  `json:"status"`
	Description string `json:"description"`
}

type Role struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type StatusReturnItem struct {
	StatusCode  int32  `json:"status"`
	Description string `json:"description"`
}
