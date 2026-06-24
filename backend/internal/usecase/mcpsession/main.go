package mcpsession

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	authService "cloudpsi-backend/internal/usecase/auth"
)

const refreshSkew = 30 * time.Second

type Service struct {
	auth   authService.Contract
	tokens TokenManager
	store  Store
}

func New(auth authService.Contract, tokens TokenManager, store Store) Contract {
	return &Service{auth: auth, tokens: tokens, store: store}
}

func (s *Service) Login(ctx context.Context, p LoginParams) (*Session, error) {
	email := strings.TrimSpace(p.Email)
	if email == "" || p.Password == "" {
		return nil, ErrEmailAndPasswordNeeded
	}
	if s.auth == nil {
		return nil, ErrAuthUnavailable
	}
	if s.store == nil {
		return nil, ErrSessionStoreMissing
	}

	result, err := s.auth.Login(ctx, authService.LoginParams{Email: email, Password: p.Password})
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, ErrAuthFailed
	}
	if strings.TrimSpace(result.AccessToken) == "" || strings.TrimSpace(result.RefreshToken) == "" {
		return nil, ErrTokenUnavailable
	}

	id, err := newSessionID()
	if err != nil {
		return nil, ErrSessionCreateFailed
	}
	now := time.Now().UTC()
	stored := &StoredSession{
		ID:                    id,
		UserID:                result.User.ID,
		UserEmail:             result.User.Email,
		UserNickname:          result.User.Nickname,
		UserRole:              result.User.Role,
		UserStatus:            result.User.Status,
		UserAuthProvider:      result.User.AuthProvider,
		AccessToken:           strings.TrimSpace(result.AccessToken),
		RefreshToken:          strings.TrimSpace(result.RefreshToken),
		AccessTokenExpiresAt:  now.Add(time.Duration(result.AccessTokenExpires) * time.Second),
		RefreshTokenExpiresAt: now.Add(time.Duration(result.RefreshTokenExpires) * time.Second),
	}
	if err := s.store.Create(ctx, stored); err != nil {
		return nil, err
	}
	session := sessionFromStored(stored)
	session.AccessTokenExpiresIn = result.AccessTokenExpires
	session.RefreshTokenExpiresIn = result.RefreshTokenExpires
	return session, nil
}

func (s *Service) Refresh(ctx context.Context, sessionID string) (*Session, error) {
	stored, err := s.refresh(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	return sessionFromStored(stored), nil
}

func (s *Service) Logout(ctx context.Context, sessionID string) {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" || s.store == nil {
		return
	}
	_ = s.store.Delete(ctx, sessionID)
}

func (s *Service) Access(ctx context.Context, sessionID string) (*Access, error) {
	stored, err := s.get(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if time.Now().UTC().After(stored.RefreshTokenExpiresAt) {
		_ = s.store.Delete(ctx, stored.ID)
		return nil, ErrSessionExpired
	}
	if time.Until(stored.AccessTokenExpiresAt) <= refreshSkew {
		stored, err = s.refresh(ctx, stored.ID)
		if err != nil {
			return nil, err
		}
	}
	return &Access{
		SessionID:             stored.ID,
		User:                  userFromStored(stored),
		AccessToken:           strings.TrimSpace(stored.AccessToken),
		AccessTokenExpiresAt:  stored.AccessTokenExpiresAt,
		RefreshTokenExpiresAt: stored.RefreshTokenExpiresAt,
	}, nil
}

func (s *Service) get(ctx context.Context, sessionID string) (*StoredSession, error) {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return nil, ErrSessionIDRequired
	}
	if s.store == nil {
		return nil, ErrSessionStoreMissing
	}
	stored, err := s.store.Get(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if stored == nil {
		return nil, ErrSessionNotFound
	}
	return stored, nil
}

func (s *Service) refresh(ctx context.Context, sessionID string) (*StoredSession, error) {
	stored, err := s.get(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if s.tokens == nil {
		return nil, ErrTokenManagerMissing
	}
	if time.Now().UTC().After(stored.RefreshTokenExpiresAt) {
		_ = s.store.Delete(ctx, stored.ID)
		return nil, ErrSessionExpired
	}
	claims, err := s.tokens.ParseRefreshToken(stored.RefreshToken)
	if err != nil || claims == nil || strings.TrimSpace(claims.Subject) == "" {
		_ = s.store.Delete(ctx, stored.ID)
		return nil, ErrSessionExpired
	}
	access, err := s.tokens.SignAccessToken(strings.TrimSpace(claims.Subject))
	if err != nil {
		return nil, ErrTokenRefreshFailed
	}
	updated, err := s.store.UpdateAccessToken(ctx, stored.ID, access, time.Now().UTC().Add(s.tokens.AccessTokenTTL()))
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, ErrSessionNotFound
	}
	return updated, nil
}

func sessionFromStored(stored *StoredSession) *Session {
	if stored == nil {
		return nil
	}
	return &Session{
		ID:                    stored.ID,
		User:                  userFromStored(stored),
		AccessTokenExpiresAt:  stored.AccessTokenExpiresAt,
		RefreshTokenExpiresAt: stored.RefreshTokenExpiresAt,
	}
}

func userFromStored(stored *StoredSession) authService.CurrentUser {
	if stored == nil {
		return authService.CurrentUser{}
	}
	return authService.CurrentUser{
		ID:           stored.UserID,
		Status:       stored.UserStatus,
		Email:        stored.UserEmail,
		Nickname:     stored.UserNickname,
		Role:         stored.UserRole,
		AuthProvider: stored.UserAuthProvider,
	}
}

func newSessionID() (string, error) {
	var raw [24]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return "mcp_" + hex.EncodeToString(raw[:]), nil
}
