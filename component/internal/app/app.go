package app

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/azoma13/computer-assembly-service/component/internal/config"
	v1 "github.com/azoma13/computer-assembly-service/component/internal/transport/grpc/v1/component"
	"github.com/azoma13/computer-assembly-service/component/internal/usecase"
	grpcserver "github.com/azoma13/computer-assembly-service/shared/grpcServer"
	"github.com/azoma13/computer-assembly-service/shared/mongodb"
	"github.com/azoma13/computer-assembly-service/shared/zeroLogger"
	"google.golang.org/grpc"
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

	logger.Info().Msg("Starting component service")

	logger.Info().Msg("Initializing mongodb...")
	_, err = mongodb.New(logger, mongodb.URI(cfg.URI), mongodb.MaxPoolSize(cfg.MaxPollSize))
	if err != nil {
		logger.Fatal().Str("error", err.Error()).Msg("failed connect to mongodb")
	}

	logger.Info().Msg("Initializing repositories...")

	logger.Info().Msg("Initializing usecases...")
	deps := usecase.DependenciesUseCase{
		Logger: logger,
	}
	uc := usecase.NewUseCases(deps)

	logger.Info().Msg("Start grpc server...")
	srv := grpc.NewServer()
	v1.RegisterComponent(srv, uc.Component)

	grpcSrv, err := grpcserver.New(srv, grpcserver.Port(cfg.GRPC.Port))
	if err != nil {
		logger.Fatal().Str("error", err.Error()).Msg("failed to create gRPC server")
	}

	logger.Info().Msg("Configuring graceful shutdown...")
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	select {
	case s := <-interrupt:
		logger.Info().Msg("app - Run - signal: " + s.String())
	case err := <-grpcSrv.Notify():
		logger.Info().Err(fmt.Errorf("app - Run - grpcSrv.Notify: %w", err))
	}

	logger.Info().Msg("Shutting down...")
	if err := grpcSrv.Shutdown(); err != nil {
		logger.Info().Err(fmt.Errorf("app - Run - grpcSrv.Shutdown: %w", err))
	}
}
