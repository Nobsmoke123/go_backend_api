package services

import (
	"context"

	"github.com/Nobsmoke123/go-backend-api/internals/models"
	"github.com/Nobsmoke123/go-backend-api/internals/repositories"
)

type UserService struct {
	userRepository repositories.UserRepository
}

func NewUserService(userRepository repositories.UserRepository) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

func (u *UserService) ListUsers(ctx context.Context) ([]models.User, error) {
	return u.userRepository.ListUsers(ctx)
}

func (u *UserService) GetUser(ctx context.Context, userId int) (models.User, error) {
	return u.userRepository.GetUser(ctx, userId)
}
