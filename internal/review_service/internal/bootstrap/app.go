package bootstrap

import (
	"context"
	"github.com/Memnik1/content_review_platform/internal/review_service/config"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/consumer/content_created_event_consumer"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func AppRun(
	consumer *content_created_event_consumer.ContentCreatedEventConsumer,
	router http.Handler,
	cfg *config.Config,
) {
	ctx, cancel := context.WithCancel(context.Background())
	go consumer.ConsumeMessage(ctx)
	go func() {
		log.Printf("HTTP server started on :%s", cfg.ServerPort)
		_ = http.ListenAndServe(":"+cfg.ServerPort, router)
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	cancel()
}
