package database

import (
	"context"
	"log"
	"strconv"

	"github.com/Nobsmoke123/go-backend-api/internals/config"
	"github.com/redis/go-redis/v9"
)

func NewRedisClient(config *config.Config) (*redis.Client, error) {
	db, err := strconv.Atoi(config.RedisDB)

	if err != nil {
		return nil, err
	}

	client := redis.NewClient(
		&redis.Options{
			Addr:     config.RedisAddr,
			Password: config.RedisPassword,
			Username: config.RedisUser,
			DB:       db,
		},
	)

	err = client.Ping(
		context.Background(),
	).Err()

	log.Println("Connected to Redis.")

	return client, err
}
