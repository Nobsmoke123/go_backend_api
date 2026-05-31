package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisSessionRepository struct {
	client *redis.Client
}

func NewRedisSessionRepository(client *redis.Client) *RedisSessionRepository {
	return &RedisSessionRepository{
		client: client,
	}
}

func (r *RedisSessionRepository) StoreRefreshToken(
	ctx context.Context,
	sessionID string,
	token string,
	expiration time.Duration,
) error {
	key := fmt.Sprintf("refresh_token:%s", sessionID)

	// r.client.HSet
	return r.client.Set(
		ctx,
		key,
		token,
		expiration,
	).Err()
}

func (r *RedisSessionRepository) ValidateRefreshToken(
	ctx context.Context,
	sessionID string,
	token string,
) (bool, error) {
	key := fmt.Sprintf("refresh_token:%s", sessionID)

	storedToken, err := r.client.Get(ctx, key).Result()

	if err == redis.Nil {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return storedToken == token, nil
}

func (r *RedisSessionRepository) DeleteRefreshToken(
	ctx context.Context,
	sessionID string,
) error {
	key := fmt.Sprintf("refresh_token:%s", sessionID)

	return r.client.Del(ctx, key).Err()
}
