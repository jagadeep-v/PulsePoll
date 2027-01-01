package config

import (
	"context"
	"crypto/tls"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

func ConnectRedis() *redis.Client {
	addr := os.Getenv("REDIS_ADDR")
	username := os.Getenv("REDIS_USERNAME")
	password := os.Getenv("REDIS_PASSWORD")

	if addr == "" || password == "" {
		log.Fatal("Redis environment variables are missing")
	}

	opts := &redis.Options{
		Addr:     addr,
		Username: username,
		Password: password,
		DB:       0,
	}

	if os.Getenv("REDIS_TLS") == "true" {
		opts.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
	}

	RedisClient = redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	_, err := RedisClient.Ping(ctx).Result()

	if err != nil {
		log.Fatal("Redis connection failed: ", err)
	}

	log.Println("Redis connected successfully!")

	return RedisClient
}
