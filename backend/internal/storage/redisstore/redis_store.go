package redisstore

import (
	"os"
	"strconv"
	
	"github.com/redis/go-redis/v9"
)

func NewClient() *redis.Client {
	addr := os.Getenv("REDIS_ADDR")
	
	if addr == "" {
		addr = "localhost:6379"
	}
	
	dbStr := os.Getenv("REDIS_DB")
	db := 0
	if dbStr != "" {
		if parsed, err := strconv.Atoi(dbStr); err == nil {
			db = parsed
		}
	}
	
	return redis.NewClient(&redis.Options{
		Addr: addr,
		DB:   db,
	})
}
