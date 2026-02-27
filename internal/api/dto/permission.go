package dto

import (
	"time"

	"github.com/maxzycon/desent-test/pkg/helper"
)

type PermissionPaginationPayload struct {
	Page   int64  `query:"page"`
	Limit  int64  `query:"limit"`
	Search string `query:"search"`
}

type PermissionPaginatedData struct {
	Id   int64  `json:"id"`
	Name string `json:"name"`
}

type PaginatedResponsePermission struct {
	Data       []*PermissionPaginatedData `json:"list"`
	Pagination *helper.PaginationMeta     `json:"pagination"`
}

type PayloadCreatePermission struct {
	Name string `json:"name"`
}

// ----- User permissions
type UserPermissionPaginationPayload struct {
	Page   int64  `query:"page"`
	Limit  int64  `query:"limit"`
	Search string `query:"search"`
}

type PayloadCreateUserPermission struct {
	UserID       uint    `json:"user_id"`
	PermissionID uint    `json:"permission_id"`
	IsGranted    bool    `json:"is_granted"`
	Reason       *string `json:"reason"`
}

type ResponseUserPermission struct {
	ID             uint      `json:"id"`
	UserID         uint      `json:"user_id"`
	PermissionID   uint      `json:"permission_id"`
	PermissionName string    `json:"permission_name"`
	IsGranted      bool      `json:"is_granted"`
	Reason         *string   `json:"reason"`
	CreatedByID    *uint     `json:"created_by_id"`
	CreatedAt      time.Time `json:"created_at"`
	CreatedBy      string    `json:"created_by"`
	UpdatedByID    *uint     `json:"updated_by_id"`
	UpdatedAt      time.Time `json:"updated_at"`
	UpdatedBy      string    `json:"updated_by"`
}

type PaginatedResponseUserPermission struct {
	Data       []*ResponseUserPermission `json:"list"`
	Pagination *helper.PaginationMeta    `json:"pagination"`
}
