package mcpsession

import (
	"context"
	"time"
)

type StoredSession struct {
	ID                    string
	UserID                string
	UserEmail             string
	UserNickname          string
	UserRole              string
	UserStatus            string
	UserAuthProvider      string
	AccessToken           string
	RefreshToken          string
	AccessTokenExpiresAt  time.Time
	RefreshTokenExpiresAt time.Time
}

type Store interface {
	Create(ctx context.Context, session *StoredSession) error
	Get(ctx context.Context, id string) (*StoredSession, error)
	UpdateAccessToken(ctx context.Context, id string, token string, expiresAt time.Time) (*StoredSession, error)
	Delete(ctx context.Context, id string) error
}

type TokenManager interface {
	SignAccessToken(userID string) (string, error)
	ParseRefreshToken(token string) (*TokenClaims, error)
	AccessTokenTTL() time.Duration
}

type TokenClaims struct {
	Subject string
}
