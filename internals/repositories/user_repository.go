package repositories

import (
	"context"

	"github.com/Nobsmoke123/go-backend-api/internals/models"
)

type UserRepository interface {
	Create(ctx context.Context, user models.User) (models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	ListUsers(ctx context.Context) ([]models.User, error)
	GetUser(ctx context.Context, userId int) (models.User, error)
}
