package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"worker/internal/config"
	"sync"
	"syscall"
	"time"

	"worker/internal/executor"

	kafkaWrapper "worker/internal/pkg"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	environment := os.Getenv("ENVIRONMENT")
	if environment == "development" {
		zap.ReplaceGlobals(zap.Must(zap.NewDevelopment()))
	} else {
		zap.ReplaceGlobals(zap.Must(zap.NewProduction()))
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := config.LoadConfig()

	consumer, err := kafkaWrapper.NewConsumer()
	if err != nil {
		zap.L().Fatal("Failed to create Kafka consumer", zap.Error(err))
	}
	publisher, err := kafkaWrapper.NewProducer()
	if err != nil {
		zap.L().Fatal("Failed to create Kafka producer", zap.Error(err))
	}

	defer func() {
		zap.L().Info("Closing Kafka consumer and producer")
		if err := consumer.Close(); err != nil {
			zap.L().Error("Failed to close Kafka consumer", zap.Error(err))
		}
		publisher.Close()
	}()

	err = consumer.SubscribeTopics(cfg.Kafka.SubscribeTopic)
	if err != nil {
		zap.L().Fatal("Failed to subscribe Kafka topics", zap.Error(err), zap.Strings("topics", cfg.Kafka.SubscribeTopic))
	}

	sigchan := make(chan os.Signal, 1)
	signal.Notify(sigchan, syscall.SIGINT, syscall.SIGTERM)

	// worker pool
	msgCh := make(chan *kafkaWrapper.Message, 1000)
	var wg sync.WaitGroup
	numWorkers := cfg.Server.Worker
	wg.Add(numWorkers)

	for i := 0; i < numWorkers; i++ {
		go worker(ctx, &wg, i, msgCh, consumer, publisher)
	}

	// graceful shutdown
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		zap.L().Info("Caught signal, shutting down...")
		cancel()
	}()

	// ---- consumer loop ----
	run := true
	for run {
		select {
		case sig := <-sigchan:
			zap.L().Info("Caught signal, terminating", zap.String("signal", sig.String()))
			run = false
		default:
			ev, err := consumer.ReadMessage(time.Duration(cfg.Kafka.ReadPoolInterval) * time.Millisecond)
			if err != nil {
				continue
			}
			msgCh <- ev
			zap.L().Info("Consumed message", zap.String("topic", *ev.TopicPartition.Topic), zap.ByteString("key", ev.Key), zap.ByteString("value", ev.Value))
		}
	}
}

func worker(ctx context.Context, wg *sync.WaitGroup, id int, ch <-chan *kafkaWrapper.Message, consumer *kafkaWrapper.Consumer, publisher *kafkaWrapper.Producer) {
	defer wg.Done()
	zap.L().Info("worker started", zap.Int("worker_id", id))
	config := config.LoadConfig()

	for {
		select {
		case <-ctx.Done():
			zap.L().Info("worker-%d stopping", zap.Int("worker_id", id))
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			// process message
			zap.L().Info("worker processing message", zap.Int("worker_id", id), zap.ByteString("message", msg.Value))

			result := executor.ExecuteJob(msg)

			zap.L().Info("worker completed job execution", zap.Int("worker_id", id), zap.String("job_id", result.JobID), zap.String("status", result.Status))

			resultToBytes, err := json.Marshal(result)
			if err != nil {
				zap.L().Error("Failed to marshal job result", zap.Int("worker_id", id), zap.Error(err))
				continue
			}

			if err := publisher.Publish(ctx, config.Server.UpdateStatusTopic, result.QueueId, resultToBytes); err != nil {
				zap.L().Error("Failed to publish job result", zap.Int("worker_id", id), zap.String("topic", config.Server.UpdateStatusTopic), zap.Error(err))
				continue
			}

			if _, err := consumer.CommitMessage(msg); err != nil {
				zap.L().Error("Failed to commit message", zap.Int("worker_id", id), zap.Error(err))
				continue
			}

			zap.L().Info("worker published job result", zap.Int("worker_id", id), zap.String("topic", config.Server.UpdateStatusTopic), zap.ByteString("key", []byte(result.QueueId)), zap.ByteString("value", resultToBytes))
		}
	}
}
