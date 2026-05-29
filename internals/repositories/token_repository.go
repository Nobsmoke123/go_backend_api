package repositories

import (
	"context"
	"time"
)

type TokenRepository interface {
	BlacklistToken(ctx context.Context, jti string, expiration time.Duration) error
	IsBlacklisted(ctx context.Context, jti string) (bool, error)
}
