package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/Masterminds/squirrel"
	"github.com/maxzycon/desent-test/internal/api/dto"
	"github.com/maxzycon/desent-test/internal/api/models"
	"github.com/maxzycon/desent-test/pkg/database"
	"github.com/maxzycon/desent-test/pkg/helper"
	"gorm.io/gorm"
)

func (s *globalservice) RolePagination(ctx context.Context, payload *dto.RolePaginationPayload) (resp *dto.PaginatedResponseRole, err error) {
	db := database.GetGormDB()

	// Create a channel to receive the total count
	countChan := make(chan int64)
	errChan := make(chan error)

	cond := squirrel.And{}

	if strings.TrimSpace(payload.Search) != "" {
		cond = append(cond, squirrel.Or{
			squirrel.Like{"r.name": "%" + strings.TrimSpace(payload.Search) + "%"},
		})
	}

	// Start goroutine for counting total records
	go func() {
		var totalRecords int64
		query := squirrel.Select("COUNT(*)").From("roles as r").Where(cond)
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
			r.id,
			r.name,
			COALESCE(GROUP_CONCAT(p.name SEPARATOR ', '), '-') as permissions
		`).
		From("roles as r").
		LeftJoin("role_permission rp ON r.id = rp.role_id").
		LeftJoin("permissions p ON rp.permission_id = p.id").
		GroupBy("r.id, r.name").
		Where(cond).
		OrderBy("r.id ASC").
		Limit(uint64(payload.Limit)).
		Offset(uint64((payload.Page - 1) * payload.Limit))

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	var Roles []*dto.RolePaginatedData = make([]*dto.RolePaginatedData, 0)
	if err := db.Raw(sql, args...).Scan(&Roles).Error; err != nil {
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

	return &dto.PaginatedResponseRole{
		Data: Roles,
		Pagination: &helper.PaginationMeta{
			TotalRecords: int(totalRecords),
			CurrentPage:  int(payload.Page),
			TotalPages:   totalPages,
			NextPage:     nextPage,
			PrevPage:     prevPage,
		},
	}, nil
}

func (s *globalservice) CreateRole(ctx context.Context, payload *dto.PayloadCreateRole) (err error) {
	db := database.GetGormDB()

	entity := models.Role{
		Name: payload.Name,
	}

	var permissions []models.Permission
	if err = db.Where("id IN ?", payload.Permissions).Find(&permissions).Error; err != nil {
		return err
	}

	entity.Permissions = permissions

	if err := db.Create(&entity).Error; err != nil {
		return err
	}

	return nil
}

func (s *globalservice) UpdateRole(ctx context.Context, payload *dto.PayloadCreateRole, id int64) (err error) {
	db := database.GetGormDB()

	return db.Transaction(func(tx *gorm.DB) error {
		// Update role name
		if err := tx.Model(&models.Role{}).Where("id = ?", id).Update("name", payload.Name).Error; err != nil {
			return err
		}

		// Validate permissions exist
		var count int64
		if err := tx.Model(&models.Permission{}).Where("id IN ?", payload.Permissions).Count(&count).Error; err != nil {
			return err
		}

		if int(count) != len(payload.Permissions) {
			return errors.New("some permissions not found")
		}

		// Delete old associations
		if err := tx.Exec("DELETE FROM role_permission WHERE role_id = ?", id).Error; err != nil {
			return err
		}

		// Insert new associations (bulk insert)
		if len(payload.Permissions) > 0 {
			values := make([]string, 0, len(payload.Permissions))
			args := make([]interface{}, 0, len(payload.Permissions)*2)

			for _, permID := range payload.Permissions {
				values = append(values, "(?, ?)")
				args = append(args, id, permID)
			}

			query := fmt.Sprintf("INSERT INTO role_permission (role_id, permission_id) VALUES %s",
				strings.Join(values, ", "))

			if err := tx.Exec(query, args...).Error; err != nil {
				return err
			}
		}

		// ----- Clear cache when role updated
		var usersIDs []int64
		if err := tx.Raw("SELECT users.id FROM users LEFT JOIN user_roles as ur ON ur.user_id = users.id WHERE ur.role_id = ?", id).Scan(&usersIDs).Error; err != nil {
			return err
		}

		rdb := database.GetRdb()
		for _, v := range usersIDs {
			key := fmt.Sprintf("user_%s:%d", s.conf.AppEnv, v)
			rdb.Del(ctx, key)
		}

		return nil
	})
}

func (s *globalservice) DeleteRole(ctx context.Context, id int64) (err error) {
	db := database.GetGormDB()

	return db.Transaction(func(tx *gorm.DB) error {
		// Find the role first to ensure it exists
		entity := models.Role{}
		if err := tx.First(&entity, id).Error; err != nil {
			return err
		}

		// Clear all permission associations first
		if err := tx.Model(&entity).Association("Permissions").Clear(); err != nil {
			return err
		}

		// Delete the role
		if err := tx.Delete(&entity).Error; err != nil {
			return err
		}

		return nil
	})
}

func (s *globalservice) GetRoleByID(ctx context.Context, id int64) (resp *dto.ResponseRoleByID, err error) {
	db := database.GetGormDB()
	query := `
		SELECT 
			r.id,
			r.name,
			COALESCE(GROUP_CONCAT(p.name SEPARATOR ', '),'-') as permissions
		FROM roles r
		LEFT JOIN role_permission rp ON r.id = rp.role_id
		LEFT JOIN permissions p ON rp.permission_id = p.id
		WHERE r.id = ?
		GROUP BY r.id, r.name
		ORDER BY r.id
	`
	if err := db.Raw(query, id).Scan(&resp).Error; err != nil {
		return nil, err
	}

	// resp.DetailsPermissions = make([]*dto.PermissionPaginatedData, 0)
	//
	// permissions, args, err := squirrel.
	// 	Select("a.permission_id as id, b.name").
	// 	From("role_permission as a").
	// 	LeftJoin("permissions as b ON a.permission_id = b.id").
	// 	Where("a.role_id = ?", id).
	// 	GroupBy("a.permission_id").
	// 	ToSql()
	// if err != nil {
	// 	return nil, err
	// }
	//
	// if err := db.Raw(permissions, args...).Scan(&resp.DetailsPermissions).Error; err != nil {
	// 	return nil, err
	// }

	return
}

func (s *globalservice) GetRolePluck(ctx context.Context) (resp []*dto.RolePaginatedData, err error) {
	db := database.GetGormDB()
	var Roles []*dto.RolePaginatedData = make([]*dto.RolePaginatedData, 0)

	query := `
		SELECT 
			r.id,
			r.name,
			COALESCE(GROUP_CONCAT(p.name SEPARATOR ', '),'-') as permissions
		FROM roles r
		LEFT JOIN role_permission rp ON r.id = rp.role_id
		LEFT JOIN permissions p ON rp.permission_id = p.id
		GROUP BY r.id, r.name
		ORDER BY r.id
	`

	if err := db.Raw(query).Scan(&Roles).Error; err != nil {
		return nil, err
	}
	return Roles, nil
}
