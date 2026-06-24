package mcpsession

import (
	"context"
	"time"

	authService "cloudpsi-backend/internal/usecase/auth"
)

type Contract interface {
	Login(ctx context.Context, p LoginParams) (*Session, error)
	Refresh(ctx context.Context, sessionID string) (*Session, error)
	Logout(ctx context.Context, sessionID string)
	Access(ctx context.Context, sessionID string) (*Access, error)
}

type LoginParams struct {
	Email    string
	Password string
}

type Session struct {
	ID                    string                  `json:"session_id"`
	User                  authService.CurrentUser `json:"user"`
	AccessTokenExpiresAt  time.Time               `json:"access_token_expires_at"`
	RefreshTokenExpiresAt time.Time               `json:"refresh_token_expires_at"`
	AccessTokenExpiresIn  int64                   `json:"access_token_expires_in,omitempty"`
	RefreshTokenExpiresIn int64                   `json:"refresh_token_expires_in,omitempty"`
}

type Access struct {
	SessionID             string
	User                  authService.CurrentUser
	AccessToken           string
	AccessTokenExpiresAt  time.Time
	RefreshTokenExpiresAt time.Time
}
