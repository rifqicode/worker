package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Kafka  KafkaConfig
	Server ServerConfig
}

type KafkaConfig struct {
	BootstrapServer  string
	SubscribeTopic   []string
	Username         string
	Password         string
	ConsumerGroupID  string
	ReadPoolInterval int
}

type ServerConfig struct {
	Environment       string
	Worker            int
	UpdateStatusTopic string
}

var (
	AppConfig *Config
)

func LoadConfig() *Config {
	AppConfig = &Config{
		Kafka: KafkaConfig{
			BootstrapServer:  getEnv("KAFKA_BOOTSTRAP_SERVERS", "localhost:9092"),
			SubscribeTopic:   getEnvAsSlice("KAFKA_SUBSCRIBE_TOPICS", []string{"jobs.high", "jobs.normal", "jobs.low"}, ","),
			Username:         getEnv("KAFKA_USERNAME", ""),
			Password:         getEnv("KAFKA_PASSWORD", ""),
			ConsumerGroupID:  getEnv("KAFKA_CONSUMER_GROUP_ID", "worker-group"),
			ReadPoolInterval: getEnvAsInt("KAFKA_READ_POOL_INTERVAL_MS", 100),
		},
		Server: ServerConfig{
			Environment:       getEnv("ENVIRONMENT", "development"),
			Worker:            getEnvAsInt("WORKER_POOL_SIZE", 50),
			UpdateStatusTopic: getEnv("KAFKA_UPDATE_STATUS_TOPIC", "jobs.status_update"),
		},
	}

	return AppConfig
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}

func getEnvAsSlice(key string, defaultValue []string, sep string) []string {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	return splitAndTrim(valueStr, sep)
}

func splitAndTrim(s string, sep string) []string {
	parts := make([]string, 0)
	for _, part := range strings.Split(s, sep) {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return parts
}
