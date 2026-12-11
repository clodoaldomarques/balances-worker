package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/clodoaldomarques/balances-worker/config"
	dailyhttp "github.com/clodoaldomarques/balances-worker/internal/adapters/inbound/http/daily"
	"github.com/clodoaldomarques/balances-worker/internal/adapters/inbound/http/server"
	sqsadapter "github.com/clodoaldomarques/balances-worker/internal/adapters/inbound/sqs"
	mysqladapter "github.com/clodoaldomarques/balances-worker/internal/adapters/outbound/mysql"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/application"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"
)

// healthCheckers composes every adapter health port into the single port
// consumed by the HTTP adapter.
type healthCheckers []ports.HealthChecker

func (h healthCheckers) Check(ctx context.Context) error {
	for _, checker := range h {
		if err := checker.Check(ctx); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	ctx := context.Background()

	// Composition root: the only place that knows concrete adapters and config.
	c := config.New()

	sqsClient, err := sqsadapter.NewSQSClient(ctx, c)
	if err != nil {
		logger.Error(ctx, "falha ao criar cliente SQS", logger.Fields{"error": err.Error()})
		os.Exit(1)
	}

	db, err := mysqladapter.Connect(c.GetMySQLConnectionString())
	if err != nil {
		logger.Error(ctx, "error on connect database", logger.Fields{"error": err.Error()})
		os.Exit(1)
	}

	repository := mysqladapter.NewRepository(ctx, db)
	queue := sqsadapter.NewHandler(ctx, sqsClient, c.BalancesSQSQueue, 10, 1)
	useCase := application.NewService(repository)
	consumer := sqsadapter.NewConsumer(queue, useCase)
	dailyHandler := dailyhttp.New(useCase)
	s := server.New(healthCheckers{queue, repository}, dailyHandler)

	go consumer.Start()
	go func() {
		if err := s.Start(c.AppPort); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error(ctx, "http server failed", logger.Fields{"error": err.Error()})
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	fmt.Println("starting graceful shutdown...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	if err := s.Shutdown(shutdownCtx); err != nil {
		fmt.Printf("error on HTTP server shutdown: %v\n", err)
	}

	repository.Close()
	queue.Close(ctx)

	fmt.Println("graceful shutdown done")
}
