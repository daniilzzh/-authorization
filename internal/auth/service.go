package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"myapp/internal/model"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	Register(email, password string) (*model.User, error)
	Login(ctx context.Context, email, password string) (*token, error)
	Refresh(ctx context.Context, refreshToken string) (*token, error)
	Me(ctx context.Context, userID uuid.UUID) (*model.User, error)
	Logout(ctx context.Context, refreshToken string) error
}

type Service struct {
	repo       UserRepository
	jwtSecret  []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

type token struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

type tokenClaims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

func NewService(repo UserRepository, jwtSecret string, accessTTL, refreshTTL time.Duration) *Service {
	return &Service{
		repo:       repo,
		jwtSecret:  []byte(jwtSecret),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

func (s *Service) Register(ctx context.Context, email, password string) (*model.User, error) {
	if email == "" || password == "" {
		return nil, fmt.Errorf("auth.Service.Register: %w", ErrValidation)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("auth.Service.Register hash password: %w", err)
	}
	user := &model.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: string(hash),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (*token, error) {
	u, err := s.repo.UserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	pair, refreshExpiresAt, err := s.generateTokenPair(u.ID)
	if err != nil {
		return nil, fmt.Errorf("auth.Service.Login generate tokens: %w", err)
	}

	if err := s.repo.SaveRefreshToken(ctx, u.ID, hashToken(pair.RefreshToken), refreshExpiresAt); err != nil {
		return nil, fmt.Errorf("auth.Service.Login save refresh token: %w", err)
	}

	return pair, nil
}
func (s *Service) generateTokenPair(userID uuid.UUID) (*token, time.Time, error) {
	accessToken, err := s.generateAccessToken(userID)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("auth.Service.generateTokenPair access: %w", err)
	}

	refreshToken, refreshExpiresAt, err := s.generateRefreshToken(userID)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("auth.Service.generateTokenPair refresh: %w", err)
	}

	return &token{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.accessTTL.Seconds()),
	}, refreshExpiresAt, nil
}

func (s *Service) generateAccessToken(userID uuid.UUID) (string, error) {
	now := time.Now().UTC()
	claims := tokenClaims{
		UserID: userID.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("auth.Service.generateAccessToken sign: %w", err)
	}
	return signed, nil
}

func (s *Service) generateRefreshToken(userID uuid.UUID) (string, time.Time, error) {
	now := time.Now().UTC()
	expiresAt := now.Add(s.refreshTTL)

	claims := tokenClaims{
		UserID: userID.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("auth.Service.generateRefreshToken sign: %w", err)
	}
	return signed, expiresAt, nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *Service) Me(ctx context.Context, userID uuid.UUID) (*model.User, error) {
	return s.repo.UserByID(ctx, userID)
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (*token, error) {
	tokenHash := hashToken(refreshToken)

	rt, err := s.repo.GetRefreshToken(ctx, tokenHash)
	if err != nil {
		return nil, ErrInvalidToken
	}
	if rt.Revoked || time.Now().UTC().After(rt.ExpiresAt) {
		return nil, ErrInvalidToken
	}

	accessToken, err := s.generateAccessToken(rt.UserID)
	if err != nil {
		return nil, fmt.Errorf("auth.Service.Refresh generate access token: %w", err)
	}

	return &token{
		AccessToken: accessToken,
		ExpiresIn:   int64(s.accessTTL.Seconds()),
	}, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	return s.repo.RevokeRefreshToken(ctx, hashToken(refreshToken))
}

func (s *Service) ValidateAccessToken(tokenString string) (uuid.UUID, error) {
	claims := &tokenClaims{}
	parsed, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.jwtSecret, nil
	})
	if err != nil || !parsed.Valid {
		return uuid.Nil, ErrInvalidToken
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil, ErrInvalidToken
	}
	return userID, nil
}
