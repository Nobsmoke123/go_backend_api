package services

import (
	"context"
	"errors"
	"time"

	"github.com/Nobsmoke123/go-backend-api/internals/auth"
	"github.com/Nobsmoke123/go-backend-api/internals/models"
	"github.com/Nobsmoke123/go-backend-api/internals/repositories"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepository repositories.UserRepository
	jwtSecret      string
}

func NewAuthService(
	userRepository repositories.UserRepository,
	jwtSecret string,
) *AuthService {
	return &AuthService{
		userRepository: userRepository,
		jwtSecret:      jwtSecret,
	}
}

func (s *AuthService) Register(ctx context.Context, request models.RegisterRequest) (models.User, error) {
	existingUser, err := s.userRepository.FindByEmail(ctx, request.Email)

	if err != nil {
		return models.User{}, err
	}

	if existingUser != nil {
		return models.User{}, errors.New("User already exists.")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(request.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return models.User{}, nil
	}

	user := models.User{
		Email:    request.Email,
		Password: string(hashedPassword),
	}

	return s.userRepository.Create(ctx, user)
}

func (s *AuthService) Login(ctx context.Context, request models.LoginRequest) (string, error) {
	user, err := s.userRepository.FindByEmail(
		ctx,
		request.Email,
	)

	if err != nil {
		return "", err
	}

	if user == nil {
		return "", errors.New("Invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(request.Password),
	)

	if err != nil {
		return "", errors.New("Invalid credentials")
	}

	claims := auth.JWTClaims{
		UserID: user.ID,
		Email: user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(
				time.Now().Add(24 * time.Hour),
			),
			IssuedAt: jwt.NewNumericDate(
				time.Now(),
			),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	tokenString, err := token.SignedString([]byte(s.jwtSecret))

	if err != nil {
		return "", err
	}

	return tokenString, nil
}
