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
	// 1. 调用“strings.TrimSpace”获取或更新“wechatnotify.NewWechatAPISender”的业务数据
	cfg.AppID = strings.TrimSpace(cfg.AppID)
	// 2. 调用“strings.TrimSpace”获取或更新“wechatnotify.NewWechatAPISender”的业务数据
	cfg.AppSecret = strings.TrimSpace(cfg.AppSecret)
	// 3. 调用“strings.TrimSpace”获取或更新“wechatnotify.NewWechatAPISender”的业务数据
	cfg.AccessTokenEndpoint = strings.TrimSpace(cfg.AccessTokenEndpoint)
	// 4. 在“wechatnotify.NewWechatAPISender”中校验业务分支条件
	if cfg.AccessTokenEndpoint == "" {
		cfg.AccessTokenEndpoint = defaultAccessTokenEndpoint
	}
	// 5. 调用“strings.TrimSpace”获取或更新“wechatnotify.NewWechatAPISender”的业务数据
	cfg.SubscribeMessageEndpoint = strings.TrimSpace(cfg.SubscribeMessageEndpoint)
	// 6. 在“wechatnotify.NewWechatAPISender”中校验业务分支条件
	if cfg.SubscribeMessageEndpoint == "" {
		cfg.SubscribeMessageEndpoint = defaultSubscribeMessageEndpoint
	}
	// 7. 在“wechatnotify.NewWechatAPISender”中校验业务分支条件
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultAPITimeout
	}
	// 8. 返回“wechatnotify.NewWechatAPISender”的业务处理结果
	return &WechatAPISender{
		cfg:    cfg,
		cache:  cache,
		client: &http.Client{Timeout: cfg.Timeout},
	}
}

func (s *WechatAPISender) Enabled() bool {
	// 1. 返回“wechatnotify.Enabled”的业务处理结果
	return s != nil && s.cfg.AppID != "" && s.cfg.AppSecret != ""
}

func (s *WechatAPISender) SendSubscribeMessage(ctx context.Context, msg SubscribeMessage) error {
	// 1. 调用“s.Enabled”校验“wechatnotify.SendSubscribeMessage”的业务前置条件或分支条件
	if !s.Enabled() {
		return nil
	}
	// 2. 调用“strings.TrimSpace”获取或更新“wechatnotify.SendSubscribeMessage”的业务数据
	msg.ToUser = strings.TrimSpace(msg.ToUser)
	// 3. 调用“strings.TrimSpace”获取或更新“wechatnotify.SendSubscribeMessage”的业务数据
	msg.TemplateID = strings.TrimSpace(msg.TemplateID)
	// 4. 在“wechatnotify.SendSubscribeMessage”中校验业务分支条件
	if msg.ToUser == "" || msg.TemplateID == "" {
		return nil
	}
	// 5. 调用“s.accessTokenWithRetry”获取或更新“wechatnotify.SendSubscribeMessage”的业务数据
	token, err := s.accessTokenWithRetry(ctx, false)
	// 6. 在“wechatnotify.SendSubscribeMessage”中校验业务分支条件
	if err != nil {
		return err
	}
	// 7. 调用“s.postSubscribeMessageWithRetry”遍历并处理“wechatnotify.SendSubscribeMessage”的业务数据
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
	// 8. 返回“wechatnotify.SendSubscribeMessage”的业务处理结果
	return nil
}

func (s *WechatAPISender) accessTokenWithRetry(ctx context.Context, forceRefresh bool) (string, error) {
	// 1. 在“wechatnotify.accessTokenWithRetry”中声明业务处理所需数据
	var lastErr error
	// 2. 调用“s.accessToken”遍历并处理“wechatnotify.accessTokenWithRetry”的业务数据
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
	// 3. 返回“wechatnotify.accessTokenWithRetry”的业务处理结果
	return "", lastErr
}

func (s *WechatAPISender) accessToken(ctx context.Context, forceRefresh bool) (string, error) {
	// 1. 调用“s.cache.GetJSON”校验“wechatnotify.accessToken”的业务前置条件或分支条件
	if !forceRefresh && s.cache != nil {
		var cached accessTokenCacheValue
		if err := s.cache.GetJSON(ctx, s.tokenCacheKey(), &cached); err == nil && strings.TrimSpace(cached.AccessToken) != "" {
			return strings.TrimSpace(cached.AccessToken), nil
		} else if err != nil && !errors.Is(err, ErrTokenCacheMiss) {
			return "", err
		}
	}
	// 2. 调用“json.Marshal”获取或更新“wechatnotify.accessToken”的业务数据
	body, err := json.Marshal(accessTokenRequest{
		GrantType:    "client_credential",
		AppID:        s.cfg.AppID,
		Secret:       s.cfg.AppSecret,
		ForceRefresh: forceRefresh,
	})
	// 3. 在“wechatnotify.accessToken”中校验业务分支条件
	if err != nil {
		return "", err
	}
	// 4. 调用“http.NewRequestWithContext”获取或更新“wechatnotify.accessToken”的业务数据
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.AccessTokenEndpoint, bytes.NewReader(body))
	// 5. 在“wechatnotify.accessToken”中校验业务分支条件
	if err != nil {
		return "", err
	}
	// 6. 调用“req.Header.Set”获取或更新“wechatnotify.accessToken”的业务数据
	req.Header.Set("Content-Type", "application/json")
	// 7. 调用“s.client.Do”获取或更新“wechatnotify.accessToken”的业务数据
	resp, err := s.client.Do(req)
	// 8. 调用“fmt.Errorf”校验“wechatnotify.accessToken”的业务前置条件或分支条件
	if err != nil {
		return "", fmt.Errorf("wechat access token request: %w", err)
	}
	// 9. 调用“resp.Body.Close”获取或更新“wechatnotify.accessToken”的业务数据
	defer resp.Body.Close()
	// 10. 调用“io.Copy”校验“wechatnotify.accessToken”的业务前置条件或分支条件
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, resp.Body)
		return "", httpStatusError{operation: "wechat access token", status: resp.StatusCode}
	}
	// 11. 在“wechatnotify.accessToken”中声明业务处理所需数据
	var payload accessTokenResponse
	// 12. 调用“Decode”校验“wechatnotify.accessToken”的业务前置条件或分支条件
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", fmt.Errorf("decode wechat access token: %w", err)
	}
	// 13. 在“wechatnotify.accessToken”中校验业务分支条件
	if payload.ErrCode != 0 {
		return "", wechatCodeError{operation: "wechat access token", code: payload.ErrCode, msg: payload.ErrMsg}
	}
	// 14. 调用“strings.TrimSpace”获取或更新“wechatnotify.accessToken”的业务数据
	token := strings.TrimSpace(payload.AccessToken)
	// 15. 调用“errors.New”校验“wechatnotify.accessToken”的业务前置条件或分支条件
	if token == "" {
		return "", errors.New("wechat access token missing")
	}
	// 16. 调用“time.Duration”校验“wechatnotify.accessToken”的业务前置条件或分支条件
	if s.cache != nil {
		ttl := time.Duration(payload.ExpiresIn) * time.Second
		if ttl > defaultTokenTTLSkew {
			ttl -= defaultTokenTTLSkew
		}
		if ttl > 0 {
			_ = s.cache.SetJSON(ctx, s.tokenCacheKey(), accessTokenCacheValue{AccessToken: token}, ttl)
		}
	}
	// 17. 返回“wechatnotify.accessToken”的业务处理结果
	return token, nil
}

func (s *WechatAPISender) postSubscribeMessageWithRetry(ctx context.Context, accessToken string, msg SubscribeMessage) (wechatAPIResponse, error) {
	// 1. 在“wechatnotify.postSubscribeMessageWithRetry”中声明业务处理所需数据
	var lastResp wechatAPIResponse
	// 2. 在“wechatnotify.postSubscribeMessageWithRetry”中声明业务处理所需数据
	var lastErr error
	// 3. 调用“s.postSubscribeMessage”遍历并处理“wechatnotify.postSubscribeMessageWithRetry”的业务数据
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
	// 4. 在“wechatnotify.postSubscribeMessageWithRetry”中校验业务分支条件
	if lastErr != nil {
		return wechatAPIResponse{}, lastErr
	}
	// 5. 返回“wechatnotify.postSubscribeMessageWithRetry”的业务处理结果
	return lastResp, nil
}

func (s *WechatAPISender) postSubscribeMessage(ctx context.Context, accessToken string, msg SubscribeMessage) (wechatAPIResponse, error) {
	// 1. 调用“url.Parse”获取或更新“wechatnotify.postSubscribeMessage”的业务数据
	endpoint, err := url.Parse(s.cfg.SubscribeMessageEndpoint)
	// 2. 调用“fmt.Errorf”校验“wechatnotify.postSubscribeMessage”的业务前置条件或分支条件
	if err != nil {
		return wechatAPIResponse{}, fmt.Errorf("parse wechat subscribe endpoint: %w", err)
	}
	// 3. 调用“endpoint.Query”获取或更新“wechatnotify.postSubscribeMessage”的业务数据
	query := endpoint.Query()
	// 4. 调用“query.Set”获取或更新“wechatnotify.postSubscribeMessage”的业务数据
	query.Set("access_token", accessToken)
	// 5. 调用“query.Encode”获取或更新“wechatnotify.postSubscribeMessage”的业务数据
	endpoint.RawQuery = query.Encode()

	// 6. 调用“strings.TrimSpace”获取或更新“wechatnotify.postSubscribeMessage”的业务数据
	payload := subscribeMessageRequest{
		ToUser:           strings.TrimSpace(msg.ToUser),
		TemplateID:       strings.TrimSpace(msg.TemplateID),
		Page:             strings.TrimLeft(strings.TrimSpace(msg.Page), "/"),
		MiniprogramState: firstNonEmpty(strings.TrimSpace(msg.MiniprogramState), "formal"),
		Lang:             firstNonEmpty(strings.TrimSpace(msg.Lang), "zh_CN"),
		Data:             msg.Data,
	}
	// 7. 调用“json.Marshal”获取或更新“wechatnotify.postSubscribeMessage”的业务数据
	body, err := json.Marshal(payload)
	// 8. 在“wechatnotify.postSubscribeMessage”中校验业务分支条件
	if err != nil {
		return wechatAPIResponse{}, err
	}
	// 9. 调用“http.NewRequestWithContext”获取或更新“wechatnotify.postSubscribeMessage”的业务数据
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(body))
	// 10. 在“wechatnotify.postSubscribeMessage”中校验业务分支条件
	if err != nil {
		return wechatAPIResponse{}, err
	}
	// 11. 调用“req.Header.Set”获取或更新“wechatnotify.postSubscribeMessage”的业务数据
	req.Header.Set("Content-Type", "application/json")
	// 12. 调用“s.client.Do”获取或更新“wechatnotify.postSubscribeMessage”的业务数据
	resp, err := s.client.Do(req)
	// 13. 调用“fmt.Errorf”校验“wechatnotify.postSubscribeMessage”的业务前置条件或分支条件
	if err != nil {
		return wechatAPIResponse{}, fmt.Errorf("wechat subscribe message request: %w", err)
	}
	// 14. 调用“resp.Body.Close”获取或更新“wechatnotify.postSubscribeMessage”的业务数据
	defer resp.Body.Close()
	// 15. 调用“io.Copy”校验“wechatnotify.postSubscribeMessage”的业务前置条件或分支条件
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, resp.Body)
		return wechatAPIResponse{}, httpStatusError{operation: "wechat subscribe message", status: resp.StatusCode}
	}
	// 16. 在“wechatnotify.postSubscribeMessage”中声明业务处理所需数据
	var result wechatAPIResponse
	// 17. 调用“Decode”校验“wechatnotify.postSubscribeMessage”的业务前置条件或分支条件
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return wechatAPIResponse{}, fmt.Errorf("decode wechat subscribe message: %w", err)
	}
	// 18. 返回“wechatnotify.postSubscribeMessage”的业务处理结果
	return result, nil
}

type httpStatusError struct {
	operation string
	status    int
}

func (e httpStatusError) Error() string {
	// 1. 调用“fmt.Sprintf”生成并返回“wechatnotify.Error”的业务处理结果
	return fmt.Sprintf("%s http %d", e.operation, e.status)
}

type wechatCodeError struct {
	operation string
	code      int
	msg       string
}

func (e wechatCodeError) Error() string {
	// 1. 调用“fmt.Sprintf”生成并返回“wechatnotify.Error”的业务处理结果
	return fmt.Sprintf("%s failed: %d %s", e.operation, e.code, e.msg)
}

func (s *WechatAPISender) tokenCacheKey() string {
	// 1. 调用“sha1.Sum”获取或更新“wechatnotify.tokenCacheKey”的业务数据
	sum := sha1.Sum([]byte(s.cfg.AppID))
	// 2. 调用“hex.EncodeToString”生成并返回“wechatnotify.tokenCacheKey”的业务处理结果
	return "wechat:access_token:" + hex.EncodeToString(sum[:8])
}

func (s *WechatAPISender) deleteCachedToken(ctx context.Context) error {
	// 1. 在“wechatnotify.deleteCachedToken”中校验业务分支条件
	if s.cache == nil {
		return nil
	}
	// 2. 调用“s.cache.Delete”生成并返回“wechatnotify.deleteCachedToken”的业务处理结果
	return s.cache.Delete(ctx, s.tokenCacheKey())
}

func isAccessTokenInvalid(code int) bool {
	// 1. 在“wechatnotify.isAccessTokenInvalid”中按业务条件选择处理分支
	switch code {
	case 40001, 40014, 41001, 42001:
		return true
	default:
		return false
	}
}

func isRetryableError(err error) bool {
	// 1. 在“wechatnotify.isRetryableError”中声明业务处理所需数据
	var httpErr httpStatusError
	// 2. 调用“errors.As”校验“wechatnotify.isRetryableError”的业务前置条件或分支条件
	if errors.As(err, &httpErr) {
		return httpErr.status >= 500
	}
	// 3. 在“wechatnotify.isRetryableError”中声明业务处理所需数据
	var codeErr wechatCodeError
	// 4. 调用“errors.As”校验“wechatnotify.isRetryableError”的业务前置条件或分支条件
	if errors.As(err, &codeErr) {
		return isRetryableWechatCode(codeErr.code)
	}
	// 5. 返回“wechatnotify.isRetryableError”的业务处理结果
	return true
}

func isRetryableWechatCode(code int) bool {
	// 1. 在“wechatnotify.isRetryableWechatCode”中按业务条件选择处理分支
	switch code {
	case -1, 45009:
		return true
	default:
		return false
	}
}

func sleepBeforeRetry(ctx context.Context, attempt int) bool {
	// 1. 在“wechatnotify.sleepBeforeRetry”中校验业务分支条件
	if attempt >= defaultMaxAttempts-1 {
		return false
	}
	// 2. 调用“time.NewTimer”获取或更新“wechatnotify.sleepBeforeRetry”的业务数据
	timer := time.NewTimer(time.Duration(attempt+1) * 100 * time.Millisecond)
	// 3. 调用“timer.Stop”获取或更新“wechatnotify.sleepBeforeRetry”的业务数据
	defer timer.Stop()
	// 4. 调用“ctx.Done”获取或更新“wechatnotify.sleepBeforeRetry”的业务数据
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
