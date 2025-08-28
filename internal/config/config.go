package config

import (
	"github.com/joho/godotenv"
	"os"
)

type Config struct {
	Port string
}

func MustLoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}

	grpcPort := os.Getenv("GRPC_PORT")

	if grpcPort == "" {
		panic("GRPC_PORT environment variable not set")
	}

	return &Config{
		Port: grpcPort,
	}
}
