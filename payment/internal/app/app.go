package app

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

		v1 "github.com/azoma13/computer-assembly-service/payment/internal/transport/grpc/v1/payment"
	"github.com/azoma13/computer-assembly-service/payment/internal/usecase"
	"buf.build/go/protovalidate"
	"github.com/azoma13/computer-assembly-service/payment/internal/config"
	grpcserver "github.com/azoma13/computer-assembly-service/shared/grpcserver"
	"github.com/azoma13/computer-assembly-service/shared/zeroLogger"
	protovalidate_middleware "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/protovalidate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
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

	logger.Info().Msg("Starting payment service")
	
	logger.Info().Msg("Initializing usecases...")
	uc := usecase.NewUseCase(logger)

	logger.Info().Msg("Start grpc server...")
	validator, err := protovalidate.New()
	if err != nil {
		logger.Fatal().Str("error", err.Error()).Msg("failed to create protovalidate validator")
	}

	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			zeroLogger.UnaryLoggerInterceptor(logger),
			protovalidate_middleware.UnaryServerInterceptor(validator),
		),
	)
	reflection.Register(srv)
	v1.RegisterPayment(srv, uc)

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