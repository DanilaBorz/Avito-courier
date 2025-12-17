package main

import (
	"context"
	"net"
	"net/http"
	"os/signal"
	"strings"
	"syscall"
	"time"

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

	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	undo := zap.ReplaceGlobals(logger)
	defer undo()

	logger.Info("starting service-courier")

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("config", zap.Error(err))
	}

	pool, err := db.Open(rootCtx, cfg.PGURL(), 0)
	if err != nil {
		logger.Fatal("db open", zap.Error(err))
	}
	defer pool.Close()

	courierRepository := courier.NewRepository(pool)
	serviceUsecase := service.NewCouriersService(courierRepository, logger)

	deliveryRepository := delivery.NewRepository(pool)
	deliveryUsecase := service.NewDeliveryService(
		courierRepository,
		deliveryRepository,
		service.NewDeliveryFactory(),
	)

	deliveryUsecase.StartOverdueWatcher(rootCtx, cfg.DeliveryCheckInterval)

	orderAddr := cfg.OrderServiceGRPCAddr
	if orderAddr == "" {
		orderAddr = "localhost:50051"
	}

	logger.Info("connecting to order service via gRPC at", zap.String("addr", orderAddr))
	orderClient, err := ordergw.NewGRPCClient(rootCtx, orderAddr, logger)
	if err != nil {
		logger.Fatal("order gateway grpc", zap.Error(err))
	}
	defer orderClient.Close()

	// const ordersPollInterval = 5 * time.Second
	// service.StartOrderAssignmentWorker(rootCtx, orderClient, deliveryUsecase, ordersPollInterval)

	eventsUC := service.NewOrderEventsUsecase(deliveryUsecase, orderClient, logger)

	brokers := strings.Split(cfg.KafkaBrokers, ",")
	for i := range brokers {
		brokers[i] = strings.TrimSpace(brokers[i])
	}

	kc, err := kafkatr.NewConsumer(kafkatr.Config{
		Brokers: brokers,
		Topic:   cfg.KafkaTopic,
		GroupID: cfg.KafkaGroupID,
	}, eventsUC, logger)
	if err != nil {
		logger.Fatal("kafka consumer", zap.Error(err))
	}

	defer func() {
		if err := kc.Close(); err != nil {
			logger.Error("kafka consumer close error", zap.Error(err))
		}
	}()

	kafkaDone := make(chan struct{})
	go func() {
		defer close(kafkaDone)
		logger.Info("kafka consumer started",
			zap.Strings("brokers", brokers),
			zap.String("topic", cfg.KafkaTopic),
			zap.String("group", cfg.KafkaGroupID),
		)

		if err := kc.Run(rootCtx); err != nil {
			logger.Error("kafka consumer stopped with error", zap.Error(err))
			stop()
		}
	}()

	courierHandler := httpcouriers.NewCouriersHandler(serviceUsecase, logger)
	deliveriesHandler := httpdeliveries.NewDeliveriesHandler(deliveryUsecase, logger)

	mux := httpapi.NewMux(courierHandler, deliveriesHandler, logger)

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
		logger.Info("service-courier listening on", zap.String("addre", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("listen:", zap.Error(err))
			stop()
		}
	}()

	<-rootCtx.Done()
	logger.Info("Shutting down service-courier...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("http shutdown failed", zap.Error(err))
	}

	select {
	case <-kafkaDone:
		logger.Info("kafka consumer stopped")
	case <-shutdownCtx.Done():
		logger.Warn("kafka consumer did not stop in time")
	}

	select {
	case <-httpDone:
		logger.Info("http server stopped")
	case <-shutdownCtx.Done():
		logger.Warn("http server did not stop in time")
	}
}
