package service

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/maxzycon/desent-test/internal/api/dto"
	"github.com/maxzycon/desent-test/internal/api/models"
	"github.com/maxzycon/desent-test/pkg/database"
	"github.com/maxzycon/desent-test/pkg/errors"
	"github.com/maxzycon/desent-test/pkg/helper"
	"github.com/maxzycon/desent-test/pkg/util/timeutil"
	"gorm.io/gorm"
)

func (s *globalservice) BookPluck(ctx context.Context, author string, limit, page int) (resp []*dto.ResponsePaginatedBookData, err error) {
	db := database.GetGormDB()

	cond := squirrel.And{
		squirrel.Eq{"a.deleted_at": nil},
	}

	t := squirrel.
		Select(`
                a.id,
                a.uuid, 
                a.title, 
                a.author,
                a.year,
                a.created_at, 
                a.updated_at 
            `).
		From("books as a").
		Where(cond).
		OrderBy("a.id DESC")

	if limit > 0 {
		t = t.Limit(uint64(limit))
	}

	if page > 1 {
		t = t.Offset(uint64((page - 1) * limit))
	}

	if author != "" {
		t = t.Where(squirrel.Eq{"a.author": author})
	}

	sql, args, err := t.ToSql()
	if err != nil {
		return nil, err
	}

	resp = make([]*dto.ResponsePaginatedBookData, 0)
	if err := db.Raw(sql, args...).Scan(&resp).Error; err != nil {
		return nil, err
	}

	return
}

func (s *globalservice) BookPagination(ctx context.Context, payload *dto.BookPaginationPayload) (resp *dto.ResponsePaginatedBook, err error) {
	db := database.GetGormDB()

	// Create a channel to receive the total count
	countChan := make(chan int64)
	errChan := make(chan error)

	cond := squirrel.And{
		squirrel.Eq{"a.deleted_at": nil},
	}

	if strings.TrimSpace(payload.Search) != "" {
		cond = append(cond, squirrel.Or{
			squirrel.Like{"a.title": "%" + strings.TrimSpace(payload.Search) + "%"},
		})
	}

	// Start goroutine for counting total records
	go func() {
		var totalRecords int64
		query := squirrel.
			Select("COUNT(*)").
			From("books as a").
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
	query := squirrel.
		Select(`
                a.id,
                a.uuid, 
                a.title, 
                a.author,
                a.year,
                a.created_at, 
                a.updated_at 
            `).
		From("books as a").
		Where(cond).
		OrderBy("a.id DESC").
		Limit(uint64(payload.Limit)).
		Offset(uint64((payload.Page - 1) * payload.Limit))

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	data := make([]dto.ResponsePaginatedBookData, 0)
	if err := db.Raw(sql, args...).Scan(&data).Error; err != nil {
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

	return &dto.ResponsePaginatedBook{
		Data: data,
		Pagination: helper.PaginationMeta{
			TotalRecords: int(totalRecords),
			CurrentPage:  int(payload.Page),
			TotalPages:   totalPages,
			NextPage:     nextPage,
			PrevPage:     prevPage,
		},
	}, nil
}

func (s *globalservice) GetBookByID(ctx context.Context, id int64) (resp *dto.ResponseGetBookByID, err error) {
	cond := squirrel.And{
		squirrel.Eq{"a.deleted_at": nil, "a.id": id},
	}

	sql, args, err := squirrel.
		Select(`
                a.id,
                a.uuid, 
                a.title, 
                a.author,
                a.year,
                a.created_at, 
                a.updated_at 
            `).
		From("books as a").
		Where(cond).
		ToSql()
	if err != nil {
		return
	}

	db := database.GetGormDB()

	if err = db.Raw(sql, args...).Scan(&resp).Error; err != nil {
		return
	}

	if resp == nil {
		return nil, errors.ErrNotFound
	}

	return
}

func (s *globalservice) CreateBook(ctx context.Context, payload *dto.PayloadCreateBook) (id int64, err error) {
	db := database.GetGormDB()
	entity := models.Book{
		Title:  payload.Title,
		Author: payload.Author,
		Year:   payload.Year,
	}
	if err = db.Create(&entity).Error; err != nil {
		return 0, err
	}

	return int64(entity.ID), nil
}

func (s *globalservice) UpdateBookByID(ctx context.Context, payload *dto.PayloadCreateBook, id int64) (err error) {
	db := database.GetGormDB()

	return db.Transaction(func(tx *gorm.DB) error {
		// Update minimal shipping cost
		if err := tx.Model(&models.Book{}).
			Where("id = ?", id).
			Update("title", payload.Title).
			Update("author", payload.Author).
			Update("year", payload.Year).
			Update("updated_at", timeutil.ConvertLocalTime(time.Now())).Error; err != nil {
			return err
		}
		return nil
	})
}

func (s *globalservice) DeleteBookByID(ctx context.Context, id int64) (err error) {
	db := database.GetGormDB()

	return db.Transaction(func(tx *gorm.DB) error {
		// Find the permission first
		entity := models.Book{}
		if err := tx.First(&entity, id).Error; err != nil {
			return err
		}

		if err := tx.Save(&entity).Error; err != nil {
			return err
		}

		// Delete the permission
		if err := tx.Delete(&entity).Error; err != nil {
			return err
		}

		return nil
	})
}
