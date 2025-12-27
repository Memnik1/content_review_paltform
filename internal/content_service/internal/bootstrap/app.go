package bootstrap

import (
	"context"
	"errors"
	"github.com/Memnik1/content_review_platform/internal/content_service/config"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/api/grpc"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func AppRun(router http.Handler, grpcServer *grpc.Grpc, cfg *config.Config) {
	httpSrv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	go func() {
		log.Printf("HTTP server started on :%s", cfg.ServerPort)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server error: %v", err)
		}
	}()
	go func() {
		log.Printf("gRPC server starting on :%s", cfg.GrpcPort)
		if err := grpcServer.RunGrpcServer(); err != nil {
			log.Printf("gRPC server error: %v", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down servers...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
	grpcServer.GracefulShutdown()
	log.Println("Servers stopped")
}
