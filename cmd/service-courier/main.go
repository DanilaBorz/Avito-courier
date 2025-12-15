package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os/signal"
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
	"service-courier/pkg/config"
)

func main() {
	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	pool, err := db.Open(rootCtx, cfg.PGURL(), 0)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	defer pool.Close()

	courierRepository := courier.NewRepository(pool)
	serviceUsecase := service.NewCouriersService(courierRepository)

	deliveryRepository := delivery.NewRepository(pool)
	deliveryUsecase := service.NewDeliveryService(
		courierRepository,
		deliveryRepository,
		service.NewDeliveryFactory(),
	)

	deliveryUsecase.StartOverdueWatcher(rootCtx, cfg.DeliveryCheckInterval)

	orderAddr := cfg.OrderServiceGRPCAddr

	orderClient, err := ordergw.NewGRPCClient(rootCtx, orderAddr)
	if err != nil {
		log.Fatalf("order gateway: %v", err)
	}
	defer orderClient.Close()

	const ordersPollInterval = 5 * time.Second
	service.StartOrderAssignmentWorker(rootCtx, orderClient, deliveryUsecase, ordersPollInterval)

	courierHandler := httpcouriers.NewCouriersHandler(serviceUsecase)
	deliveriesHandler := httpdeliveries.NewDeliveriesHandler(deliveryUsecase)

	mux := httpapi.NewMux(courierHandler, deliveriesHandler)

	addr := ":" + cfg.Port
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return rootCtx },
	}

	go func() {
		log.Printf("service-courier listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()
	<-rootCtx.Done()
	log.Println("Shutting down service-courier")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
