// @title Worker Controller API
// @version 0.1.0
// @description Minimal API for worker controller.
// @BasePath /api/v1
// @securityDefinitions.apiKey BearerAuth
// @in header
// @name Authorization
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"worker-controller/datasource"
	"worker-controller/internal/common"
	"worker-controller/internal/config"
	"worker-controller/internal/job"
	"worker-controller/internal/routes"
	kafkaPkg "worker-controller/pkg/kafka"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	config.LoadConfig()
	cfg := config.AppConfig
	if cfg.Server.Mode == gin.ReleaseMode && strings.TrimSpace(cfg.Server.InternalAPIKey) == "" {
		log.Fatal("INTERNAL_API_KEY must be set in release mode")
	}

	db := datasource.ConnectDatabase()
	if db == nil {
		log.Fatal("Failed to connect to database")
	}
	defer func() {
		if err := datasource.CloseDB(); err != nil {
			log.Printf("Error closing database connection: %v", err)
		}
	}()

	publisher, err := kafkaPkg.NewProducer()
	if err != nil {
		log.Fatalf("Failed to initialize kafka producer: %v", err)
	}
	defer func() {
		if err := publisher.Close(); err != nil {
			log.Printf("Error closing kafka producer: %v", err)
		}
	}()

	statusConsumer, err := kafkaPkg.NewConsumer()
	if err != nil {
		log.Fatalf("Failed to initialize status-update consumer: %v", err)
	}
	defer func() {
		if err := statusConsumer.Close(); err != nil {
			log.Printf("Error closing kafka status consumer: %v", err)
		}
	}()

	txManager := common.NewTxManager(db)
	jobRepo := job.NewRepository(db)
	jobService := job.NewService(jobRepo, txManager, publisher, cfg)

	go consumeStatusUpdates(ctx, statusConsumer, jobService)

	gin.SetMode(config.AppConfig.Server.Mode)

	router := routes.SetupRoutes(db, publisher, cfg)

	srv := &http.Server{
		Addr:         ":" + config.AppConfig.Server.Port,
		Handler:      router,
		ReadTimeout:  config.AppConfig.Server.ReadTimeout,
		WriteTimeout: config.AppConfig.Server.WriteTimeout,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("Server starting on port %s", config.AppConfig.Server.Port)
		log.Printf("Server mode: %s", config.AppConfig.Server.Mode)
		log.Printf("Health check: http://localhost:%s/health", config.AppConfig.Server.Port)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	setupGracefulShutdown(cancel, srv)
}

func consumeStatusUpdates(ctx context.Context, consumer *kafkaPkg.Consumer, jobService job.Service) {
	log.Println("Starting status-update consumer loop")
	for {
		select {
		case <-ctx.Done():
			log.Println("Status-update consumer stopped")
			return
		default:
		}

		msg, err := consumer.ReadMessage(500 * time.Millisecond)
		if err != nil {
			continue
		}

		var payload job.QueueStatusUpdateMessage
		if err := json.Unmarshal(msg.Value, &payload); err != nil {
			log.Printf("Invalid status-update message format: %v", err)
			if err := consumer.CommitMessage(msg); err != nil {
				log.Printf("Failed to commit invalid status-update message: %v", err)
			}
			continue
		}

		fmt.Println("Received status update for queue_id:", payload.QueueID)
		fmt.Println(payload.Result)

		if err := jobService.HandleQueueStatusUpdate(ctx, &payload); err != nil {
			log.Printf("Failed to process status-update message for queue_id=%s: %v", payload.QueueID, err)
			continue
		}

		if err := consumer.CommitMessage(msg); err != nil {
			log.Printf("Failed to commit status-update message for queue_id=%s: %v", payload.QueueID, err)
		}
	}
}

func setupGracefulShutdown(cancel context.CancelFunc, srv *http.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	log.Println("Server is shutting down...")
	cancel()

	ctxShutDown, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctxShutDown); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
		return
	}

	log.Println("Server exited gracefully")
}
