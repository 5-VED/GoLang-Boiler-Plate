package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/yourorg/go-boilerplate/internal/config"
	"github.com/yourorg/go-boilerplate/internal/models"
)

// ─── Errors ───────────────────────────────────────────────────────────────────

var (
	ErrInvalidToken   = errors.New("invalid token")
	ErrExpiredToken   = errors.New("token has expired")
	ErrTokenRevoked   = errors.New("token has been revoked")
	ErrTokenNotFound  = errors.New("token not found")
)

// ─── Claims ───────────────────────────────────────────────────────────────────

type Claims struct {
	UserID string      `json:"user_id"`
	Email  string      `json:"email"`
	Role   models.Role `json:"role"`
	Type   string      `json:"type"` // "access" | "refresh"
	jwt.RegisteredClaims
}

// ─── Service ──────────────────────────────────────────────────────────────────

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"` // seconds
}

type Service struct {
	cfg config.JWTConfig
	rdb *redis.Client
}

func NewService(cfg config.JWTConfig, rdb *redis.Client) *Service {
	return &Service{cfg: cfg, rdb: rdb}
}

// GenerateTokenPair creates a fresh access + refresh token pair for a user.
func (s *Service) GenerateTokenPair(ctx context.Context, user *models.User) (*TokenPair, error) {
	accessToken, err := s.generateToken(user, "access", s.cfg.AccessExpiration, s.cfg.AccessSecret)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	refreshToken, err := s.generateToken(user, "refresh", s.cfg.RefreshExpiration, s.cfg.RefreshSecret)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	// Persist refresh token in Redis for revocation support
	key := s.refreshKey(user.ID.String())
	if err := s.rdb.Set(ctx, key, refreshToken, s.cfg.RefreshExpiration).Err(); err != nil {
		return nil, fmt.Errorf("store refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.cfg.AccessExpiration.Seconds()),
	}, nil
}

// ValidateAccessToken parses and validates an access token, returning its claims.
func (s *Service) ValidateAccessToken(tokenStr string) (*Claims, error) {
	return s.validateToken(tokenStr, "access", s.cfg.AccessSecret)
}

// ValidateRefreshToken parses, validates, and checks Redis for a refresh token.
func (s *Service) ValidateRefreshToken(ctx context.Context, tokenStr string) (*Claims, error) {
	claims, err := s.validateToken(tokenStr, "refresh", s.cfg.RefreshSecret)
	if err != nil {
		return nil, err
	}

	// Verify token is still stored (not revoked)
	stored, err := s.rdb.Get(ctx, s.refreshKey(claims.UserID)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, ErrTokenRevoked
	}
	if err != nil {
		return nil, fmt.Errorf("redis get: %w", err)
	}
	if stored != tokenStr {
		return nil, ErrTokenRevoked
	}

	return claims, nil
}

// RevokeRefreshToken deletes the stored refresh token for a user (logout).
func (s *Service) RevokeRefreshToken(ctx context.Context, userID uuid.UUID) error {
	return s.rdb.Del(ctx, s.refreshKey(userID.String())).Err()
}

// BlacklistAccessToken adds an access token to a short-lived blacklist in Redis.
// Useful when you need to immediately invalidate a specific access token.
func (s *Service) BlacklistAccessToken(ctx context.Context, tokenStr string, exp time.Duration) error {
	key := "blacklist:access:" + tokenStr
	return s.rdb.Set(ctx, key, "1", exp).Err()
}

// IsAccessTokenBlacklisted returns true if the token has been explicitly revoked.
func (s *Service) IsAccessTokenBlacklisted(ctx context.Context, tokenStr string) bool {
	key := "blacklist:access:" + tokenStr
	val, err := s.rdb.Exists(ctx, key).Result()
	return err == nil && val > 0
}

// ─── Internals ────────────────────────────────────────────────────────────────

func (s *Service) generateToken(user *models.User, tokenType string, expiry time.Duration, secret string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: user.ID.String(),
		Email:  user.Email,
		Role:   user.Role,
		Type:   tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.cfg.Issuer,
			Subject:   user.ID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(expiry)),
			ID:        uuid.New().String(), // jti — unique per token
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func (s *Service) validateToken(tokenStr, expectedType, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}
	if claims.Type != expectedType {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

func (s *Service) refreshKey(userID string) string {
	return "refresh_token:" + userID
}
