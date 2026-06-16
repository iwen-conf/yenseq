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
	bindUserID   string
	expiresAt    time.Time
}

type OIDCExchangeResult struct {
	Profile      OIDCProfile
	RedirectPath string
	BindUserID   string
}

type oidcClaims struct {
	Subject string `json:"sub"`
	Email   string `json:"email"`
	Name    string `json:"name"`
}

func NewOIDCManager(ctx context.Context, cfg OIDCConfig) (*Manager, error) {
	// 1. 调用“strings.TrimSpace”校验“auth.NewOIDCManager”的业务前置条件或分支条件
	if strings.TrimSpace(cfg.IssuerURL) == "" || strings.TrimSpace(cfg.ClientID) == "" {
		return nil, nil
	}
	// 2. 在“auth.NewOIDCManager”中校验业务分支条件
	if cfg.StateTTL <= 0 {
		cfg.StateTTL = 10 * time.Minute
	}
	// 3. 调用“len”校验“auth.NewOIDCManager”的业务前置条件或分支条件
	if len(cfg.Scopes) == 0 {
		cfg.Scopes = []string{"openid", "profile", "email"}
	}

	// 4. 调用“make”生成并返回“auth.NewOIDCManager”的业务处理结果
	return &Manager{
		cfg:    cfg,
		states: make(map[string]oidcState),
	}, nil
}

func (m *Manager) Enabled() bool {
	// 1. 调用“strings.TrimSpace”生成并返回“auth.Enabled”的业务处理结果
	return m != nil && strings.TrimSpace(m.cfg.IssuerURL) != "" && strings.TrimSpace(m.cfg.ClientID) != ""
}

func (m *Manager) AuthURL(origin, redirectPath string) (string, error) {
	return m.authURL(origin, redirectPath, "")
}

func (m *Manager) BindAuthURL(origin, redirectPath, userID string) (string, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return "", fmt.Errorf("missing oidc bind user")
	}
	return m.authURL(origin, redirectPath, userID)
}

func (m *Manager) authURL(origin, redirectPath, bindUserID string) (string, error) {
	// 1. 调用“m.Enabled”校验“auth.AuthURL”的业务前置条件或分支条件
	if !m.Enabled() {
		return "", ErrOIDCDisabled
	}
	// 2. 调用“m.ensureProvider”校验“auth.AuthURL”的业务前置条件或分支条件
	if err := m.ensureProvider(context.Background()); err != nil {
		return "", err
	}

	// 3. 调用“randomState”获取或更新“auth.AuthURL”的业务数据
	state, err := randomState()
	// 4. 调用“fmt.Errorf”校验“auth.AuthURL”的业务前置条件或分支条件
	if err != nil {
		return "", fmt.Errorf("generate oidc state: %w", err)
	}

	// 5. 调用“strings.TrimSpace”获取或更新“auth.AuthURL”的业务数据
	redirectPath = strings.TrimSpace(redirectPath)
	// 6. 在“auth.AuthURL”中校验业务分支条件
	if redirectPath == "" {
		redirectPath = "/"
	}

	// 7. 调用“m.mu.Lock”获取或更新“auth.AuthURL”的业务数据
	m.mu.Lock()
	// 8. 调用“m.gcExpiredLocked”获取或更新“auth.AuthURL”的业务数据
	m.gcExpiredLocked(time.Now().UTC())
	// 9. 调用“Add”获取或更新“auth.AuthURL”的业务数据
	m.states[state] = oidcState{
		redirectPath: redirectPath,
		bindUserID:   strings.TrimSpace(bindUserID),
		expiresAt:    time.Now().UTC().Add(m.cfg.StateTTL),
	}
	// 10. 调用“m.mu.Unlock”获取或更新“auth.AuthURL”的业务数据
	m.mu.Unlock()

	// 11. 调用“AuthCodeURL”生成并返回“auth.AuthURL”的业务处理结果
	return m.oauthConfig(origin).AuthCodeURL(state, oauth2.AccessTypeOffline), nil
}

func (m *Manager) Exchange(ctx context.Context, origin, state, code string) (OIDCProfile, string, error) {
	result, err := m.ExchangeWithState(ctx, origin, state, code)
	if err != nil {
		return OIDCProfile{}, "", err
	}
	return result.Profile, result.RedirectPath, nil
}

func (m *Manager) ExchangeWithState(ctx context.Context, origin, state, code string) (OIDCExchangeResult, error) {
	// 1. 调用“m.Enabled”校验“auth.Exchange”的业务前置条件或分支条件
	if !m.Enabled() {
		return OIDCExchangeResult{}, ErrOIDCDisabled
	}
	// 2. 调用“m.ensureProvider”校验“auth.Exchange”的业务前置条件或分支条件
	if err := m.ensureProvider(ctx); err != nil {
		return OIDCExchangeResult{}, err
	}

	// 3. 调用“m.consumeState”获取或更新“auth.Exchange”的业务数据
	storedState, ok := m.consumeState(strings.TrimSpace(state))
	// 4. 在“auth.Exchange”中校验业务分支条件
	if !ok {
		return OIDCExchangeResult{}, ErrOIDCInvalidState
	}

	// 5. 调用“Exchange”获取或更新“auth.Exchange”的业务数据
	token, err := m.oauthConfig(origin).Exchange(ctx, strings.TrimSpace(code))
	// 6. 调用“fmt.Errorf”校验“auth.Exchange”的业务前置条件或分支条件
	if err != nil {
		return OIDCExchangeResult{}, fmt.Errorf("exchange oidc code: %w", err)
	}

	// 7. 调用“token.Extra”获取或更新“auth.Exchange”的业务数据
	rawIDToken, ok := token.Extra("id_token").(string)
	// 8. 调用“strings.TrimSpace”校验“auth.Exchange”的业务前置条件或分支条件
	if !ok || strings.TrimSpace(rawIDToken) == "" {
		return OIDCExchangeResult{}, fmt.Errorf("oidc id_token missing from token response")
	}

	// 9. 调用“m.verifier.Verify”获取或更新“auth.Exchange”的业务数据
	idToken, err := m.verifier.Verify(ctx, rawIDToken)
	// 10. 调用“fmt.Errorf”校验“auth.Exchange”的业务前置条件或分支条件
	if err != nil {
		return OIDCExchangeResult{}, fmt.Errorf("verify oidc token: %w", err)
	}

	// 11. 在“auth.Exchange”中声明业务处理所需数据
	var claims oidcClaims
	// 12. 调用“idToken.Claims”校验“auth.Exchange”的业务前置条件或分支条件
	if err := idToken.Claims(&claims); err != nil {
		return OIDCExchangeResult{}, fmt.Errorf("decode oidc claims: %w", err)
	}

	// 13. 返回“auth.Exchange”的业务处理结果
	return OIDCExchangeResult{
		Profile: OIDCProfile{
			Subject: claims.Subject,
			Email:   claims.Email,
			Name:    claims.Name,
		},
		RedirectPath: storedState.redirectPath,
		BindUserID:   storedState.bindUserID,
	}, nil
}

func (m *Manager) FrontendBaseURL(origin string) string {
	// 1. 调用“strings.TrimRight”校验“auth.FrontendBaseURL”的业务前置条件或分支条件
	if m == nil {
		return strings.TrimRight(strings.TrimSpace(origin), "/")
	}
	// 2. 调用“strings.TrimSpace”校验“auth.FrontendBaseURL”的业务前置条件或分支条件
	if strings.TrimSpace(m.cfg.FrontendBaseURL) != "" {
		return strings.TrimRight(strings.TrimSpace(m.cfg.FrontendBaseURL), "/")
	}
	// 3. 调用“strings.TrimRight”生成并返回“auth.FrontendBaseURL”的业务处理结果
	return strings.TrimRight(strings.TrimSpace(origin), "/")
}

func (m *Manager) oauthConfig(origin string) *oauth2.Config {
	// 1. 调用“strings.TrimSpace”生成并返回“auth.oauthConfig”的业务处理结果
	return &oauth2.Config{
		ClientID:     strings.TrimSpace(m.cfg.ClientID),
		ClientSecret: strings.TrimSpace(m.cfg.ClientSecret),
		Endpoint:     m.provider.Endpoint(),
		RedirectURL:  m.callbackURL(origin),
		Scopes:       append([]string(nil), m.cfg.Scopes...),
	}
}

func (m *Manager) ensureProvider(ctx context.Context) error {
	// 1. 调用“m.Enabled”校验“auth.ensureProvider”的业务前置条件或分支条件
	if !m.Enabled() {
		return ErrOIDCDisabled
	}

	// 2. 调用“m.mu.Lock”获取或更新“auth.ensureProvider”的业务数据
	m.mu.Lock()
	// 3. 在“auth.ensureProvider”中计算并保存业务中间结果
	ready := m.provider != nil && m.verifier != nil
	// 4. 调用“m.mu.Unlock”获取或更新“auth.ensureProvider”的业务数据
	m.mu.Unlock()
	// 5. 在“auth.ensureProvider”中校验业务分支条件
	if ready {
		return nil
	}

	// 6. 调用“oidc.NewProvider”获取或更新“auth.ensureProvider”的业务数据
	provider, err := oidc.NewProvider(ctx, strings.TrimSpace(m.cfg.IssuerURL))
	// 7. 调用“fmt.Errorf”校验“auth.ensureProvider”的业务前置条件或分支条件
	if err != nil {
		return fmt.Errorf("load oidc provider: %w", err)
	}
	// 8. 调用“provider.Verifier”获取或更新“auth.ensureProvider”的业务数据
	verifier := provider.Verifier(&oidc.Config{ClientID: strings.TrimSpace(m.cfg.ClientID)})

	// 9. 调用“m.mu.Lock”获取或更新“auth.ensureProvider”的业务数据
	m.mu.Lock()
	// 10. 调用“m.mu.Unlock”获取或更新“auth.ensureProvider”的业务数据
	defer m.mu.Unlock()
	// 11. 在“auth.ensureProvider”中校验业务分支条件
	if m.provider == nil {
		m.provider = provider
		m.verifier = verifier
	}
	// 12. 返回“auth.ensureProvider”的业务处理结果
	return nil
}

func (m *Manager) callbackURL(origin string) string {
	// 1. 调用“strings.TrimSpace”校验“auth.callbackURL”的业务前置条件或分支条件
	if strings.TrimSpace(m.cfg.RedirectURL) != "" {
		return strings.TrimSpace(m.cfg.RedirectURL)
	}
	// 2. 调用“strings.TrimRight”生成并返回“auth.callbackURL”的业务处理结果
	return strings.TrimRight(strings.TrimSpace(origin), "/") + "/api/v1/auth/oidc/callback"
}

func (m *Manager) consumeState(state string) (oidcState, bool) {
	// 1. 调用“m.mu.Lock”获取或更新“auth.consumeState”的业务数据
	m.mu.Lock()
	// 2. 调用“m.mu.Unlock”获取或更新“auth.consumeState”的业务数据
	defer m.mu.Unlock()

	// 3. 调用“UTC”获取或更新“auth.consumeState”的业务数据
	now := time.Now().UTC()
	// 4. 调用“m.gcExpiredLocked”获取或更新“auth.consumeState”的业务数据
	m.gcExpiredLocked(now)

	// 5. 在“auth.consumeState”中计算并保存业务中间结果
	record, ok := m.states[state]
	// 6. 在“auth.consumeState”中校验业务分支条件
	if !ok {
		return oidcState{}, false
	}
	// 7. 调用“delete”获取或更新“auth.consumeState”的业务数据
	delete(m.states, state)
	// 8. 调用“now.After”校验“auth.consumeState”的业务前置条件或分支条件
	if now.After(record.expiresAt) {
		return oidcState{}, false
	}
	// 9. 返回“auth.consumeState”的业务处理结果
	return record, true
}

func (m *Manager) gcExpiredLocked(now time.Time) {
	// 1. 调用“now.After”遍历并处理“auth.gcExpiredLocked”的业务数据
	for key, record := range m.states {
		if now.After(record.expiresAt) {
			delete(m.states, key)
		}
	}
}

func randomState() (string, error) {
	// 1. 调用“make”获取或更新“auth.randomState”的业务数据
	raw := make([]byte, 24)
	// 2. 调用“rand.Read”校验“auth.randomState”的业务前置条件或分支条件
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	// 3. 调用“base64.RawURLEncoding.EncodeToString”生成并返回“auth.randomState”的业务处理结果
	return base64.RawURLEncoding.EncodeToString(raw), nil
}
