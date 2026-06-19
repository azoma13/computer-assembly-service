package app

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/azoma13/computer-assembly-service/order/internal/config"
	"github.com/azoma13/computer-assembly-service/shared/httpserver"
	"github.com/azoma13/computer-assembly-service/shared/zeroLogger"
	"github.com/azoma13/computer-assembly-service/shared/postgres"
)

func Run(configPath string) {
	cfg, err := config.New(configPath)
	if err != nil {
		//nolint:revive // неважно
		log.Fatalf("internal - app - Run - config.New: %v", err)
	}

	logger := zeroLogger.New(
		zeroLogger.Env(cfg.Env),
		zeroLogger.Level(cfg.Level),
		zeroLogger.FilePath(cfg.FilePath),
	)

	logger.Info().Msg("Starting order service")

	logger.Info().Msg("Initializing postgres...")
	pg, err := postgres.New(logger, cfg.Postgres.URL)
	if err != nil {
		log.Fatal("app - Run - postgres.New: %w", err)
		return
	}
	defer pg.Close()

	logger.Info().Msg("Initializing repositories...")
	logger.Info().Msg("Initializing usecases...")

	logger.Info().Msg("Start http server...")
	httpServer := httpserver.New(zeroLogger.LoggerMiddleware(logger, mux), httpserver.Port(cfg.HTTP.Port))

	logger.Info().Msg("Configuring graceful shutdown...")
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	select {
	case s := <-interrupt:
		logger.Info().Msg("app - Run - signal: " + s.String())
	case err := <-httpServer.Notify():
		logger.Info().Err(fmt.Errorf("app - Run - httpServer.Notify: %w", err))
	}

	logger.Info().Msg("Shutting down...")
	err = httpServer.Shutdown()
	if err != nil {
		logger.Info().Err(fmt.Errorf("app - Run - httpServer.Shutdown: %w", err))
	}
}
