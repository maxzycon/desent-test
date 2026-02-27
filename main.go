package main

import (
	"github.com/maxzycon/desent-test/cmd"
	"github.com/maxzycon/desent-test/internal/config"
	"github.com/sirupsen/logrus"
)

func main() {
	config.Init()
	conf := config.Get()
	config.InitLogger(conf)

	logrus.Info("[Init] env set successfully")
	cmd.InitWebservice(&cmd.InitWebserviceParam{Conf: conf})
}
