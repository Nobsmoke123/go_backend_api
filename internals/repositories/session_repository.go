package repositories

import (
	"context"
	"time"
)

type SessionRepository interface {
	StoreRefreshToken(
		ctx context.Context,
		userID int,
		token string,
		expiration time.Duration,
	) error

	ValidateRefreshToken(
		ctx context.Context,
		userID int,
		token string,
	) (bool, error)

	DeleteRefreshToken(
		ctx context.Context,
		userID int,
	) error
}
