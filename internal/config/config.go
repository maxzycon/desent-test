package config

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

type Config struct {
	AppName        string
	AppAddress     string
	AppEnv         string
	ConfigType     string
	JWT_SECRET_KEY string

	MariaDBConfig MariaDBConfig
}

var config *Config

func Init() {
	err := godotenv.Load("conf/.env")
	if err != nil {
		logrus.Printf("[Init] error on loading env from file: %+v", err)
	}

	config = &Config{
		AppName:        os.Getenv("APP_NAME"),
		AppAddress:     os.Getenv("APP_ADDRESS"),
		AppEnv:         os.Getenv("ENVIRONMENT"),
		ConfigType:     os.Getenv("CONFIG_TYPE"),
		JWT_SECRET_KEY: os.Getenv("JWT_SECRET_KEY"),

		MariaDBConfig: MariaDBConfig{
			DBName:   os.Getenv("DB_NAME"),
			Address:  os.Getenv("DB_ADDRESS"),
			Username: os.Getenv("DB_USERNAME"),
			Password: os.Getenv("DB_PASSWORD"),
		},
	}
}

func Get() *Config {
	return config
}
