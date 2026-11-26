package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"buf.build/go/protovalidate"
	protovalidate_middleware "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/protovalidate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/azoma13/computer-assembly-service/component/internal/config"
	"github.com/azoma13/computer-assembly-service/component/internal/infrastructure/mongodb"
	v1 "github.com/azoma13/computer-assembly-service/component/internal/transport/grpc/component/v1"
	"github.com/azoma13/computer-assembly-service/component/internal/usecase"
	grpcserver "github.com/azoma13/computer-assembly-service/shared/grpcserver"
	mongodbPkg "github.com/azoma13/computer-assembly-service/shared/mongodb"
	zeroLogger "github.com/azoma13/computer-assembly-service/shared/zeroLogger"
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
	mg, err := mongodbPkg.New(context.Background(), logger, mongodbPkg.URI(cfg.URI), mongodbPkg.MaxPoolSize(cfg.MaxPollSize))
	if err != nil {
		logger.Fatal().Str("error", err.Error()).Msg("failed connect to mongodb")
	}
	defer func() {
		if err := mg.Disconnect(context.Background()); err != nil {
			logger.Error().Str("error", err.Error()).Msg("failed disconnect to mongodb")
		}
	}()

	logger.Info().Msg("Initializing repositories...")
	repo, err := mongodb.NewRepository(mg.Client(), cfg.DB)
	if err != nil {
		logger.Fatal().Str("error", err.Error()).Msg("failed to create new repository mongodb")
	}

	logger.Info().Msg("Initializing usecases...")
	uc := usecase.NewUseCase(repo.Component, logger)

	logger.Info().Msg("Start grpc server...")
	validator, err := protovalidate.New()
	if err != nil {
		logger.Fatal().Str("error", err.Error()).Msg("failed to create protovalidate validator")
	}

	// TODO: Ограничить прямую запись в каталог через gRPC при добавлении сессий  и ролей.
	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			zeroLogger.UnaryLoggerInterceptor(logger),
			protovalidate_middleware.UnaryServerInterceptor(validator),
		),
	)
	reflection.Register(srv)
	v1.RegisterComponent(srv, uc)

	grpcSrv, err := grpcserver.New(srv, grpcserver.Port(cfg.GRPC.Port))
	if err != nil {
		logger.Fatal().Str("error", err.Error()).Msg("failed to create gRPC server")
	}
	grpcSrv.Start()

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
