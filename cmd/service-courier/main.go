package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	_ "net/http/pprof"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"go.uber.org/zap"
	ordergw "service-courier/internal/gateway/order"
	httpapi "service-courier/internal/httpapi"
	httpcouriers "service-courier/internal/httpapi/couriers"
	httpdeliveries "service-courier/internal/httpapi/deliveries"
	"service-courier/internal/service"
	"service-courier/internal/storage/courier"
	"service-courier/internal/storage/db"
	"service-courier/internal/storage/delivery"
	kafkatr "service-courier/internal/transport/kafka"
	"service-courier/pkg/config"
)

func main() {
	zapLogger, _ := zap.NewProduction()
	defer func() {
		_ = zapLogger.Sync()
	}()

	appLogger := &zapAdapter{sugar: zapLogger.Sugar()}

	appLogger.Info("starting service-courier")

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		appLogger.Fatal("config", "error", err)
	}

	var pprofServer *http.Server

	if cfg.PprofEnabled {
		pprofServer = &http.Server{
			Addr:    cfg.PprofAddr,
			Handler: nil,
		}

		go func() {
			appLogger.Info("starting pprof server", "addr", pprofServer.Addr)
			if err := pprofServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				appLogger.Error("pprof server", "error", err)
			}
		}()
	}

	pool, err := db.Open(rootCtx, cfg.PGURL(), 0)
	if err != nil {
		appLogger.Fatal("db open", "error", err)
	}
	defer pool.Close()

	courierRepository := courier.NewRepository(pool)
	serviceUsecase := service.NewCouriersService(courierRepository, appLogger)

	deliveryRepository := delivery.NewRepository(pool)
	deliveryUsecase := service.NewDeliveryService(
		courierRepository,
		deliveryRepository,
		service.NewDeliveryFactory(),
	)

	deliveryUsecase.StartOverdueWatcher(rootCtx, cfg.DeliveryCheckInterval)

	appLogger.Info("connecting to order service via gRPC at", "addr", cfg.OrderServiceGRPCAddr)
	orderClient, err := ordergw.NewGRPCClient(rootCtx, cfg.OrderServiceGRPCAddr, appLogger, cfg.GatewayMaxRetries, cfg.GatewayRetryBaseDelay)
	if err != nil {
		appLogger.Fatal("order gateway grpc", "error", err)
	}
	appLogger.Info("grpc client connected", "addr", cfg.OrderServiceGRPCAddr)
	defer func() {
		if err := orderClient.Close(); err != nil {
			appLogger.Error("order client close", "error", err)
		}
	}()

	// const ordersPollInterval = 5 * time.Second
	// service.StartOrderAssignmentWorker(rootCtx, orderClient, deliveryUsecase, ordersPollInterval)

	eventsUC := service.NewOrderEventsUsecase(deliveryUsecase, orderClient, appLogger)

	brokers := strings.Split(cfg.KafkaBrokers, ",")
	for i := range brokers {
		brokers[i] = strings.TrimSpace(brokers[i])
	}

	kc, err := kafkatr.NewConsumer(kafkatr.Config{
		Brokers: brokers,
		Topic:   cfg.KafkaTopic,
		GroupID: cfg.KafkaGroupID,
	}, eventsUC, appLogger)
	if err != nil {
		appLogger.Fatal("kafka consumer", "error", err)
	}

	defer func() {
		if err := kc.Close(); err != nil {
			appLogger.Error("kafka consumer close error", "error", err)
		}
	}()

	kafkaDone := make(chan struct{})
	go func() {
		defer close(kafkaDone)
		appLogger.Info("kafka consumer started",
			"brokers", brokers,
			"topic", cfg.KafkaTopic,
			"group", cfg.KafkaGroupID,
		)

		if err := kc.Run(rootCtx); err != nil && !errors.Is(err, context.Canceled) {
			appLogger.Error("kafka consumer stopped with error", "error", err)
			stop()
		}
	}()

	courierHandler := httpcouriers.NewCouriersHandler(serviceUsecase, appLogger)
	deliveriesHandler := httpdeliveries.NewDeliveriesHandler(deliveryUsecase, appLogger)

	mux := httpapi.NewMux(courierHandler, deliveriesHandler, appLogger, cfg.RateLimitRPS, cfg.RateLimitBurst)

	addr := ":" + cfg.Port
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return rootCtx },
	}

	httpDone := make(chan struct{})
	go func() {
		defer close(httpDone)
		appLogger.Info("service-courier listening on", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLogger.Error("listen:", "error", err)
			stop()
		}
	}()

	<-rootCtx.Done()
	appLogger.Info("Shutting down service-courier...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		appLogger.Error("http shutdown ", "error", err)
	}

	if pprofServer != nil {
		if err := pprofServer.Shutdown(shutdownCtx); err != nil {
			appLogger.Error("pprof server shutdown", "error", err)
		}
	}

	select {
	case <-kafkaDone:
		appLogger.Info("kafka consumer stopped")
	case <-shutdownCtx.Done():
		appLogger.Warn("kafka consumer did not stop in time")
	}

	select {
	case <-httpDone:
		appLogger.Info("http server stopped")
	case <-shutdownCtx.Done():
		appLogger.Warn("http server did not stop in time")
	}
}

type zapAdapter struct {
	sugar *zap.SugaredLogger
}

func (a *zapAdapter) Debug(msg string, args ...any) { a.sugar.Debugw(msg, args...) }
func (a *zapAdapter) Info(msg string, args ...any)  { a.sugar.Infow(msg, args...) }
func (a *zapAdapter) Warn(msg string, args ...any)  { a.sugar.Warnw(msg, args...) }
func (a *zapAdapter) Error(msg string, args ...any) { a.sugar.Errorw(msg, args...) }
func (a *zapAdapter) Fatal(msg string, args ...any) { a.sugar.Fatalw(msg, args...) }
