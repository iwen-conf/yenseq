package wire

import (
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/infrastructure/support/security"
	sessionService "cloudpsi-backend/internal/usecase/mcpsession"
)

type mcpTokenManager struct {
	jwt *security.JWTService
}

func (m mcpTokenManager) SignAccessToken(userID string) (string, error) {
	if m.jwt == nil {
		return "", errors.New("TOKEN_MANAGER_UNAVAILABLE")
	}
	return m.jwt.SignAccessToken(userID)
}

func (m mcpTokenManager) ParseRefreshToken(token string) (*sessionService.TokenClaims, error) {
	if m.jwt == nil {
		return nil, errors.New("TOKEN_MANAGER_UNAVAILABLE")
	}
	claims, err := m.jwt.ParseRefreshToken(token)
	if err != nil {
		return nil, err
	}
	if claims == nil {
		return nil, nil
	}
	return &sessionService.TokenClaims{Subject: strings.TrimSpace(claims.Subject)}, nil
}

func (m mcpTokenManager) AccessTokenTTL() time.Duration {
	if m.jwt == nil {
		return 0
	}
	return m.jwt.AccessTokenTTL()
}
