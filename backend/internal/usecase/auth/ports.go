package auth

import "time"

type TokenIssuer interface {
	SignAccessToken(userID string) (string, error)
	SignRefreshToken(userID string) (string, error)
	AccessTokenTTL() time.Duration
	RefreshTokenTTL() time.Duration
}
