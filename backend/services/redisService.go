package services

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"pulsepoll/config"
	"pulsepoll/models"
)

const pollCacheTTL = 30 * time.Second

func pollCacheKey(pollID string) string {
	return "pulsepoll:poll:" + pollID
}

// Store poll results in Redis
func CachePoll(poll models.Poll) {
	if config.RedisClient == nil {
		return
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 2*time.Second,
	)
	defer cancel()

	data, err := json.Marshal(poll)

	if err != nil {
		log.Println("Poll serialization failed:", err)
		return
	}

	err = config.RedisClient.Set(
		ctx,
		pollCacheKey(poll.ID.Hex()),
		data,
		pollCacheTTL,
	).Err()

	if err != nil {
		log.Println("Redis cache SET failed:", err)
		return
	}

	log.Println("Redis cache SET:", poll.ID.Hex())
}

// Retrieve cached poll results
func GetCachedPoll(pollID string) (*models.Poll, bool) {
	if config.RedisClient == nil {
		return nil, false
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 2*time.Second,
	)
	defer cancel()

	data, err := config.RedisClient.Get(
		ctx,
		pollCacheKey(pollID),
	).Result()

	if err != nil {
		log.Println("Redis cache MISS:", pollID)
		return nil, false
	}

	var poll models.Poll

	if err := json.Unmarshal([]byte(data), &poll); err != nil {
		return nil, false
	}

	log.Println("Redis cache HIT:", pollID)

	return &poll, true
}

// Remove outdated cached poll results
func InvalidatePollCache(pollID string) {
	if config.RedisClient == nil {
		return
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 2*time.Second,
	)
	defer cancel()

	err := config.RedisClient.Del(
		ctx,
		pollCacheKey(pollID),
	).Err()

	if err != nil {
		log.Println("Redis cache DEL failed:", err)
		return
	}

	log.Println("Redis cache invalidated:", pollID)
}

// Test Redis operations
func TestRedis() {
	ctx, cancel := context.WithTimeout(
		context.Background(), 10*time.Second,
	)
	defer cancel()

	key := "pulsepoll:test:counter"

	err := config.RedisClient.Set(
		ctx, key, 0, 5*time.Minute,
	).Err()

	if err != nil {
		log.Println("Redis SET failed:", err)
		return
	}

	count, err := config.RedisClient.Incr(
		ctx, key,
	).Result()

	if err != nil {
		log.Println("Redis INCR failed:", err)
		return
	}

	log.Println("Redis INCR successful:", count)

	value, err := config.RedisClient.Get(
		ctx, key,
	).Result()

	if err != nil {
		log.Println("Redis GET failed:", err)
		return
	}

	log.Println("Redis GET successful:", value)

	err = config.RedisClient.Del(ctx, key).Err()

	if err != nil {
		log.Println("Redis DEL failed:", err)
		return
	}

	log.Println("All Redis tests passed!")
}
