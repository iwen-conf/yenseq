package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

var (
	ErrOIDCDisabled     = errors.New("oidc is not configured")
	ErrOIDCInvalidState = errors.New("oidc state is invalid or expired")
)

type OIDCConfig struct {
	IssuerURL       string
	ClientID        string
	ClientSecret    string
	RedirectURL     string
	Scopes          []string
	FrontendBaseURL string
	StateTTL        time.Duration
}

type Manager struct {
	provider *oidc.Provider
	verifier *oidc.IDTokenVerifier
	cfg      OIDCConfig

	mu     sync.Mutex
	states map[string]oidcState
}

type oidcState struct {
	redirectPath string
	expiresAt    time.Time
}

type oidcClaims struct {
	Subject string `json:"sub"`
	Email   string `json:"email"`
	Name    string `json:"name"`
}

func NewOIDCManager(ctx context.Context, cfg OIDCConfig) (*Manager, error) {
	if strings.TrimSpace(cfg.IssuerURL) == "" || strings.TrimSpace(cfg.ClientID) == "" {
		return nil, nil
	}
	if cfg.StateTTL <= 0 {
		cfg.StateTTL = 10 * time.Minute
	}
	if len(cfg.Scopes) == 0 {
		cfg.Scopes = []string{"openid", "profile", "email"}
	}

	return &Manager{
		cfg:    cfg,
		states: make(map[string]oidcState),
	}, nil
}

func (m *Manager) Enabled() bool {
	return m != nil && strings.TrimSpace(m.cfg.IssuerURL) != "" && strings.TrimSpace(m.cfg.ClientID) != ""
}

func (m *Manager) AuthURL(origin, redirectPath string) (string, error) {
	if !m.Enabled() {
		return "", ErrOIDCDisabled
	}
	if err := m.ensureProvider(context.Background()); err != nil {
		return "", err
	}

	state, err := randomState()
	if err != nil {
		return "", fmt.Errorf("generate oidc state: %w", err)
	}

	redirectPath = strings.TrimSpace(redirectPath)
	if redirectPath == "" {
		redirectPath = "/"
	}

	m.mu.Lock()
	m.gcExpiredLocked(time.Now().UTC())
	m.states[state] = oidcState{
		redirectPath: redirectPath,
		expiresAt:    time.Now().UTC().Add(m.cfg.StateTTL),
	}
	m.mu.Unlock()

	return m.oauthConfig(origin).AuthCodeURL(state, oauth2.AccessTypeOffline), nil
}

func (m *Manager) Exchange(ctx context.Context, origin, state, code string) (OIDCProfile, string, error) {
	if !m.Enabled() {
		return OIDCProfile{}, "", ErrOIDCDisabled
	}
	if err := m.ensureProvider(ctx); err != nil {
		return OIDCProfile{}, "", err
	}

	redirectPath, ok := m.consumeState(strings.TrimSpace(state))
	if !ok {
		return OIDCProfile{}, "", ErrOIDCInvalidState
	}

	token, err := m.oauthConfig(origin).Exchange(ctx, strings.TrimSpace(code))
	if err != nil {
		return OIDCProfile{}, "", fmt.Errorf("exchange oidc code: %w", err)
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || strings.TrimSpace(rawIDToken) == "" {
		return OIDCProfile{}, "", fmt.Errorf("oidc id_token missing from token response")
	}

	idToken, err := m.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return OIDCProfile{}, "", fmt.Errorf("verify oidc token: %w", err)
	}

	var claims oidcClaims
	if err := idToken.Claims(&claims); err != nil {
		return OIDCProfile{}, "", fmt.Errorf("decode oidc claims: %w", err)
	}

	return OIDCProfile{
		Subject: claims.Subject,
		Email:   claims.Email,
		Name:    claims.Name,
	}, redirectPath, nil
}

func (m *Manager) FrontendBaseURL(origin string) string {
	if m == nil {
		return strings.TrimRight(strings.TrimSpace(origin), "/")
	}
	if strings.TrimSpace(m.cfg.FrontendBaseURL) != "" {
		return strings.TrimRight(strings.TrimSpace(m.cfg.FrontendBaseURL), "/")
	}
	return strings.TrimRight(strings.TrimSpace(origin), "/")
}

func (m *Manager) oauthConfig(origin string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     strings.TrimSpace(m.cfg.ClientID),
		ClientSecret: strings.TrimSpace(m.cfg.ClientSecret),
		Endpoint:     m.provider.Endpoint(),
		RedirectURL:  m.callbackURL(origin),
		Scopes:       append([]string(nil), m.cfg.Scopes...),
	}
}

func (m *Manager) ensureProvider(ctx context.Context) error {
	if !m.Enabled() {
		return ErrOIDCDisabled
	}

	m.mu.Lock()
	ready := m.provider != nil && m.verifier != nil
	m.mu.Unlock()
	if ready {
		return nil
	}

	provider, err := oidc.NewProvider(ctx, strings.TrimSpace(m.cfg.IssuerURL))
	if err != nil {
		return fmt.Errorf("load oidc provider: %w", err)
	}
	verifier := provider.Verifier(&oidc.Config{ClientID: strings.TrimSpace(m.cfg.ClientID)})

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.provider == nil {
		m.provider = provider
		m.verifier = verifier
	}
	return nil
}

func (m *Manager) callbackURL(origin string) string {
	if strings.TrimSpace(m.cfg.RedirectURL) != "" {
		return strings.TrimSpace(m.cfg.RedirectURL)
	}
	return strings.TrimRight(strings.TrimSpace(origin), "/") + "/api/v1/auth/oidc/callback"
}

func (m *Manager) consumeState(state string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now().UTC()
	m.gcExpiredLocked(now)

	record, ok := m.states[state]
	if !ok {
		return "", false
	}
	delete(m.states, state)
	if now.After(record.expiresAt) {
		return "", false
	}
	return record.redirectPath, true
}

func (m *Manager) gcExpiredLocked(now time.Time) {
	for key, record := range m.states {
		if now.After(record.expiresAt) {
			delete(m.states, key)
		}
	}
}

func randomState() (string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}
