package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var ErrWechatLoginDisabled = errors.New("wechat login is not configured")

type WechatMiniProgramConfig struct {
	AppID     string
	AppSecret string
	Endpoint  string
	Timeout   time.Duration
}

type WechatSession struct {
	OpenID  string
	UnionID string
}

type WechatCodeExchanger interface {
	ExchangeCode(ctx context.Context, code string) (WechatSession, error)
	Enabled() bool
}

type WechatMiniProgramManager struct {
	cfg    WechatMiniProgramConfig
	client *http.Client
}

type wechatCode2SessionResponse struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

func NewWechatMiniProgramManager(cfg WechatMiniProgramConfig) *WechatMiniProgramManager {
	cfg.AppID = strings.TrimSpace(cfg.AppID)
	cfg.AppSecret = strings.TrimSpace(cfg.AppSecret)
	cfg.Endpoint = strings.TrimSpace(cfg.Endpoint)
	if cfg.Endpoint == "" {
		cfg.Endpoint = "https://api.weixin.qq.com/sns/jscode2session"
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 5 * time.Second
	}
	return &WechatMiniProgramManager{
		cfg:    cfg,
		client: &http.Client{Timeout: cfg.Timeout},
	}
}

func (m *WechatMiniProgramManager) Enabled() bool {
	return m != nil && m.cfg.AppID != "" && m.cfg.AppSecret != ""
}

func (m *WechatMiniProgramManager) ExchangeCode(ctx context.Context, code string) (WechatSession, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return WechatSession{}, errors.New("INVALID_WECHAT_CODE")
	}
	if !m.Enabled() {
		return WechatSession{}, ErrWechatLoginDisabled
	}
	endpoint, err := url.Parse(m.cfg.Endpoint)
	if err != nil {
		return WechatSession{}, fmt.Errorf("parse wechat endpoint: %w", err)
	}
	query := endpoint.Query()
	query.Set("appid", m.cfg.AppID)
	query.Set("secret", m.cfg.AppSecret)
	query.Set("js_code", code)
	query.Set("grant_type", "authorization_code")
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return WechatSession{}, err
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return WechatSession{}, fmt.Errorf("exchange wechat code: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return WechatSession{}, fmt.Errorf("wechat code exchange http %d", resp.StatusCode)
	}
	var payload wechatCode2SessionResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return WechatSession{}, fmt.Errorf("decode wechat code exchange: %w", err)
	}
	if payload.ErrCode != 0 {
		return WechatSession{}, fmt.Errorf("WECHAT_CODE_EXCHANGE_FAILED:%d:%s", payload.ErrCode, payload.ErrMsg)
	}
	if strings.TrimSpace(payload.OpenID) == "" {
		return WechatSession{}, errors.New("WECHAT_OPENID_MISSING")
	}
	return WechatSession{
		OpenID:  strings.TrimSpace(payload.OpenID),
		UnionID: strings.TrimSpace(payload.UnionID),
	}, nil
}
