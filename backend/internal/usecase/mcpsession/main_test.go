package mcpsession

import (
	"context"
	"testing"
	"time"

	authService "cloudpsi-backend/internal/usecase/auth"
)

func TestLoginCreatesSessionAndAccessReusesToken(t *testing.T) {
	t.Parallel()

	store := newMemoryTestStore()
	service := New(fakeAuth{}, fakeTokens{}, store)

	session, err := service.Login(context.Background(), LoginParams{Email: "owner@example.test", Password: "secret-password"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if session.ID == "" || session.User.Email != "owner@example.test" {
		t.Fatalf("unexpected session: %+v", session)
	}

	access, err := service.Access(context.Background(), session.ID)
	if err != nil {
		t.Fatalf("access: %v", err)
	}
	if access.AccessToken != "access-token" || access.User.ID != "owner-1" {
		t.Fatalf("unexpected access: %+v", access)
	}
}

func TestAccessRefreshesExpiringToken(t *testing.T) {
	t.Parallel()

	store := newMemoryTestStore()
	service := New(fakeAuth{}, fakeTokens{accessToken: "refreshed-token"}, store)
	session, err := service.Login(context.Background(), LoginParams{Email: "owner@example.test", Password: "secret-password"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	stored, err := store.Get(context.Background(), session.ID)
	if err != nil {
		t.Fatalf("get session: %v", err)
	}
	stored.AccessTokenExpiresAt = time.Now().UTC().Add(time.Second)
	if err := store.Create(context.Background(), stored); err != nil {
		t.Fatalf("update fixture session: %v", err)
	}

	access, err := service.Access(context.Background(), session.ID)
	if err != nil {
		t.Fatalf("access: %v", err)
	}
	if access.AccessToken != "refreshed-token" {
		t.Fatalf("expected refreshed token, got %q", access.AccessToken)
	}
}

func TestLogoutDeletesSession(t *testing.T) {
	t.Parallel()

	service := New(fakeAuth{}, fakeTokens{}, newMemoryTestStore())
	session, err := service.Login(context.Background(), LoginParams{Email: "owner@example.test", Password: "secret-password"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	service.Logout(context.Background(), session.ID)
	if _, err := service.Access(context.Background(), session.ID); err != ErrSessionNotFound {
		t.Fatalf("expected ErrSessionNotFound, got %v", err)
	}
}

type fakeAuth struct{}

func (fakeAuth) Register(context.Context, authService.RegisterParams) (*authService.AuthResult, error) {
	return nil, nil
}

func (fakeAuth) Login(_ context.Context, p authService.LoginParams) (*authService.AuthResult, error) {
	return &authService.AuthResult{
		AccessToken:         "access-token",
		RefreshToken:        "refresh-token",
		AccessTokenExpires:  int64(time.Hour.Seconds()),
		RefreshTokenExpires: int64((24 * time.Hour).Seconds()),
		User: authService.CurrentUser{
			ID:       "owner-1",
			Status:   "active",
			Email:    p.Email,
			Nickname: "Owner",
			Role:     "owner",
		},
	}, nil
}

func (fakeAuth) LoginWithWechatCode(context.Context, authService.WechatLoginParams) (*authService.AuthResult, error) {
	return nil, nil
}

func (fakeAuth) BindWechatCode(context.Context, string, authService.WechatLoginParams) (*authService.AuthResult, error) {
	return nil, nil
}

func (fakeAuth) SyncOIDCUser(context.Context, authService.OIDCProfile) (*authService.AuthResult, error) {
	return nil, nil
}

func (fakeAuth) BindOIDCProfile(context.Context, string, authService.OIDCProfile) (*authService.AuthResult, error) {
	return nil, nil
}

func (fakeAuth) SyncOnePassKeyUser(context.Context, authService.OnePassKeyIdentity) (*authService.AuthResult, error) {
	return nil, nil
}

type fakeTokens struct {
	accessToken string
}

func (t fakeTokens) SignAccessToken(string) (string, error) {
	if t.accessToken != "" {
		return t.accessToken, nil
	}
	return "access-token", nil
}

func (fakeTokens) ParseRefreshToken(string) (*TokenClaims, error) {
	return &TokenClaims{Subject: "owner-1"}, nil
}

func (fakeTokens) AccessTokenTTL() time.Duration {
	return time.Hour
}

type memoryTestStore struct {
	items map[string]*StoredSession
}

func newMemoryTestStore() *memoryTestStore {
	return &memoryTestStore{items: map[string]*StoredSession{}}
}

func (s *memoryTestStore) Create(_ context.Context, session *StoredSession) error {
	copy := *session
	s.items[session.ID] = &copy
	return nil
}

func (s *memoryTestStore) Get(_ context.Context, id string) (*StoredSession, error) {
	session := s.items[id]
	if session == nil {
		return nil, nil
	}
	copy := *session
	return &copy, nil
}

func (s *memoryTestStore) UpdateAccessToken(_ context.Context, id string, token string, expiresAt time.Time) (*StoredSession, error) {
	session := s.items[id]
	if session == nil {
		return nil, nil
	}
	session.AccessToken = token
	session.AccessTokenExpiresAt = expiresAt
	copy := *session
	return &copy, nil
}

func (s *memoryTestStore) Delete(_ context.Context, id string) error {
	delete(s.items, id)
	return nil
}
