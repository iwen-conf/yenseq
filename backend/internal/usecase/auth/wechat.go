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
	// 1. 调用“strings.TrimSpace”获取或更新“auth.NewWechatMiniProgramManager”的业务数据
	cfg.AppID = strings.TrimSpace(cfg.AppID)
	// 2. 调用“strings.TrimSpace”获取或更新“auth.NewWechatMiniProgramManager”的业务数据
	cfg.AppSecret = strings.TrimSpace(cfg.AppSecret)
	// 3. 调用“strings.TrimSpace”获取或更新“auth.NewWechatMiniProgramManager”的业务数据
	cfg.Endpoint = strings.TrimSpace(cfg.Endpoint)
	// 4. 在“auth.NewWechatMiniProgramManager”中校验业务分支条件
	if cfg.Endpoint == "" {
		cfg.Endpoint = "https://api.weixin.qq.com/sns/jscode2session"
	}
	// 5. 在“auth.NewWechatMiniProgramManager”中校验业务分支条件
	if cfg.Timeout <= 0 {
		cfg.Timeout = 5 * time.Second
	}
	// 6. 返回“auth.NewWechatMiniProgramManager”的业务处理结果
	return &WechatMiniProgramManager{
		cfg:    cfg,
		client: &http.Client{Timeout: cfg.Timeout},
	}
}

func (m *WechatMiniProgramManager) Enabled() bool {
	// 1. 返回“auth.Enabled”的业务处理结果
	return m != nil && m.cfg.AppID != "" && m.cfg.AppSecret != ""
}

func (m *WechatMiniProgramManager) ExchangeCode(ctx context.Context, code string) (WechatSession, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“auth.ExchangeCode”的业务数据
	code = strings.TrimSpace(code)
	// 2. 调用“errors.New”校验“auth.ExchangeCode”的业务前置条件或分支条件
	if code == "" {
		return WechatSession{}, errors.New("INVALID_WECHAT_CODE")
	}
	// 3. 调用“m.Enabled”校验“auth.ExchangeCode”的业务前置条件或分支条件
	if !m.Enabled() {
		return WechatSession{}, ErrWechatLoginDisabled
	}
	// 4. 调用“url.Parse”获取或更新“auth.ExchangeCode”的业务数据
	endpoint, err := url.Parse(m.cfg.Endpoint)
	// 5. 调用“fmt.Errorf”校验“auth.ExchangeCode”的业务前置条件或分支条件
	if err != nil {
		return WechatSession{}, fmt.Errorf("parse wechat endpoint: %w", err)
	}
	// 6. 调用“endpoint.Query”获取或更新“auth.ExchangeCode”的业务数据
	query := endpoint.Query()
	// 7. 调用“query.Set”获取或更新“auth.ExchangeCode”的业务数据
	query.Set("appid", m.cfg.AppID)
	// 8. 调用“query.Set”获取或更新“auth.ExchangeCode”的业务数据
	query.Set("secret", m.cfg.AppSecret)
	// 9. 调用“query.Set”获取或更新“auth.ExchangeCode”的业务数据
	query.Set("js_code", code)
	// 10. 调用“query.Set”获取或更新“auth.ExchangeCode”的业务数据
	query.Set("grant_type", "authorization_code")
	// 11. 调用“query.Encode”获取或更新“auth.ExchangeCode”的业务数据
	endpoint.RawQuery = query.Encode()

	// 12. 调用“http.NewRequestWithContext”获取或更新“auth.ExchangeCode”的业务数据
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	// 13. 在“auth.ExchangeCode”中校验业务分支条件
	if err != nil {
		return WechatSession{}, err
	}
	// 14. 调用“m.client.Do”获取或更新“auth.ExchangeCode”的业务数据
	resp, err := m.client.Do(req)
	// 15. 调用“fmt.Errorf”校验“auth.ExchangeCode”的业务前置条件或分支条件
	if err != nil {
		return WechatSession{}, fmt.Errorf("exchange wechat code: %w", err)
	}
	// 16. 调用“resp.Body.Close”获取或更新“auth.ExchangeCode”的业务数据
	defer resp.Body.Close()

	// 17. 调用“fmt.Errorf”校验“auth.ExchangeCode”的业务前置条件或分支条件
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return WechatSession{}, fmt.Errorf("wechat code exchange http %d", resp.StatusCode)
	}
	// 18. 在“auth.ExchangeCode”中声明业务处理所需数据
	var payload wechatCode2SessionResponse
	// 19. 调用“Decode”校验“auth.ExchangeCode”的业务前置条件或分支条件
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return WechatSession{}, fmt.Errorf("decode wechat code exchange: %w", err)
	}
	// 20. 调用“fmt.Errorf”校验“auth.ExchangeCode”的业务前置条件或分支条件
	if payload.ErrCode != 0 {
		return WechatSession{}, fmt.Errorf("WECHAT_CODE_EXCHANGE_FAILED:%d:%s", payload.ErrCode, payload.ErrMsg)
	}
	// 21. 调用“strings.TrimSpace”校验“auth.ExchangeCode”的业务前置条件或分支条件
	if strings.TrimSpace(payload.OpenID) == "" {
		return WechatSession{}, errors.New("WECHAT_OPENID_MISSING")
	}
	// 22. 调用“strings.TrimSpace”生成并返回“auth.ExchangeCode”的业务处理结果
	return WechatSession{
		OpenID:  strings.TrimSpace(payload.OpenID),
		UnionID: strings.TrimSpace(payload.UnionID),
	}, nil
}
