package config

import (
	"strconv"
)

type LoggerConfig struct {
	Level  string
	Pretty bool
}

func LoadLoggerConfig() LoggerConfig {
	pretty, _ := strconv.ParseBool(getEnv("LOG_PRETTY", "true"))

	return LoggerConfig{
		Level:  getEnv("LOG_LEVEL", "info"),
		Pretty: pretty,
	}
}
