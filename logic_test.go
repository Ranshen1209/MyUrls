// FILEPATH: /root/CareyWang/MyUrls/logic_test.go

package main

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLongToShortAndShortToLong(t *testing.T) {
	ctx := context.Background()
	originalClient := RedisClient
	defer func() { RedisClient = originalClient }()
	initRedisClient(mockRedisOptions)

	shortKey := "testKey"
	longURL := "https://example.com"
	GetRedisClient().Del(ctx, shortKey)

	err := LongToShort(ctx, &LongToShortOptions{
		ShortKey:   shortKey,
		URL:        longURL,
		expiration: 60 * time.Second,
	})
	assert.NoError(t, err)
	// delete test data from redis
	defer GetRedisClient().Del(ctx, shortKey)

	resultLongURL := ShortToLong(ctx, shortKey)
	assert.Equal(t, longURL, resultLongURL)
}

func TestLongToShortRejectsExistingKey(t *testing.T) {
	ctx := context.Background()
	originalClient := RedisClient
	defer func() { RedisClient = originalClient }()
	initRedisClient(mockRedisOptions)

	shortKey := "testExistingKey"
	longURL := "https://example.com"
	GetRedisClient().Del(ctx, shortKey)
	defer GetRedisClient().Del(ctx, shortKey)

	err := LongToShort(ctx, &LongToShortOptions{
		ShortKey:   shortKey,
		URL:        longURL,
		expiration: 60 * time.Second,
	})
	assert.NoError(t, err)

	err = LongToShort(ctx, &LongToShortOptions{
		ShortKey:   shortKey,
		URL:        "https://example.org",
		expiration: 60 * time.Second,
	})
	assert.ErrorIs(t, err, ErrShortKeyExists)
	assert.Equal(t, longURL, ShortToLong(ctx, shortKey))
}
