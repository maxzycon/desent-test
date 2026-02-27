package database

import (
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/maxzycon/desent-test/internal/config"
	"github.com/sirupsen/logrus"
)

type InitMariaDBParams struct {
	Conf *config.MariaDBConfig
}

var db *sqlx.DB

func InitMariaDB(params *InitMariaDBParams) (dbc *sqlx.DB, err error) {
	dataSource := fmt.Sprintf(
		"%s:%s@tcp(%s)/%s?parseTime=true&loc=Local",
		params.Conf.Username, params.Conf.Password,
		params.Conf.Address, params.Conf.DBName,
	)

	for i := 10; i > 0; i-- {
		db, err = sqlx.Open("mysql", dataSource)
		if err == nil {
			break
		}
		logrus.Errorf("[Init] error init opening db for %s: %+v, retrying in 1 second", dataSource, err)
		time.Sleep(1 * time.Second)
	}

	if err != nil {
		return
	}

	for i := 10; i > 0; i-- {
		err = db.Ping()
		if err == nil {
			break
		}
		logrus.Errorf("[Init] error ping db for %s: %+v, retrying in 1 second", dataSource, err)
		time.Sleep(1 * time.Second)
	}

	if err != nil {
		return
	}

	logrus.Info("[Init] db init successfully")
	return db, nil
}

func GetDB() *sqlx.DB {
	return db
}
