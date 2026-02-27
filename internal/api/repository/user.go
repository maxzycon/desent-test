package repository

import (
	"context"
	"fmt"

	"github.com/maxzycon/desent-test/internal/api/dto"
	"github.com/maxzycon/desent-test/internal/api/models"
	"github.com/maxzycon/desent-test/pkg/errors"
	"github.com/maxzycon/desent-test/pkg/helper"
)

func (r *globalRepository) FindUserByUsername(ctx context.Context, username string) (*dto.WrapperUserResponse, error) {
	var user models.User
	result := r.dbg.
		Preload("UserRoles").
		Preload("UserRoles.Role").
		WithContext(ctx).Where("username = ?", username).First(&user)
	if result.Error != nil {
		return nil, errors.ErrUserNotFound
	}

	if len(user.UserRoles) == 0 {
		return nil, fmt.Errorf("user role not found")
	}

	var role string = user.UserRoles[0].Role.Name

	permissions, err := helper.GetUserPermissions(ctx, int64(user.ID))
	if err != nil {
		return nil, err
	}

	userCache := dto.WrapperUserResponse{
		User: &user,
		UserResponse: &dto.UserResponse{
			ID:          int64(user.ID),
			Email:       user.Email,
			Name:        user.Name,
			Role:        role,
			Permissions: permissions,
		},
	}

	return &userCache, nil
}

func (r *globalRepository) FindUserByEmail(ctx context.Context, email string) (*dto.WrapperUserResponse, error) {
	var user models.User
	result := r.dbg.
		Preload("UserRoles").
		Preload("UserRoles.Role").
		WithContext(ctx).Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, errors.ErrUserNotFound
	}

	if len(user.UserRoles) == 0 {
		return nil, fmt.Errorf("user role not found")
	}

	var role string = user.UserRoles[0].Role.Name

	permissions, err := helper.GetUserPermissions(ctx, int64(user.ID))
	if err != nil {
		return nil, err
	}

	userCache := dto.WrapperUserResponse{
		User: &user,
		UserResponse: &dto.UserResponse{
			ID:          int64(user.ID),
			Email:       user.Email,
			Name:        user.Name,
			Role:        role,
			Permissions: permissions,
		},
	}

	return &userCache, nil
}

func (r *globalRepository) CheckEmailExists(ctx context.Context, email string) (bool, error) {
	var count int64
	result := r.dbg.WithContext(ctx).Model(&models.User{}).Where("email = ?", email).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	return count > 0, nil
}

func (r *globalRepository) CreateUser(ctx context.Context, user *models.User) error {
	result := r.dbg.WithContext(ctx).Create(user)
	return result.Error
}

func (r *globalRepository) FindUserByID(ctx context.Context, id int32) (*dto.WrapperUserResponse, error) {
	var user models.User
	result := r.dbg.Preload("UserRoles").Preload("UserRoles.Role").WithContext(ctx).First(&user, id)
	if result.Error != nil {
		return nil, errors.ErrUserNotFound
	}

	if len(user.UserRoles) == 0 {
		return nil, fmt.Errorf("user role not found")
	}

	role := user.UserRoles[0].Role.Name

	permissions, err := helper.GetUserPermissions(ctx, int64(user.ID))
	if err != nil {
		return nil, err
	}

	userCache := dto.WrapperUserResponse{
		User: &user,
		UserResponse: &dto.UserResponse{
			ID:          int64(user.ID),
			Email:       user.Email,
			Name:        user.Name,
			Role:        role,
			Permissions: permissions,
		},
	}

	return &userCache, nil
}
