package service

import (
	"net/http"
	"time"

	"github.com/maxzycon/desent-test/internal/api/repository"
	"github.com/maxzycon/desent-test/internal/config"
	"github.com/redis/go-redis/v9"
	"resty.dev/v3"
)

type NewServiceParams struct {
	Conf        *config.Config
	Repository  repository.GlobalRepository
	HTTPClient  *http.Client
	RedisClient *redis.Client
}

type globalservice struct {
	conf        *config.Config
	repository  repository.GlobalRepository
	httpClient  *http.Client
	restyClient *resty.Client
	redisClient *redis.Client
}

func New(params *NewServiceParams) *globalservice {
	return &globalservice{
		conf: params.Conf,
		httpClient: &http.Client{
			Timeout: time.Minute,
		},
		restyClient: resty.New().SetTimeout(1 * time.Minute),
		redisClient: params.RedisClient,
		repository:  params.Repository,
	}
}
