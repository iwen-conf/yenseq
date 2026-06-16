package wechatnotify

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultAccessTokenEndpoint      = "https://api.weixin.qq.com/cgi-bin/stable_token"
	defaultSubscribeMessageEndpoint = "https://api.weixin.qq.com/cgi-bin/message/subscribe/send"
	defaultAPITimeout               = 5 * time.Second
	defaultTokenTTLSkew             = 5 * time.Minute
	defaultMaxAttempts              = 3
)

type APIConfig struct {
	AppID                    string
	AppSecret                string
	AccessTokenEndpoint      string
	SubscribeMessageEndpoint string
	Timeout                  time.Duration
}

type WechatAPISender struct {
	cfg    APIConfig
	cache  TokenCache
	client *http.Client
}

type accessTokenCacheValue struct {
	AccessToken string `json:"access_token"`
}

type accessTokenRequest struct {
	GrantType    string `json:"grant_type"`
	AppID        string `json:"appid"`
	Secret       string `json:"secret"`
	ForceRefresh bool   `json:"force_refresh"`
}

type accessTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
}

type subscribeMessageRequest struct {
	ToUser           string                   `json:"touser"`
	TemplateID       string                   `json:"template_id"`
	Page             string                   `json:"page,omitempty"`
	MiniprogramState string                   `json:"miniprogram_state,omitempty"`
	Lang             string                   `json:"lang,omitempty"`
	Data             map[string]TemplateValue `json:"data"`
}

type wechatAPIResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

func NewWechatAPISender(cfg APIConfig, cache TokenCache) *WechatAPISender {
	cfg.AppID = strings.TrimSpace(cfg.AppID)
	cfg.AppSecret = strings.TrimSpace(cfg.AppSecret)
	cfg.AccessTokenEndpoint = strings.TrimSpace(cfg.AccessTokenEndpoint)
	if cfg.AccessTokenEndpoint == "" {
		cfg.AccessTokenEndpoint = defaultAccessTokenEndpoint
	}
	cfg.SubscribeMessageEndpoint = strings.TrimSpace(cfg.SubscribeMessageEndpoint)
	if cfg.SubscribeMessageEndpoint == "" {
		cfg.SubscribeMessageEndpoint = defaultSubscribeMessageEndpoint
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultAPITimeout
	}
	return &WechatAPISender{
		cfg:    cfg,
		cache:  cache,
		client: &http.Client{Timeout: cfg.Timeout},
	}
}

func (s *WechatAPISender) Enabled() bool {
	return s != nil && s.cfg.AppID != "" && s.cfg.AppSecret != ""
}

func (s *WechatAPISender) SendSubscribeMessage(ctx context.Context, msg SubscribeMessage) error {
	if !s.Enabled() {
		return nil
	}
	msg.ToUser = strings.TrimSpace(msg.ToUser)
	msg.TemplateID = strings.TrimSpace(msg.TemplateID)
	if msg.ToUser == "" || msg.TemplateID == "" {
		return nil
	}
	token, err := s.accessTokenWithRetry(ctx, false)
	if err != nil {
		return err
	}
	for attempt := 0; attempt < 2; attempt++ {
		resp, err := s.postSubscribeMessageWithRetry(ctx, token, msg)
		if err != nil {
			return err
		}
		if resp.ErrCode == 0 {
			return nil
		}
		if attempt == 0 && isAccessTokenInvalid(resp.ErrCode) {
			_ = s.deleteCachedToken(ctx)
			token, err = s.accessTokenWithRetry(ctx, true)
			if err != nil {
				return err
			}
			continue
		}
		return fmt.Errorf("wechat subscribe message failed: %d %s", resp.ErrCode, resp.ErrMsg)
	}
	return nil
}

func (s *WechatAPISender) accessTokenWithRetry(ctx context.Context, forceRefresh bool) (string, error) {
	var lastErr error
	for attempt := 0; attempt < defaultMaxAttempts; attempt++ {
		token, err := s.accessToken(ctx, forceRefresh)
		if err == nil {
			return token, nil
		}
		lastErr = err
		if !isRetryableError(err) || !sleepBeforeRetry(ctx, attempt) {
			break
		}
	}
	return "", lastErr
}

func (s *WechatAPISender) accessToken(ctx context.Context, forceRefresh bool) (string, error) {
	if !forceRefresh && s.cache != nil {
		var cached accessTokenCacheValue
		if err := s.cache.GetJSON(ctx, s.tokenCacheKey(), &cached); err == nil && strings.TrimSpace(cached.AccessToken) != "" {
			return strings.TrimSpace(cached.AccessToken), nil
		} else if err != nil && !errors.Is(err, ErrTokenCacheMiss) {
			return "", err
		}
	}
	body, err := json.Marshal(accessTokenRequest{
		GrantType:    "client_credential",
		AppID:        s.cfg.AppID,
		Secret:       s.cfg.AppSecret,
		ForceRefresh: forceRefresh,
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.AccessTokenEndpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("wechat access token request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, resp.Body)
		return "", httpStatusError{operation: "wechat access token", status: resp.StatusCode}
	}
	var payload accessTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", fmt.Errorf("decode wechat access token: %w", err)
	}
	if payload.ErrCode != 0 {
		return "", wechatCodeError{operation: "wechat access token", code: payload.ErrCode, msg: payload.ErrMsg}
	}
	token := strings.TrimSpace(payload.AccessToken)
	if token == "" {
		return "", errors.New("wechat access token missing")
	}
	if s.cache != nil {
		ttl := time.Duration(payload.ExpiresIn) * time.Second
		if ttl > defaultTokenTTLSkew {
			ttl -= defaultTokenTTLSkew
		}
		if ttl > 0 {
			_ = s.cache.SetJSON(ctx, s.tokenCacheKey(), accessTokenCacheValue{AccessToken: token}, ttl)
		}
	}
	return token, nil
}

func (s *WechatAPISender) postSubscribeMessageWithRetry(ctx context.Context, accessToken string, msg SubscribeMessage) (wechatAPIResponse, error) {
	var lastResp wechatAPIResponse
	var lastErr error
	for attempt := 0; attempt < defaultMaxAttempts; attempt++ {
		resp, err := s.postSubscribeMessage(ctx, accessToken, msg)
		if err == nil {
			if resp.ErrCode == 0 || !isRetryableWechatCode(resp.ErrCode) {
				return resp, nil
			}
			lastResp = resp
			lastErr = nil
		} else {
			lastErr = err
			if !isRetryableError(err) {
				break
			}
		}
		if !sleepBeforeRetry(ctx, attempt) {
			break
		}
	}
	if lastErr != nil {
		return wechatAPIResponse{}, lastErr
	}
	return lastResp, nil
}

func (s *WechatAPISender) postSubscribeMessage(ctx context.Context, accessToken string, msg SubscribeMessage) (wechatAPIResponse, error) {
	endpoint, err := url.Parse(s.cfg.SubscribeMessageEndpoint)
	if err != nil {
		return wechatAPIResponse{}, fmt.Errorf("parse wechat subscribe endpoint: %w", err)
	}
	query := endpoint.Query()
	query.Set("access_token", accessToken)
	endpoint.RawQuery = query.Encode()

	payload := subscribeMessageRequest{
		ToUser:           strings.TrimSpace(msg.ToUser),
		TemplateID:       strings.TrimSpace(msg.TemplateID),
		Page:             strings.TrimLeft(strings.TrimSpace(msg.Page), "/"),
		MiniprogramState: firstNonEmpty(strings.TrimSpace(msg.MiniprogramState), "formal"),
		Lang:             firstNonEmpty(strings.TrimSpace(msg.Lang), "zh_CN"),
		Data:             msg.Data,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return wechatAPIResponse{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return wechatAPIResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return wechatAPIResponse{}, fmt.Errorf("wechat subscribe message request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, resp.Body)
		return wechatAPIResponse{}, httpStatusError{operation: "wechat subscribe message", status: resp.StatusCode}
	}
	var result wechatAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return wechatAPIResponse{}, fmt.Errorf("decode wechat subscribe message: %w", err)
	}
	return result, nil
}

type httpStatusError struct {
	operation string
	status    int
}

func (e httpStatusError) Error() string {
	return fmt.Sprintf("%s http %d", e.operation, e.status)
}

type wechatCodeError struct {
	operation string
	code      int
	msg       string
}

func (e wechatCodeError) Error() string {
	return fmt.Sprintf("%s failed: %d %s", e.operation, e.code, e.msg)
}

func (s *WechatAPISender) tokenCacheKey() string {
	sum := sha1.Sum([]byte(s.cfg.AppID))
	return "wechat:access_token:" + hex.EncodeToString(sum[:8])
}

func (s *WechatAPISender) deleteCachedToken(ctx context.Context) error {
	if s.cache == nil {
		return nil
	}
	return s.cache.Delete(ctx, s.tokenCacheKey())
}

func isAccessTokenInvalid(code int) bool {
	switch code {
	case 40001, 40014, 41001, 42001:
		return true
	default:
		return false
	}
}

func isRetryableError(err error) bool {
	var httpErr httpStatusError
	if errors.As(err, &httpErr) {
		return httpErr.status >= 500
	}
	var codeErr wechatCodeError
	if errors.As(err, &codeErr) {
		return isRetryableWechatCode(codeErr.code)
	}
	return true
}

func isRetryableWechatCode(code int) bool {
	switch code {
	case -1, 45009:
		return true
	default:
		return false
	}
}

func sleepBeforeRetry(ctx context.Context, attempt int) bool {
	if attempt >= defaultMaxAttempts-1 {
		return false
	}
	timer := time.NewTimer(time.Duration(attempt+1) * 100 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
