package repositories

import (
	"context"
	"time"
)

type SessionRepository interface {
	StoreRefreshToken(
		ctx context.Context,
		sessionID string,
		token string,
		expiration time.Duration,
	) error

	ValidateRefreshToken(
		ctx context.Context,
		sessionID string,
		token string,
	) (bool, error)

	DeleteRefreshToken(
		ctx context.Context,
		sessionID string,
	) error
}
