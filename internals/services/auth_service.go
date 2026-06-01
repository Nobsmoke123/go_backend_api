package services

import (
	"context"
	"errors"
	"time"

	"github.com/Nobsmoke123/go-backend-api/internals/auth"
	"github.com/Nobsmoke123/go-backend-api/internals/events"
	"github.com/Nobsmoke123/go-backend-api/internals/models"
	"github.com/Nobsmoke123/go-backend-api/internals/queues"
	"github.com/Nobsmoke123/go-backend-api/internals/repositories"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepository  repositories.UserRepository
	tokenRepository repositories.TokenRepository
	redis           repositories.SessionRepository
	jwtSecret       string
	queue           queues.RedisQueueInterface
	eventBus        events.EventBusInterface
}

type AuthServiceInterface interface {
	Register(
		ctx context.Context,
		r models.RegisterRequest,
	) (models.User, error)

	Login(
		ctx context.Context,
		r models.LoginRequest,
	) (models.AuthResponse, error)

	generateToken(
		userID int,
		email string,
		tokenType string,
		sessionID string,
		duration time.Duration,
	) (string, error)

	RefreshToken(ctx context.Context, refreshToken string) (models.AuthResponse, error)

	Logout(ctx context.Context, accessToken string, refreshToken string) error
}

func NewAuthService(
	userRepository repositories.UserRepository,
	tokenRepository repositories.TokenRepository,
	redis repositories.SessionRepository,
	queue queues.RedisQueueInterface,
	eventBus events.EventBusInterface,
	jwtSecret string,
) *AuthService {
	return &AuthService{
		userRepository:  userRepository,
		tokenRepository: tokenRepository,
		redis:           redis,
		jwtSecret:       jwtSecret,
		queue:           queue,
		eventBus:        eventBus,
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
		Role:     request.Role,
	}

	created, err := s.userRepository.Create(ctx, user)

	if err != nil {
		return models.User{}, err
	}

	// Publish the event to the event bus.
	// go s.eventBus.Publish(events.Event{
	// 	Type: "user_registered",
	// 	Payload: map[string]interface{}{
	// 		"user_id": created.ID,
	// 		"email":   created.Email,
	// 	},
	// })

	// Send the job to the queue.
	// err = s.queue.Publish(ctx, queues.Job{
	// 	Type: "welcome_email",
	// 	Payload: map[string]interface{}{
	// 		"email": request.Email,
	// 	},
	// })

	// if err != nil {
	// 	log.Printf("The error is: %v", err)
	// }
	return created, nil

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
		return models.AuthResponse{}, errors.New("Invalid credentials - User not found.")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(request.Password),
	)

	if err != nil {
		return models.AuthResponse{}, errors.New("Invalid email or password")
	}

	sessionID := uuid.NewString()

	shortLivedToken, err := s.generateToken(
		user.ID,
		user.Email,
		"access",
		sessionID,
		user.Role,
		5*time.Minute,
	)

	if err != nil {
		return models.AuthResponse{}, err
	}

	longLivedToken, err := s.generateToken(
		user.ID,
		user.Email,
		"refresh",
		sessionID,
		user.Role,
		7*24*time.Hour,
	)

	if err != nil {
		return models.AuthResponse{}, err
	}

	err = s.redis.StoreRefreshToken(
		ctx,
		sessionID,
		longLivedToken,
		7*24*time.Hour,
	)

	if err != nil {
		return models.AuthResponse{}, err
	}

	return models.AuthResponse{
		AccessToken:  shortLivedToken,
		RefreshToken: longLivedToken,
	}, nil
}

func (s *AuthService) generateToken(
	userID int,
	email string,
	tokenType string,
	sessionID string,
	role string,
	duration time.Duration,
) (string, error) {
	claims := auth.JWTClaims{
		UserID:    userID,
		Email:     email,
		TokenType: tokenType,
		SessionID: sessionID,
		Role:      role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(
				time.Now().Add(duration),
			),
			IssuedAt: jwt.NewNumericDate(
				time.Now(),
			),
			ID: uuid.NewString(),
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

func (s *AuthService) RefreshToken(
	ctx context.Context,
	refreshToken string,
) (models.AuthResponse, error) {
	claims := &auth.JWTClaims{}

	token, err := jwt.ParseWithClaims(
		refreshToken,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New(
					"Unexpected signing method",
				)
			}

			return []byte(s.jwtSecret), nil
		},
	)

	if err != nil || !token.Valid {
		return models.AuthResponse{}, errors.New(
			"Invalid refresh token",
		)
	}

	if claims.TokenType != "refresh" {
		return models.AuthResponse{}, errors.New("Invalid token type")
	}

	valid, err := s.redis.ValidateRefreshToken(
		ctx,
		claims.SessionID,
		refreshToken,
	)

	if err != nil {
		return models.AuthResponse{}, err
	}

	if !valid {
		return models.AuthResponse{}, errors.New(
			"Session expired",
		)
	}

	sessionID := uuid.NewString()

	newAccessToken, err := s.generateToken(
		claims.UserID,
		claims.Email,
		"access",
		sessionID,
		claims.Role,
		15*time.Minute,
	)

	if err != nil {
		return models.AuthResponse{}, err
	}

	newRefreshToken, err := s.generateToken(
		claims.UserID,
		claims.Email,
		"refresh",
		sessionID,
		claims.Role,
		7*24*time.Hour,
	)

	if err != nil {
		return models.AuthResponse{}, err
	}

	err = s.redis.StoreRefreshToken(
		ctx,
		claims.SessionID,
		newRefreshToken,
		7*24*time.Hour,
	)

	if err != nil {
		return models.AuthResponse{}, err
	}

	return models.AuthResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, accessToken string, refreshToken string) error {
	claims := auth.JWTClaims{}

	token, err := jwt.ParseWithClaims(
		accessToken,
		claims,
		func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("Unexpected signing method.")
			}

			return []byte(s.jwtSecret), nil
		},
	)

	if err != nil || !token.Valid {
		return errors.New("Invalid token")
	}

	if claims.TokenType != "access" {
		return errors.New("Invalid access token")
	}

	expiration := time.Until(claims.ExpiresAt.Time)

	err = s.tokenRepository.BlacklistToken(
		ctx,
		claims.ID,
		expiration,
	)

	if err != nil {
		return err
	}

	err = s.redis.DeleteRefreshToken(
		ctx,
		claims.SessionID,
	)

	if err != nil {
		return err
	}

	return nil
}