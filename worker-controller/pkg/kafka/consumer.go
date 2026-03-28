package kafka

import (
	"fmt"
	"log"
	"time"
	"worker-controller/internal/config"

	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type Consumer struct {
	consumer *ckafka.Consumer
}

type Message = ckafka.Message

const (
	statusConsumerGroupID = "worker-controller-status-updater"
	statusUpdateTopic     = "jobs.status_update"
)

func NewConsumer() (*Consumer, error) {
	cfg := config.LoadConfig()
	broker := cfg.Kafka.Broker
	groupID := statusConsumerGroupID
	topics := []string{statusUpdateTopic}

	if broker == "" {
		return nil, fmt.Errorf("kafka broker is required")
	}
	if groupID == "" {
		return nil, fmt.Errorf("kafka consumer group id is required")
	}
	if len(topics) == 0 {
		return nil, fmt.Errorf("kafka topics are required")
	}

	c, err := ckafka.NewConsumer(&ckafka.ConfigMap{
		"bootstrap.servers":  broker,
		"group.id":           groupID,
		"auto.offset.reset":  "earliest",
		"enable.auto.commit": false,
	})
	if err != nil {
		return nil, fmt.Errorf("create kafka consumer: %w", err)
	}

	if err := c.SubscribeTopics(topics, nil); err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("subscribe kafka topics: %w", err)
	}

	log.Printf("Kafka consumer initialized with broker: %s (group: %s, topics: %v)", broker, groupID, topics)

	return &Consumer{consumer: c}, nil
}

func (c *Consumer) ReadMessage(timeout time.Duration) (*Message, error) {
	return c.consumer.ReadMessage(timeout)
}

func (c *Consumer) CommitMessage(msg *Message) error {
	_, err := c.consumer.CommitMessage(msg)
	return err
}

func (c *Consumer) Close() error {
	if c.consumer == nil {
		return nil
	}
	return c.consumer.Close()
}
