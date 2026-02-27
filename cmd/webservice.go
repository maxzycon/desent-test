package cmd

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/monitor"
	"github.com/gofiber/fiber/v2/middleware/pprof"
	"github.com/maxzycon/desent-test/internal/config"
	"github.com/sirupsen/logrus"

	controller "github.com/maxzycon/desent-test/internal/api/controller"
	"github.com/maxzycon/desent-test/internal/api/repository"
	service "github.com/maxzycon/desent-test/internal/api/service"

	"github.com/goccy/go-json"
	"github.com/maxzycon/desent-test/internal/api/middleware"
	"github.com/maxzycon/desent-test/pkg/database"
)

var protectedURLs = []*regexp.Regexp{
	regexp.MustCompile("(/api/v1/)\\w+"),
}

type InitWebserviceParam struct {
	Conf *config.Config
}

func authFilter(c *fiber.Ctx) bool {
	originalURL := strings.ToLower(c.OriginalURL())

	for _, pattern := range protectedURLs {
		if pattern.MatchString(originalURL) {
			return false
		}
	}
	return true
}

func InitWebservice(params *InitWebserviceParam) {
	app := fiber.New(fiber.Config{
		ProxyHeader: fiber.HeaderXForwardedFor,
		JSONEncoder: json.Marshal,
		JSONDecoder: json.Unmarshal,
	})
	app.Use(pprof.New())

	api := app
	v1 := api.Group("/v1")

	openApi := api

	// ----- MYSQL Config
	_, err := database.InitGormDB(&database.InitGormDBParams{
		Conf: &params.Conf.MariaDBConfig,
	})

	database.InitMariaDB(&database.InitMariaDBParams{
		Conf: &params.Conf.MariaDBConfig,
	})

	if err != nil {
		logrus.Fatalf("[InitWebService] fatal error on init db: %+v", err)
	}

	repository := repository.New(&repository.NewRepositoryParams{Conf: params.Conf, Dbg: database.GetGormDB(), DB: database.GetDB()})
	service := service.New(&service.NewServiceParams{Conf: params.Conf, RedisClient: database.GetRdb(), Repository: repository})
	rbac := middleware.NewRBACMiddleware(service)

	controller := controller.New(&controller.ControllerParams{
		V1:        v1,
		Rbac:      rbac,
		Conf:      params.Conf,
		OpenApiV1: openApi,
		Service:   service,
	})

	controller.Init()
	app.Get("/metrics", monitor.New())

	logrus.Infof("[Init] api running at port %s", strings.Split(params.Conf.AppAddress, ":")[1])
	app.Listen(fmt.Sprintf(":%s", strings.Split(params.Conf.AppAddress, ":")[1]))
}
