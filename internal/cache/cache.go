package cache

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type SemanticCache struct {
	client     *redis.Client
	ttl        time.Duration
	enabled    bool
}

func New(redisURL string, ttlSeconds int, enabled bool) (*SemanticCache, error) {
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("invalid redis URL: %w", err)
	}
	client := redis.NewClient(opt)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		return &SemanticCache{enabled: false}, nil
	}
	return &SemanticCache{
		client:  client,
		ttl:     time.Duration(ttlSeconds) * time.Second,
		enabled: enabled,
	}, nil
}

// Get looks up an exact-match cache entry by hashing the messages.
// For production semantic similarity, replace with a vector similarity search.
func (c *SemanticCache) Get(ctx context.Context, messages any) ([]byte, bool) {
	if !c.enabled || c.client == nil {
		return nil, false
	}
	key := c.hashKey(messages)
	val, err := c.client.Get(ctx, "axon:cache:"+key).Bytes()
	if err != nil {
		return nil, false
	}
	return val, true
}

func (c *SemanticCache) Set(ctx context.Context, messages any, response []byte) error {
	if !c.enabled || c.client == nil {
		return nil
	}
	key := c.hashKey(messages)
	return c.client.Set(ctx, "axon:cache:"+key, response, c.ttl).Err()
}

func (c *SemanticCache) hashKey(v any) string {
	b, _ := json.Marshal(v)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

func (c *SemanticCache) Stats(ctx context.Context) map[string]any {
	if c.client == nil {
		return map[string]any{"enabled": false}
	}
	info, _ := c.client.Info(ctx, "stats").Result()
	keys, _ := c.client.DBSize(ctx).Result()
	_ = info
	return map[string]any{
		"enabled":    c.enabled,
		"total_keys": keys,
	}
}
