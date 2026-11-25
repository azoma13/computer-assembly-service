package zerologger

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"gopkg.in/natefinch/lumberjack.v2"
)

// New создаёт и возвращает новый экземпляр zerolog.Logger с настройками, указанными в opts.
// Если opts не переданы, используются значения по умолчанию.
// В зависимости от окружения (prod или local) логгер будет писать в файл или в консоль.
// В продакшене (prod) логгер пишет в файл, указанный в opts.FilePath, с ротацией.
// В локальной разработке (local) логгер пишет в консоль с цветами (если поддерживается).
func New(opts ...Option) *zerolog.Logger {
	lo := NewLoggerOption()
	for _, option := range opts {
		option(lo)
	}

	env := strings.ToLower(strings.TrimSpace(lo.env))
	levelLog := parseLevel(lo.level)

	var logger zerolog.Logger
	if env == defaultEnvProd {
		if lo.filePath == "" {
			fmt.Fprintln(os.Stderr, "zerologger: env=prod, but filePath is empty; falling back to console")
			logger = newConsoleLogger(levelLog)
		} else {
			w := &lumberjack.Logger{
				Filename:   lo.filePath,
				MaxSize:    lo.maxSize,
				MaxBackups: lo.maxBackups,
				MaxAge:     lo.maxAge,
				Compress:   true, // ротированные файлы сжимаются
				LocalTime:  true,
			}
			logger = zerolog.New(w).With().Timestamp().Logger().Level(levelLog)
		}
	} else {
		logger = newConsoleLogger(levelLog)
	}

	return &logger
}

// parseLevel преобразует строковое представление уровня логирования в zerolog.Level.
func parseLevel(level string) zerolog.Level {
	lvl, err := zerolog.ParseLevel(strings.ToLower(strings.TrimSpace(level)))
	if err != nil {
		fmt.Fprintf(os.Stderr, "zerologger: unknown level %q, using %q\n", level, zerolog.InfoLevel)
		return zerolog.InfoLevel
	}
	return lvl
}

// newConsoleLogger создаёт экземпляр zerolog.Logger для вывода в консоль.
// В консоли используется человекочитаемый формат с цветами (если поддерживается).
func newConsoleLogger(level zerolog.Level) zerolog.Logger {
	isTTY := false
	if fi, err := os.Stdout.Stat(); err == nil {
		isTTY = fi.Mode()&os.ModeCharDevice != 0
	}
	w := zerolog.ConsoleWriter{
		Out:          os.Stdout,
		TimeFormat:   "2006-01-02 15:04:05",
		TimeLocation: time.Local,
		NoColor:      !isTTY,
	}
	return zerolog.New(w).With().Timestamp().Logger().Level(level)
}
