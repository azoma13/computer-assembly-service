package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	component "github.com/azoma13/computer-assembly-service/order/internal/client/grpc/component/v1"
	payment "github.com/azoma13/computer-assembly-service/order/internal/client/grpc/payment/v1"
	"github.com/azoma13/computer-assembly-service/order/internal/config"
	postgres "github.com/azoma13/computer-assembly-service/order/internal/infrastructure/sqlx"
	v1 "github.com/azoma13/computer-assembly-service/order/internal/transport/http"
	"github.com/azoma13/computer-assembly-service/order/internal/usecase"
	"github.com/azoma13/computer-assembly-service/shared/httpserver"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
	paymentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/payment"
	postgresPkg "github.com/azoma13/computer-assembly-service/shared/postgres"
	zeroLogger "github.com/azoma13/computer-assembly-service/shared/zeroLogger"
)

func Run(configPath string) {
	cfg, err := config.New(configPath)
	if err != nil {
		//nolint:revive // неважно
		log.Fatalf("internal - app - Run - config.New: %v", err)
		return
	}

	logger := zeroLogger.New(
		zeroLogger.Env(cfg.Env),
		zeroLogger.Level(cfg.Level),
		zeroLogger.FilePath(cfg.FilePath),
	)

	logger.Info().Str("addr", cfg.ComponentAddr).Msg("Connecting to component...")
	connComponent, err := grpc.NewClient(
		cfg.ComponentAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		logger.Fatal().
			Err(err).
			Str("addr", cfg.ComponentAddr).
			Msg("failed to create client connection component")
		return
	}
	defer connComponent.Close()

	logger.Info().Str("addr", cfg.PaymentAddr).Msg("Connecting to payment...")
	connPayment, err := grpc.NewClient(
		cfg.PaymentAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		logger.Fatal().
			Err(err).
			Str("addr", cfg.PaymentAddr).
			Msg("failed to create client connection payment")
		return
	}
	defer connPayment.Close()

	logger.Info().Msg("Starting order service")

	logger.Info().Msg("Connecting to postgres...")
	pg, err := postgresPkg.New(context.Background(), logger, cfg.Postgres.URL)
	if err != nil {
		logger.Fatal().
			Err(err).
			Str("addr", fmt.Sprintf("%s:%d", cfg.Postgres.Host, cfg.Postgres.Port)).
			Msg("failed to connect postgres")
		return
	}
	defer pg.Close()

	logger.Info().Msg("Initializing repositories...")
	if err := postgres.StartMigrate(pg.DB, cfg.Postgres.URL); err != nil {
		logger.Fatal().
			Err(err).
			Str("addr", fmt.Sprintf("%s:%d", cfg.Postgres.Host, cfg.Postgres.Port)).
			Msg("failed to applying all up migrations")
		return
	}

	repos := postgres.NewRepository(pg)

	logger.Info().Msg("Initializing client service payment and components...")
	componentClient := component.NewComponentClient(componentV1.NewComponentsClient(connComponent))
	paymentClient := payment.NewPaymentClient(paymentV1.NewPaymentsClient(connPayment))

	logger.Info().Msg("Initializing usecases...")
	useCase := usecase.NewUseCase(logger, repos.Order, repos.Payment, paymentClient, componentClient)

	logger.Info().Msg("Initializing handlers and routes...")
	handler := v1.NewHandler(logger, useCase)

	// TODO: Установить ограничение на количество одновременных подключений к HTTP-серверу и добавить тайм-ауты для запросов, чтобы предотвратить перегрузку сервера.
	router := chi.NewRouter()
	v1.NewRouter(logger, router, handler, fmt.Sprintf("%s:%s", cfg.HTTP.Host, cfg.HTTP.Port))

	logger.Info().Str("address", fmt.Sprintf("%s:%s", cfg.HTTP.Host, cfg.HTTP.Port)).Msg("Start http server...")
	httpServer := httpserver.New(zeroLogger.LoggerMiddleware(logger, router), httpserver.Port(cfg.HTTP.Port))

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
