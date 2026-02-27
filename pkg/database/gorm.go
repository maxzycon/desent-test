package database

import (
	"fmt"
	"time"

	"github.com/maxzycon/desent-test/internal/config"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type InitGormDBParams struct {
	Conf *config.MariaDBConfig
}

var dbGorm *gorm.DB

func InitGormDB(params *InitGormDBParams) (dbCon *gorm.DB, err error) {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		params.Conf.Username, params.Conf.Password,
		params.Conf.Address, params.Conf.DBName,
	)

	// Configure GORM
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	// Try to connect to database with retries
	for i := 10; i > 0; i-- {
		dbGorm, err = gorm.Open(mysql.Open(dsn), gormConfig)
		if err == nil {
			break
		}
		logrus.Errorf("[InitGormDB] error init opening db for %s: %+v, retrying in 1 second", dsn, err)
		time.Sleep(1 * time.Second)
	}

	if err != nil {
		logrus.Errorf("[InitGormDB] error init opening db for %s: %+v", dsn, err)
		return
	}

	logrus.Info("[InitGormDB] db gorm init successfully")
	sqlDB, err := dbGorm.DB()
	if err != nil {
		logrus.Errorf("[InitGormDB] error config db for %s: %+v", dsn, err)
		return
	}

	sqlDB.SetMaxIdleConns(2)                   // how many idle connections allowed
	sqlDB.SetMaxOpenConns(10)                  // max total connections (keep small unless high traffic)
	sqlDB.SetConnMaxLifetime(60 * time.Second) // hard timeout for every connection
	sqlDB.SetConnMaxIdleTime(30 * time.Second) // idle timeout (prevents zombies)
	dbCon = dbGorm

	// dbGorm.Migrator().AutoMigrate(
	// 	&models.Book{},
	// 	&models.User{},
	// 	&models.Role{},
	// 	&models.UserRole{},
	// 	&models.RolePermission{},
	// 	&models.Permission{},
	// 	&models.UserPermission{},
	// )

	return dbCon, nil
}

func GetGormDB() *gorm.DB {
	return dbGorm
}
