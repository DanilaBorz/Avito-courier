package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"service-courier/internal/httpapi"
	"service-courier/internal/service"
	"service-courier/internal/storage"
	"service-courier/pkg/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	pool, err := storage.Open(context.Background(), cfg.PGURL(), 0)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	defer pool.Close()

	repo := storage.NewRepository(pool)
	svc := service.NewCouriersService(repo)
	couriers := &httpapi.CouriersHandler{SVC: svc}

	mux := httpapi.NewMux(couriers)
	addr := ":" + cfg.Port
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("service-courier listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down service-courier")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
