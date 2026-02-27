package repository

import (
	"github.com/jmoiron/sqlx"
	"github.com/maxzycon/desent-test/internal/config"
	"gorm.io/gorm"
)

type NewRepositoryParams struct {
	Conf *config.Config
	Dbg  *gorm.DB
	DB   *sqlx.DB
}

type globalRepository struct {
	conf *config.Config
	dbg  *gorm.DB
	db   *sqlx.DB
}

func New(params *NewRepositoryParams) *globalRepository {
	return &globalRepository{
		conf: params.Conf,
		dbg:  params.Dbg,
		db:   params.DB,
	}
}
