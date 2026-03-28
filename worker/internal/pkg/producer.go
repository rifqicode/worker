package kafka

import (
	"context"
	"fmt"
	"log"
	"worker/internal/config"
	"sync"
	"time"

	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type Publisher interface {
	Publish(ctx context.Context, topic string, key string, payload []byte) error
	Close() error
}

type Producer struct {
	producer *ckafka.Producer
	wg       sync.WaitGroup
}

func NewProducer() (*Producer, error) {
	cfg := config.LoadConfig()

	kafkaConfig := &ckafka.ConfigMap{
		"bootstrap.servers": cfg.Kafka.BootstrapServer,
		"acks":              "all",
		"sasl.mechanisms":   "PLAIN",
	}

	if cfg.Kafka.Username != "" && cfg.Kafka.Password != "" {
		kafkaConfig.SetKey("sasl.username", cfg.Kafka.Username)
		kafkaConfig.SetKey("sasl.password", cfg.Kafka.Password)
		kafkaConfig.SetKey("security.protocol", "SASL_SSL")
	}

	p, err := ckafka.NewProducer(kafkaConfig)
	if err != nil {
		return nil, fmt.Errorf("create kafka producer: %w", err)
	}

	log.Printf("Kafka producer initialized with broker: %s", cfg.Kafka.BootstrapServer)

	producer := &Producer{producer: p}
	producer.wg.Add(1)
	go producer.handleDeliveries()

	return producer, nil
}

func (p *Producer) Publish(ctx context.Context, topic string, key string, payload []byte) error {
	if topic == "" {
		return fmt.Errorf("topic is required")
	}

	deliveryChan := make(chan ckafka.Event, 1)
	message := &ckafka.Message{
		TopicPartition: ckafka.TopicPartition{Topic: &topic, Partition: ckafka.PartitionAny},
		Key:            []byte(key),
		Value:          payload,
	}

	if err := p.producer.Produce(message, deliveryChan); err != nil {
		return fmt.Errorf("produce message: %w", err)
	}

	select {
	case <-ctx.Done():
		go func() {
			<-deliveryChan
		}()
		return ctx.Err()
	case event := <-deliveryChan:
		msg, ok := event.(*ckafka.Message)
		if !ok {
			return fmt.Errorf("unexpected kafka delivery event")
		}
		if msg.TopicPartition.Error != nil {
			return fmt.Errorf("kafka delivery failed: %w", msg.TopicPartition.Error)
		}
		return nil
	}
}

func (p *Producer) Close() error {
	if p.producer == nil {
		return nil
	}

	// Wait up to 10 seconds for queued messages before shutdown.
	deadline := time.Now().Add(10 * time.Second)
	for p.producer.Len() > 0 && time.Now().Before(deadline) {
		p.producer.Flush(500)
	}

	p.producer.Close()
	p.wg.Wait()

	return nil
}

func (p *Producer) handleDeliveries() {
	defer p.wg.Done()
	for range p.producer.Events() {
		// Delivery events are consumed so the internal events queue does not grow.
	}
}
