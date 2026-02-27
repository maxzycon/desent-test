package helper

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"

	"github.com/Masterminds/squirrel"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

func MergeQueryToMap(target map[string]string, raw string) {
	if raw == "" {
		return
	}

	values, err := url.ParseQuery(raw)
	if err != nil {
		return
	}

	for k, v := range values {
		if len(v) > 0 {
			target[k] = v[0]
		}
	}
}

func UniqueString(intSlice []string) []string {
	keys := make(map[string]bool)
	var list []string
	for _, entry := range intSlice {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			list = append(list, entry)
		}
	}
	return list
}

func UniqueInt(intSlice []int) []int {
	keys := make(map[int]bool)
	var list []int
	for _, entry := range intSlice {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			list = append(list, entry)
		}
	}
	return list
}

func MapToStringIn[T interface{}](ids []T) string {
	stringSlice := make([]string, len(ids))
	for i, v := range ids {
		stringSlice[i] = fmt.Sprint(v)
	}
	result := strings.Join(stringSlice, ",")
	return result
}

func BasicAuth(username, password string) string {
	auth := username + ":" + password
	return base64.StdEncoding.EncodeToString([]byte(auth))
}

func DeleteRedisKeyWithPattern(rdb *redis.Client, pattern string) error {
	ctx := context.Background()
	iter := rdb.Scan(ctx, 0, pattern, 0).Iterator()

	for iter.Next(ctx) {
		if err := rdb.Del(ctx, iter.Val()).Err(); err != nil {
			return err
		}
	}

	return iter.Err()
}

func OpenQuery(db *gorm.DB, query string, result interface{}) error {
	// println("OpenQuery:", query)
	return db.Raw(query).Scan(result).Error
}

func SelectQuery(db *gorm.DB, query *squirrel.SelectBuilder, result any) (err error) {
	logrus.Warn("SelectQuery: ", query)

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	return db.Raw(sql, args...).Scan(result).Error
}

func ExecQuery(db *gorm.DB, query string) (err error) {
	// println("ExecQuery:", query)
	err = db.Exec(query).Error
	return
}

// cleanQuery removes extra whitespace and newlines from SQL query
func CleanQuery(query string) string {
	var result strings.Builder
	lines := strings.Split(query, "\n")

	for _, line := range lines {
		// Trim whitespace
		line = strings.TrimSpace(line)

		// Skip empty lines
		if line == "" {
			continue
		}

		// Remove SQL comments (-- and #)
		if strings.HasPrefix(line, "--") || strings.HasPrefix(line, "#") {
			continue
		}

		// Remove inline comments
		if idx := strings.Index(line, "--"); idx != -1 {
			line = strings.TrimSpace(line[:idx])
		}
		if idx := strings.Index(line, "#"); idx != -1 {
			line = strings.TrimSpace(line[:idx])
		}

		// Skip if line became empty after removing comment
		if line == "" {
			continue
		}

		// Add line with space separator
		if result.Len() > 0 {
			result.WriteString(" ")
		}
		result.WriteString(line)
	}

	return result.String()
}

func GetIntDefault(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

func GetStringDefault(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func InsertQuery(db *gorm.DB, ssqlInsert squirrel.InsertBuilder) (lastInsertId int64, err error) {
	// insertSQL, insertArgs, err := ssqlInsert.ToSql()
	// if err != nil {
	// 	return 0, err
	// }

	// // Use transaction to ensure atomicity
	// err = db.Transaction(func(tx *gorm.DB) error {
	// 	// Execute insert
	// 	if err := tx.Exec(insertSQL, insertArgs...).Error; err != nil {
	// 		return err
	// 	}

	// 	// Get last insert ID in same transaction
	// 	return tx.Raw("SELECT LAST_INSERT_ID()").Scan(&lastInsertId).Error
	// })

	// if err != nil {
	// 	return 0, err
	// }

	// return

	// ----- THIS WORKS TOO, TRY ABOVE FIRST
	insertSql, insertArgs, err := ssqlInsert.ToSql()
	if err != nil {
		return 0, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return 0, err
	}

	result, err := sqlDB.Exec(insertSql, insertArgs...)
	if err != nil {
		return 0, err
	}

	lastInsertId, err = result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return
}

func InsertQueryBegin(db *gorm.DB, ssqlInsert squirrel.InsertBuilder) (lastInsertId int64, err error) {
	insertSql, insertArgs, err := ssqlInsert.ToSql()
	if err != nil {
		db.Rollback()
		return 0, err
	}

	errInsert := db.Exec(insertSql, insertArgs...).Error
	if errInsert != nil {
		db.Rollback()
		return 0, errInsert
	}

	if err := db.Raw("SELECT LAST_INSERT_ID()").Scan(&lastInsertId).Error; err != nil {
		db.Rollback()
		return 0, err
	}

	return
}

func UpdateQuery(db *gorm.DB, ssqlUpdate squirrel.UpdateBuilder) (err error) {
	updateSQL, updateArgs, err := ssqlUpdate.ToSql()
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	_, err = sqlDB.Exec(updateSQL, updateArgs...)
	if err != nil {
		return err
	}

	return
}

func DeleteQuery(db *gorm.DB, ssqlDelete squirrel.DeleteBuilder) (err error) {
	deleteSql, deleteArgs, err := ssqlDelete.ToSql()
	if err != nil {
		return err
	}

	errDelete := db.Exec(deleteSql, deleteArgs...).Error
	if err != nil {
		return errDelete
	}
	return
}

func FormatCurrency(amount float64) string {
	return fmt.Sprintf("Rp %s", strings.ReplaceAll(fmt.Sprintf("%.0f", amount), ",", "."))
}
