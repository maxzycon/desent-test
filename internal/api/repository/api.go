package repository

import (
	"context"

	"github.com/maxzycon/desent-test/internal/api/dto"
	"github.com/maxzycon/desent-test/internal/api/models"
)

type GlobalRepository interface {
	FindUserByEmail(ctx context.Context, email string) (*dto.WrapperUserResponse, error)
	FindUserByUsername(ctx context.Context, username string) (resp *dto.WrapperUserResponse, err error)
	CheckEmailExists(ctx context.Context, email string) (resp bool, err error)
	CreateUser(ctx context.Context, user *models.User) (err error)
	FindUserByID(ctx context.Context, id int32) (resp *dto.WrapperUserResponse, err error)
}
