package service

import (
	"context"

	"github.com/maxzycon/desent-test/internal/api/dto"
)

type GlobalServices interface {
	Login(ctx context.Context, req *dto.LoginRequest) (token string, err error)
	GetProfile(ctx context.Context) (*dto.UserResponse, error)
	GenerateTokenLoginGoogle(ctx context.Context, req *dto.GoogleUserCallback) (*dto.LoginResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*dto.LoginResponse, error)
	Register(ctx context.Context, req *dto.RegisterRequest) (*dto.RegisterResponse, error)
	HasPermission(ctx context.Context, userID int64, permission string) (bool, error)
	HasAnyPermission(ctx context.Context, userID int64, permissions []string) (bool, error)

	// ----- Role
	GetRolePluck(ctx context.Context) (resp []*dto.RolePaginatedData, err error)
	RolePagination(ctx context.Context, payload *dto.RolePaginationPayload) (resp *dto.PaginatedResponseRole, err error)
	CreateRole(ctx context.Context, payload *dto.PayloadCreateRole) (err error)
	UpdateRole(ctx context.Context, payload *dto.PayloadCreateRole, id int64) (err error)
	DeleteRole(ctx context.Context, id int64) (err error)
	GetRoleByID(ctx context.Context, id int64) (resp *dto.ResponseRoleByID, err error)

	// ----- Book
	BookPluck(ctx context.Context, author string, limit, page int) (resp []*dto.ResponsePaginatedBookData, err error)
	BookPagination(ctx context.Context, payload *dto.BookPaginationPayload) (resp *dto.ResponsePaginatedBook, err error)
	GetBookByID(ctx context.Context, id int64) (resp *dto.ResponseGetBookByID, err error)
	CreateBook(ctx context.Context, payload *dto.PayloadCreateBook) (id int64, err error)
	UpdateBookByID(ctx context.Context, payload *dto.PayloadCreateBook, id int64) (err error)
	DeleteBookByID(ctx context.Context, id int64) (err error)
}
