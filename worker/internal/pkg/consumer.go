package kafka

import (
	"fmt"
	"log"
	"worker/internal/config"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type Consumer struct {
	consumer *ckafka.Consumer
}

type Message = ckafka.Message

func NewConsumer() (*Consumer, error) {
	cfg := config.LoadConfig()
	kafkaConfig := &kafka.ConfigMap{
		"bootstrap.servers":  cfg.Kafka.BootstrapServer,
		"group.id":           cfg.Kafka.ConsumerGroupID,
		"auto.offset.reset":  "earliest",
		"enable.auto.commit": false,
		"sasl.mechanisms":    "PLAIN",
	}

	fmt.Println(cfg.Kafka)

	if cfg.Kafka.Username != "" && cfg.Kafka.Password != "" {
		kafkaConfig.SetKey("sasl.username", cfg.Kafka.Username)
		kafkaConfig.SetKey("sasl.password", cfg.Kafka.Password)
		kafkaConfig.SetKey("security.protocol", "SASL_SSL")
	}

	consumer, err := ckafka.NewConsumer(kafkaConfig)
	if err != nil {
		return nil, err
	}

	log.Printf("Kafka consumer initialized with broker: %s", cfg.Kafka.BootstrapServer)

	return &Consumer{consumer: consumer}, nil
}

func (c *Consumer) SubscribeTopics(topics []string) error {
	return c.consumer.SubscribeTopics(topics, nil)
}

func (c *Consumer) ReadMessage(timeout time.Duration) (*ckafka.Message, error) {
	return c.consumer.ReadMessage(timeout)
}

func (c *Consumer) CommitMessage(msg *ckafka.Message) ([]ckafka.TopicPartition, error) {
	return c.consumer.CommitMessage(msg)
}

func (c *Consumer) Close() error {
	if c.consumer == nil {
		return nil
	}

	// Wait up to 10 seconds for any in-flight messages to be processed before closing the consumer
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(500 * time.Millisecond)
	}

	return c.consumer.Close()
}
