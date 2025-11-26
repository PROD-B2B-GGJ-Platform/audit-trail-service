package config

import "os"

type Config struct {
	ServerAddress string
	DatabaseURL   string
	KafkaURL      string
}

func Load() *Config {
	return &Config{
		ServerAddress: getEnv("SERVER_ADDRESS", ":8106"),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://user:pass@localhost/audit?sslmode=disable"),
		KafkaURL:      getEnv("KAFKA_URL", "localhost:9092"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

