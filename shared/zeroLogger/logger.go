package zeroLogger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
	"gopkg.in/natefinch/lumberjack.v2"
)

const (
	defaultEnvProd  = "prod"
	defaultEnvLocal = "local"
	defaultLevel    = "INFO"
	defaultFilePath = "log/component.log"
)

// Options структура с параметрами для zerolog.
type LoggerOption struct {
	env      string // Указывает куда записывать логи. Если "prod", то записывает в файл. Если "local", то записывает в консоль.
	level    string // Указывает уровень логирования.
	filePath string // Указывает путь где лежат файлы логов.

	maxSize    int // Указывает максимальный размер лог файла в мегабайтах, после которого он будет ротирован.
	maxBackups int // Указывает максимальное количество старых лог файлов.
	maxAge     int // Указывает максимальное количество дней жизни лог файлов.
}

func New(opts ...Option) *zerolog.Logger {
	lo := &LoggerOption{
		env:      defaultEnvLocal,
		level:    defaultLevel,
		filePath: defaultFilePath,
	}

	for _, option := range opts {
		option(lo)
	}

	level := zerolog.InfoLevel
	if lvl, err := zerolog.ParseLevel(lo.level); err == nil {
		level = lvl
	}

	var logger zerolog.Logger

	if lo.env == defaultEnvProd && lo.filePath != "" {
		w := &lumberjack.Logger{
			Filename:   lo.filePath,
			MaxSize:    lo.maxSize,
			MaxBackups: lo.maxBackups,
			MaxAge:     lo.maxAge,
			Compress:   false,
			LocalTime:  true,
		}
		logger = zerolog.New(w).With().Timestamp().Logger().Level(level)
	} else {
		consoleWriter := zerolog.ConsoleWriter{
			Out:          os.Stdout,
			TimeFormat:   "2006-01-02 15:04:05",
			TimeLocation: time.Local,
			NoColor:      false,
		}
		logger = zerolog.New(consoleWriter).With().Timestamp().Logger().Level(level)
	}

	return &logger
}
