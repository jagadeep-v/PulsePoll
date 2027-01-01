package services

import (
	"context"
	"log"
	"time"

	"pulsepoll/config"
)

func TestRedis() {
	ctx, cancel := context.WithTimeout(
		context.Background(), 10*time.Second,
	)
	defer cancel()

	key := "pulsepoll:test:counter"

	// Store a value
	err := config.RedisClient.Set(
		ctx, key, 0, 5*time.Minute,
	).Err()

	if err != nil {
		log.Println("Redis SET failed:", err)
		return
	}

	log.Println("Redis SET successful!")

	// Increment the value
	count, err := config.RedisClient.Incr(
		ctx, key,
	).Result()

	if err != nil {
		log.Println("Redis INCR failed:", err)
		return
	}

	log.Println("Redis INCR successful:", count)

	// Retrieve the value
	value, err := config.RedisClient.Get(
		ctx, key,
	).Result()

	if err != nil {
		log.Println("Redis GET failed:", err)
		return
	}

	log.Println("Redis GET successful:", value)

	// Delete the test key
	err = config.RedisClient.Del(ctx, key).Err()

	if err != nil {
		log.Println("Redis DEL failed:", err)
		return
	}

	log.Println("Redis DEL successful!")
	log.Println("All Redis tests passed!")
}
