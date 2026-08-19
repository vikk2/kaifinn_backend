package configs

import (
  "log"
  "os"
  utls "kaifinn-api/pkg/utils"

  "github.com/joho/godotenv"
)

type RedisConfig struct {
  RedisHost     string
  RedisPort     string
  RedisPassword string
  RedisDB       int
  RedisExpire   int
}

func InitRedis() *RedisConfig {
  err := godotenv.Load()
  if err != nil {
    log.Printf("No .env file found, using system environment variables")
  }

  redis_host := os.Getenv("REDIS_HOST")
  redis_port := os.Getenv("REDIS_PORT")
  redis_password := os.Getenv("REDIS_PASSWORD")
  // .env ដាក់ឈ្មោះវាថា REDIS_DB_NUMBER — ការអាន REDIS_DB តែមួយមុខ
  // ធ្វើឲ្យតម្លៃដែលកំណត់ត្រូវបានរំលង ហើយធ្លាក់ទៅ database ផ្សេងស្ងាត់ៗ
  redis_db := utls.GetenvInt("REDIS_DB_NUMBER", utls.GetenvInt("REDIS_DB", 0))
  redis_exprie := utls.GetenvInt("REDIS_EXPIRE", 60)

  return &RedisConfig{
    RedisHost:     redis_host,
    RedisPort:     redis_port,
    RedisPassword: redis_password,
    RedisDB:       redis_db,
    RedisExpire:   redis_exprie,
  }
}