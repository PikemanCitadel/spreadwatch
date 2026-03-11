package util

import (
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Logger is global but also wrapped here so we don't pass it everywhere like idiots
var Log zerolog.Logger

func InitLogger(debug bool) {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	
	output := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: "15:04:05",
	}

	level := zerolog.InfoLevel
	if debug {
		level = zerolog.DebugLevel
	}

	// log.Debug().Msg("logger initialized") // temporary noisy

	Log = zerolog.New(output).With().Timestamp().Caller().Logger().Level(level)
	
	// overwrite default global logger too
	log.Logger = Log
}
