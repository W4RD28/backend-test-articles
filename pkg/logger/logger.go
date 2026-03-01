package logger

import (
	"os"
	"strings"

	"backend-test-articles/internal/config"

	"github.com/rs/zerolog"
)

var Logger zerolog.Logger

func Init(cfg config.LoggerConfig) {
	// Parse log level
	level, err := zerolog.ParseLevel(strings.ToLower(cfg.Level))
	if err != nil {
		level = zerolog.InfoLevel
	}

	zerolog.SetGlobalLevel(level)

	output := os.Stderr
	var log zerolog.Logger

	if cfg.Pretty {
		log = zerolog.New(zerolog.ConsoleWriter{Out: output}).With().Timestamp().Logger()
	} else {
		log = zerolog.New(output).With().Timestamp().Logger()
	}

	Logger = log
}

func Info() *zerolog.Event {
	return Logger.Info()
}

func Error() *zerolog.Event {
	return Logger.Error()
}

func Println(msg string) {
	Logger.Debug().Msg(msg)
}
