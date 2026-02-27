package config

import (
	"os"

	"github.com/kz/discordrus"
	"github.com/sirupsen/logrus"
)

func InitLogger(conf *Config) *logrus.Logger {
	logrus.SetFormatter(&logrus.TextFormatter{})
	logrus.SetOutput(os.Stderr)
	logrus.SetLevel(logrus.TraceLevel)

	opt := &discordrus.Opts{
		Username:           "micro",
		Author:             "bot",                      // Setting this to a non-empty string adds the author text to the message header
		DisableTimestamp:   false,                      // Setting this to true will disable timestamps from appearing in the footer
		TimestampFormat:    "Jan 2 15:04:05.00000 MST", // The timestamp takes this format; if it is unset, it will take logrus' default format
		TimestampLocale:    nil,                        // The timestamp uses this locale; if it is unset, it will use time.Local
		EnableCustomColors: true,                       // If set to true, the below CustomLevelColors will apply
		CustomLevelColors: &discordrus.LevelColors{
			Trace: 3092790,
			Debug: 10170623,
			Info:  3581519,
			Warn:  14327864,
			Error: 13631488,
			Panic: 13631488,
			Fatal: 13631488,
		},
		DisableInlineFields: false, // If set to true, fields will not appear in columns ("inline")
	}

	if conf.AppEnv == "prod" {
		opt.Username = "micro-prod"
	}

	if conf.AppEnv == "dev" {
		opt.Username = "micro-dev"
	}

	return logrus.StandardLogger()
}
