package main

import (
	"context"
	"os"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

var mockRedisOptions = &redis.Options{
	Addr:     testRedisAddr(),
	Password: "",
	DB:       0,
}

func testRedisAddr() string {
	if addr := os.Getenv("MYURLS_REDIS_CONN"); addr != "" {
		return addr
	}
	return "localhost:6379"
}

func TestGetRedisClient(t *testing.T) {
	originalClient := RedisClient
	RedisClient = nil
	defer func() { RedisClient = originalClient }()

	client := GetRedisClient()
	assert.Nil(t, client)

	initRedisClient(mockRedisOptions)
	client = GetRedisClient()
	assert.NotNil(t, client)

	// Test redis exec commands and response
	ctx := context.Background()
	rs := client.Ping(ctx)
	assert.Nil(t, rs.Err())
	assert.Equal(t, "PONG", rs.Val())

	rsCmd := GetRedisClient().Do(ctx, "dbsize")
	assert.Nil(t, rsCmd.Err())
}

func BenchmarkGetRedisClient(b *testing.B) {
	initRedisClient(mockRedisOptions)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GetRedisClient().Get(context.Background(), "key")
	}
}
