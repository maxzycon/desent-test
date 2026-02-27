package service

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/maxzycon/desent-test/internal/api/dto"
	"github.com/maxzycon/desent-test/internal/api/models"
	"github.com/maxzycon/desent-test/pkg/consts"
	"github.com/maxzycon/desent-test/pkg/database"
	"github.com/maxzycon/desent-test/pkg/helper"
	"github.com/maxzycon/desent-test/pkg/util/timeutil"
	"gorm.io/gorm"
)

// ----- Permission Check middleware
func (s *globalservice) HasPermission(ctx context.Context, userID int64, permission string) (bool, error) {
	user, err := s.repository.FindUserByID(ctx, int32(userID))
	if err != nil {
		return false, err
	}

	for _, r := range user.UserResponse.Permissions {
		if r == permission {
			return true, nil
		}
	}

	return false, nil
}

func (s *globalservice) HasAnyPermission(ctx context.Context, userID int64, permissions []string) (bool, error) {
	user, err := s.repository.FindUserByID(ctx, int32(userID))
	if err != nil {
		return false, err
	}

	for _, r := range user.UserResponse.Permissions {
		for _, permission := range permissions {
			if r == permission {
				return true, nil
			}
		}
	}

	return false, nil
}

func (s *globalservice) PermissionPagination(ctx context.Context, payload *dto.PermissionPaginationPayload) (resp *dto.PaginatedResponsePermission, err error) {
	db := database.GetGormDB()

	// Create a channel to receive the total count
	countChan := make(chan int64)
	errChan := make(chan error)

	cond := squirrel.And{}

	if strings.TrimSpace(payload.Search) != "" {
		cond = append(cond, squirrel.Or{
			squirrel.Like{"a.name": "%" + strings.TrimSpace(payload.Search) + "%"},
		})
	}

	// Start goroutine for counting total records
	go func() {
		var totalRecords int64
		query := squirrel.Select("COUNT(*)").From("permissions as a").Where(cond)
		sql, args, err := query.ToSql()
		if err != nil {
			errChan <- err
			return
		}

		if err := db.Raw(sql, args...).Scan(&totalRecords).Error; err != nil {
			errChan <- err
			return
		}
		countChan <- totalRecords
	}()

	// Build the main query using Squirrel
	query := squirrel.Select(`
			a.id,
			a.name
		`).
		From("permissions as a").
		Where(cond).
		OrderBy("a.id ASC").
		Limit(uint64(payload.Limit)).
		Offset(uint64((payload.Page - 1) * payload.Limit))

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	var permissions []*dto.PermissionPaginatedData = make([]*dto.PermissionPaginatedData, 0)
	if err := db.Raw(sql, args...).Scan(&permissions).Error; err != nil {
		return nil, err
	}

	// Wait for the count result
	var totalRecords int64
	select {
	case totalRecords = <-countChan:
	case err := <-errChan:
		return nil, err
	}

	totalPages := int(math.Ceil(float64(totalRecords) / float64(payload.Limit)))

	// Calculate next and previous pages
	var nextPage, prevPage *int
	if payload.Page < int64(totalPages) {
		next := int(payload.Page) + 1
		nextPage = &next
	}
	if payload.Page > 1 {
		prev := int(payload.Page) - 1
		prevPage = &prev
	}

	return &dto.PaginatedResponsePermission{
		Data: permissions,
		Pagination: &helper.PaginationMeta{
			TotalRecords: int(totalRecords),
			CurrentPage:  int(payload.Page),
			TotalPages:   totalPages,
			NextPage:     nextPage,
			PrevPage:     prevPage,
		},
	}, nil
}

func (s *globalservice) CreatePermission(ctx context.Context, payload *dto.PayloadCreatePermission) (err error) {
	db := database.GetGormDB()

	entity := models.Permission{
		Name: payload.Name,
	}

	if err := db.Create(&entity).Error; err != nil {
		return err
	}

	return nil
}

func (s *globalservice) UpdatePermission(ctx context.Context, payload *dto.PayloadCreatePermission, id int64) (err error) {
	db := database.GetGormDB()

	entity := models.Permission{}

	if err := db.First(&entity, id).Error; err != nil {
		return err
	}

	entity.Name = payload.Name

	if err := db.Save(&entity).Error; err != nil {
		return err
	}

	return nil
}

func (s *globalservice) DeletePermission(ctx context.Context, id int64) (err error) {
	db := database.GetGormDB()

	return db.Transaction(func(tx *gorm.DB) error {
		// Find the permission first
		entity := models.Permission{}
		if err := tx.Preload("Roles").First(&entity, id).Error; err != nil {
			return err
		}

		// Clear all role associations first
		if err := tx.Model(&entity).Association("Roles").Clear(); err != nil {
			return err
		}

		// Delete the permission
		if err := tx.Delete(&entity).Error; err != nil {
			return err
		}

		return nil
	})
}

func (s *globalservice) GetPermissionById(ctx context.Context, id int64) (resp *dto.PermissionPaginatedData, err error) {
	db := database.GetGormDB()

	entity := models.Permission{}

	if err := db.First(&entity, id).Error; err != nil {
		return nil, err
	}

	return &dto.PermissionPaginatedData{
		Id:   int64(entity.ID),
		Name: entity.Name,
	}, nil
}

func (s *globalservice) GetPermissionPluck(ctx context.Context) (resp []*dto.PermissionPaginatedData, err error) {
	db := database.GetGormDB()
	var permissions []*dto.PermissionPaginatedData = make([]*dto.PermissionPaginatedData, 0)
	if err := db.Raw("SELECT id, name FROM permissions").Scan(&permissions).Error; err != nil {
		return nil, err
	}

	return permissions, nil
}

// ----- User permissions

func (s *globalservice) UserPermissionPagination(ctx context.Context, payload *dto.UserPermissionPaginationPayload) (resp *dto.PaginatedResponseUserPermission, err error) {
	db := database.GetGormDB()

	// Create a channel to receive the total count
	countChan := make(chan int64)
	errChan := make(chan error)

	cond := squirrel.And{
		squirrel.Eq{"a.deleted_at": nil},
	}

	if strings.TrimSpace(payload.Search) != "" {
		cond = append(cond, squirrel.Or{
			squirrel.Like{"u.username": "%" + strings.TrimSpace(payload.Search) + "%"},
			squirrel.Eq{"a.user_id": payload.Search},
		})
	}

	// Start goroutine for counting total records
	go func() {
		var totalRecords int64
		query := squirrel.Select("COUNT(*)").
			From("user_permissions as a").
			Join("users as u ON a.user_id = u.id").
			Join("permissions as p ON a.permission_id = p.id").
			Join("users as u2 ON a.created_by_id = u2.id").
			Join("users as u3 ON a.updated_by_id = u3.id").
			Where(cond)
		sql, args, err := query.ToSql()
		if err != nil {
			errChan <- err
			return
		}

		if err := db.Raw(sql, args...).Scan(&totalRecords).Error; err != nil {
			errChan <- err
			return
		}
		countChan <- totalRecords
	}()

	// Build the main query using Squirrel
	query := squirrel.Select(`
			a.id,
			u.id as user_id,
			u.username as user_name,
			a.permission_id,
			p.name as permission_name,
			a.is_granted,
			a.reason,
			a.created_at,
			a.updated_at,
			a.created_by_id,
			a.updated_by_id,
			u2.username as created_by,
			u3.username as updated_by
		`).
		From("user_permissions as a").
		Join("users as u ON a.user_id = u.id").
		Join("permissions as p ON a.permission_id = p.id").
		Join("users as u2 ON a.created_by_id = u2.id").
		Join("users as u3 ON a.updated_by_id = u3.id").
		Where(cond).
		OrderBy("a.id DESC").
		Limit(uint64(payload.Limit)).
		Offset(uint64((payload.Page - 1) * payload.Limit))

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	var permissions []*dto.ResponseUserPermission = make([]*dto.ResponseUserPermission, 0)
	if err := db.Raw(sql, args...).Scan(&permissions).Error; err != nil {
		return nil, err
	}

	// Wait for the count result
	var totalRecords int64
	select {
	case totalRecords = <-countChan:
	case err := <-errChan:
		return nil, err
	}

	totalPages := int(math.Ceil(float64(totalRecords) / float64(payload.Limit)))

	// Calculate next and previous pages
	var nextPage, prevPage *int
	if payload.Page < int64(totalPages) {
		next := int(payload.Page) + 1
		nextPage = &next
	}
	if payload.Page > 1 {
		prev := int(payload.Page) - 1
		prevPage = &prev
	}

	return &dto.PaginatedResponseUserPermission{
		Data: permissions,
		Pagination: &helper.PaginationMeta{
			TotalRecords: int(totalRecords),
			CurrentPage:  int(payload.Page),
			TotalPages:   totalPages,
			NextPage:     nextPage,
			PrevPage:     prevPage,
		},
	}, nil
}

func (s *globalservice) GetUserPermissionById(ctx context.Context, id int64) (resp *dto.ResponseUserPermission, err error) {
	db := database.GetGormDB()

	entity := models.UserPermission{}

	if err := db.Preload("User").Preload("Permission").Preload("CreatedBy").Preload("UpdatedBy").First(&entity, id).Error; err != nil {
		return nil, err
	}

	return &dto.ResponseUserPermission{
		ID:             entity.ID,
		CreatedByID:    entity.CreatedByID,
		CreatedBy:      entity.CreatedBy.Email,
		UpdatedByID:    entity.UpdatedByID,
		UpdatedBy:      entity.UpdatedBy.Email,
		UserID:         entity.UserID,
		PermissionID:   entity.PermissionID,
		PermissionName: entity.Permission.Name,
		IsGranted:      entity.IsGranted,
		Reason:         entity.Reason,
		CreatedAt:      entity.CreatedAt,
		UpdatedAt:      entity.UpdatedAt,
	}, nil
}

func (s *globalservice) CreateUserPermission(ctx context.Context, payload *dto.PayloadCreateUserPermission) (err error) {
	db := database.GetGormDB()

	user, err := s.GetUserFromToken(ctx)
	if err != nil {
		return err
	}

	entity := models.UserPermission{
		CreatedByID:  &user.ID,
		UserID:       payload.UserID,
		PermissionID: payload.PermissionID,
		IsGranted:    payload.IsGranted,
		Reason:       payload.Reason,
	}

	if err := db.Create(&entity).Error; err != nil {
		return err
	}

	if s.conf.AppEnv == consts.APP_ENV_PROD {
		rdb := database.GetRdb()
		key := fmt.Sprintf("user:%d", payload.UserID)
		rdb.Del(ctx, key)
	}

	return nil
}

func (s *globalservice) UpdateUserPermission(ctx context.Context, payload *dto.PayloadCreateUserPermission, id int64) (err error) {
	db := database.GetGormDB()

	user, err := s.GetUserFromToken(ctx)
	if err != nil {
		return err
	}

	entity := models.UserPermission{}

	if err := db.First(&entity, id).Error; err != nil {
		return err
	}

	sql, args, err := squirrel.Update("user_permissions").
		Set("user_id", payload.UserID).
		Set("permission_id", payload.PermissionID).
		Set("is_granted", payload.IsGranted).
		Set("reason", payload.Reason).
		Set("updated_by_id", user.ID).
		Set("updated_at", timeutil.ConvertLocalTime(time.Now())).
		Where("id = ?", id).ToSql()
	if err != nil {
		return err
	}

	if err := db.Exec(sql, args...).Error; err != nil {
		return err
	}

	if s.conf.AppEnv == consts.APP_ENV_PROD {
		rdb := database.GetRdb()
		key := fmt.Sprintf("user:%d", payload.UserID)
		rdb.Del(ctx, key)
	}

	return nil
}

func (s *globalservice) DeleteUserPermission(ctx context.Context, id int64) (err error) {
	db := database.GetGormDB()

	user, err := s.GetUserFromToken(ctx)
	if err != nil {
		return err
	}

	return db.Transaction(func(tx *gorm.DB) error {
		// Find the permission first
		entity := models.UserPermission{}
		if err := tx.First(&entity, id).Error; err != nil {
			return err
		}

		entity.DeletedByID = &user.ID

		if err := tx.Save(&entity).Error; err != nil {
			return err
		}

		// Delete the permission
		if err := tx.Delete(&entity).Error; err != nil {
			return err
		}

		if s.conf.AppEnv == consts.APP_ENV_PROD {
			rdb := database.GetRdb()
			key := fmt.Sprintf("user:%d", entity.UserID)
			rdb.Del(ctx, key)
		}

		return nil
	})
}
