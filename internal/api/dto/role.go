package dto

import "github.com/maxzycon/desent-test/pkg/helper"

type RolePaginationPayload struct {
	Page   int64  `json:"page"`
	Limit  int64  `json:"limit"`
	Search string `json:"search"`
}

type RolePaginatedData struct {
	Id          int64  `json:"id"`
	Name        string `json:"name"`
	Permissions string `json:"permissions"`
}

type ResponseRoleByID struct {
	Id          int64  `json:"id"`
	Name        string `json:"name"`
	Permissions string `json:"permissions"`
	// DetailsPermissions []*PermissionPaginatedData `json:"details_permissions" gorm:"-"`
}

type PaginatedResponseRole struct {
	Data       []*RolePaginatedData   `json:"list"`
	Pagination *helper.PaginationMeta `json:"pagination"`
}

type PayloadCreateRole struct {
	Name        string  `json:"name"`
	Permissions []int64 `json:"permissions"`
}
