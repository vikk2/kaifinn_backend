package configs

import (
	"log"
	"os"
	"kaifinn-api/pkg/utils"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	AppHost string
	AppPort int
}

func NewConfig() *AppConfig {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error Loading .env file %v", err)
	}
	host := os.Getenv("API_HOST")
	port := utils.GetenvInt("API_PORT", 8888)
	return &AppConfig{
		AppHost: host,
		AppPort: port,
	}
}
