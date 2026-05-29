package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisTokenRepository struct {
	client *redis.Client
}

func NewRedisTokenRepository(client *redis.Client) *RedisTokenRepository {
	return &RedisTokenRepository{
		client: client,
	}
}

func (r *RedisTokenRepository) BlacklistToken(ctx context.Context, jti string, expiration time.Duration) error {
	// Create a redis key
	key := fmt.Sprintf(
		"blacklist:%s",
		jti,
	)

	return r.client.Set(
		ctx,
		key,
		"revoked",
		expiration,
	).Err()
}

func (r *RedisTokenRepository) IsBlacklisted(ctx context.Context, jti string) (bool, error) {
	// Create a redis key
	key := fmt.Sprintf(
		"blacklist:%s",
		jti,
	)

	_, err := r.client.Get(ctx, key).Result()

	if err == redis.Nil {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}
