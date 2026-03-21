package auth

import "context"

type Contract interface {
	Register(ctx context.Context, p RegisterParams) (*AuthResult, error)
	Login(ctx context.Context, p LoginParams) (*AuthResult, error)
	SyncOIDCUser(ctx context.Context, profile OIDCProfile) (*AuthResult, error)
}

type RegisterParams struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

type LoginParams struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type OIDCProfile struct {
	Subject string
	Email   string
	Name    string
}

type AuthResult struct {
	AccessToken         string
	RefreshToken        string
	AccessTokenExpires  int64
	RefreshTokenExpires int64
	User                CurrentUser
}

type CurrentUser struct {
	ID           string `json:"id"`
	Status       string `json:"status"`
	Email        string `json:"email"`
	Nickname     string `json:"nickname"`
	Role         string `json:"role"`
	AuthProvider string `json:"auth_provider,omitempty"`
	OIDCSubject  string `json:"oidc_subject,omitempty"`
	CreatedAt    string `json:"created_at"`
}
