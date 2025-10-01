package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Broker  string
	Topic   string
	GroupID string
}

func LoadConfig() *Config {
	// Load .env file (ignore kalau sudah ada ENV di system)
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️ No .env file found, using system environment")
	}

	return &Config{
		Broker:  getEnv("KAFKA_BROKER", "localhost:9092"),
		Topic:   getEnv("KAFKA_TOPIC", "user-events"),
		GroupID: getEnv("KAFKA_GROUP_ID", "default-group"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
