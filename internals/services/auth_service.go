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
	redis repositories.SessionRepository
	jwtSecret      string
}

func NewAuthService(
	userRepository repositories.UserRepository,
	redis repositories.SessionRepository,
	jwtSecret string,
) *AuthService {
	return &AuthService{
		userRepository: userRepository,
		redis: redis,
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
		return models.User{}, err
	}

	user := models.User{
		Email:    request.Email,
		Password: string(hashedPassword),
	}

	return s.userRepository.Create(ctx, user)
}


func (s *AuthService) Login(ctx context.Context, request models.LoginRequest) (models.AuthResponse, error) {
	user, err := s.userRepository.FindByEmail(
		ctx,
		request.Email,
	)

	if err != nil {
		return models.AuthResponse{}, err
	}

	if user == nil {
		return models.AuthResponse{}, errors.New("Invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(request.Password),
	)

	if err != nil {
		return models.AuthResponse{}, errors.New("Invalid credentials")
	}

	shortLivedToken, err := s.generateToken(
		user.ID,
		user.Email,
		"access",
		15 * time.Minute,
	)

	if err != nil {
		return models.AuthResponse{}, err
	}

	longLivedToken, err := s.generateToken(
		user.ID,
		user.Email,
		"refresh",
		7 * 24 * time.Hour,
	)

	if err != nil {
		return models.AuthResponse{}, err
	}

	err = s.redis.StoreRefreshToken(
		ctx, 
		user.ID, 
		longLivedToken, 
		7 * 24 * time.Hour,
	)

	if err != nil {
		return models.AuthResponse{}, err
	}
	
	return models.AuthResponse{
		AccessToken: shortLivedToken,
		RefreshToken: longLivedToken,
	}, nil
}


func (s *AuthService) generateToken (
	userID int,
	email string,
	tokenType string,
	duration time.Duration,
)(string, error) {
	claims := auth.JWTClaims{
		UserID: userID,
		Email: email,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(
				time.Now().Add(duration),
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
