package wechatnotify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	cacheinfra "cloudpsi-backend/internal/infrastructure/support/cache"
	cachememory "cloudpsi-backend/internal/infrastructure/support/cache/memory"
)

type testTokenCacheAdapter struct {
	cache cacheinfra.Contract
}

func (a testTokenCacheAdapter) GetJSON(ctx context.Context, key string, dst any) error {
	err := a.cache.GetJSON(ctx, key, dst)
	if err == cacheinfra.ErrCacheMiss {
		return ErrTokenCacheMiss
	}
	return err
}

func (a testTokenCacheAdapter) SetJSON(ctx context.Context, key string, value any, ttl time.Duration) error {
	return a.cache.SetJSON(ctx, key, value, ttl)
}

func (a testTokenCacheAdapter) Delete(ctx context.Context, keys ...string) error {
	return a.cache.Delete(ctx, keys...)
}

func TestWechatAPISenderCachesTokenAndSendsSubscribeMessage(t *testing.T) {
	t.Parallel()

	tokenRequests := 0
	sendRequests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			tokenRequests++
			var req accessTokenRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatalf("decode token request: %v", err)
			}
			if req.AppID != "app-id" || req.Secret != "secret" || req.GrantType != "client_credential" {
				t.Fatalf("unexpected token request: %+v", req)
			}
			_, _ = w.Write([]byte(`{"access_token":"token-1","expires_in":7200}`))
		case "/send":
			sendRequests++
			if got := r.URL.Query().Get("access_token"); got != "token-1" {
				t.Fatalf("expected access token query, got %q", got)
			}
			var req subscribeMessageRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatalf("decode send request: %v", err)
			}
			if req.ToUser != "openid-1" || req.TemplateID != "tpl-1" || req.Page != "packages/workflow/detail/index?id=task-1" {
				t.Fatalf("unexpected send request: %+v", req)
			}
			_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	cacheSvc, err := cacheinfra.NewService(cachememory.NewEngine(0), "test", 0)
	if err != nil {
		t.Fatalf("new cache: %v", err)
	}
	defer cacheSvc.Close()
	sender := NewWechatAPISender(APIConfig{
		AppID:                    "app-id",
		AppSecret:                "secret",
		AccessTokenEndpoint:      server.URL + "/token",
		SubscribeMessageEndpoint: server.URL + "/send",
	}, testTokenCacheAdapter{cache: cacheSvc})

	for i := 0; i < 2; i++ {
		err := sender.SendSubscribeMessage(context.Background(), SubscribeMessage{
			ToUser:     "openid-1",
			TemplateID: "tpl-1",
			Page:       "/packages/workflow/detail/index?id=task-1",
			Data:       map[string]TemplateValue{"thing1": {Value: "审批"}},
		})
		if err != nil {
			t.Fatalf("send subscribe message: %v", err)
		}
	}
	if tokenRequests != 1 {
		t.Fatalf("expected cached token to be reused, token requests=%d", tokenRequests)
	}
	if sendRequests != 2 {
		t.Fatalf("expected two send requests, got %d", sendRequests)
	}
}

func TestWechatAPISenderRefreshesInvalidToken(t *testing.T) {
	t.Parallel()

	tokenRequests := 0
	sendTokens := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			tokenRequests++
			_, _ = w.Write([]byte(`{"access_token":"token-` + string(rune('0'+tokenRequests)) + `","expires_in":7200}`))
		case "/send":
			token := r.URL.Query().Get("access_token")
			sendTokens = append(sendTokens, token)
			if len(sendTokens) == 1 {
				_, _ = w.Write([]byte(`{"errcode":40001,"errmsg":"invalid credential"}`))
				return
			}
			_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	cacheSvc, err := cacheinfra.NewService(cachememory.NewEngine(0), "test", 0)
	if err != nil {
		t.Fatalf("new cache: %v", err)
	}
	defer cacheSvc.Close()
	sender := NewWechatAPISender(APIConfig{
		AppID:                    "app-id",
		AppSecret:                "secret",
		AccessTokenEndpoint:      server.URL + "/token",
		SubscribeMessageEndpoint: server.URL + "/send",
	}, testTokenCacheAdapter{cache: cacheSvc})

	err = sender.SendSubscribeMessage(context.Background(), SubscribeMessage{
		ToUser:     "openid-1",
		TemplateID: "tpl-1",
		Data:       map[string]TemplateValue{"thing1": {Value: "审批"}},
	})
	if err != nil {
		t.Fatalf("send subscribe message: %v", err)
	}
	if tokenRequests != 2 || strings.Join(sendTokens, ",") != "token-1,token-2" {
		t.Fatalf("expected token refresh, tokenRequests=%d sendTokens=%v", tokenRequests, sendTokens)
	}
}

func TestWechatAPISenderRetriesTransientSendFailures(t *testing.T) {
	t.Parallel()

	sendRequests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			_, _ = w.Write([]byte(`{"access_token":"token-1","expires_in":7200}`))
		case "/send":
			sendRequests++
			if sendRequests == 1 {
				w.WriteHeader(http.StatusBadGateway)
				_, _ = w.Write([]byte(`bad gateway`))
				return
			}
			_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	cacheSvc, err := cacheinfra.NewService(cachememory.NewEngine(0), "test", 0)
	if err != nil {
		t.Fatalf("new cache: %v", err)
	}
	defer cacheSvc.Close()
	sender := NewWechatAPISender(APIConfig{
		AppID:                    "app-id",
		AppSecret:                "secret",
		AccessTokenEndpoint:      server.URL + "/token",
		SubscribeMessageEndpoint: server.URL + "/send",
	}, testTokenCacheAdapter{cache: cacheSvc})

	err = sender.SendSubscribeMessage(context.Background(), SubscribeMessage{
		ToUser:     "openid-1",
		TemplateID: "tpl-1",
		Data:       map[string]TemplateValue{"thing1": {Value: "审批"}},
	})
	if err != nil {
		t.Fatalf("expected retry to recover, got %v", err)
	}
	if sendRequests != 2 {
		t.Fatalf("expected one retry, got %d send requests", sendRequests)
	}
}

func TestWechatAPISenderDoesNotRetryPermanentTemplateErrors(t *testing.T) {
	t.Parallel()

	sendRequests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			_, _ = w.Write([]byte(`{"access_token":"token-1","expires_in":7200}`))
		case "/send":
			sendRequests++
			_, _ = w.Write([]byte(`{"errcode":43101,"errmsg":"user refuse to accept the msg"}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	cacheSvc, err := cacheinfra.NewService(cachememory.NewEngine(0), "test", 0)
	if err != nil {
		t.Fatalf("new cache: %v", err)
	}
	defer cacheSvc.Close()
	sender := NewWechatAPISender(APIConfig{
		AppID:                    "app-id",
		AppSecret:                "secret",
		AccessTokenEndpoint:      server.URL + "/token",
		SubscribeMessageEndpoint: server.URL + "/send",
	}, testTokenCacheAdapter{cache: cacheSvc})

	err = sender.SendSubscribeMessage(context.Background(), SubscribeMessage{
		ToUser:     "openid-1",
		TemplateID: "tpl-1",
		Data:       map[string]TemplateValue{"thing1": {Value: "审批"}},
	})
	if err == nil || !strings.Contains(err.Error(), "43101") {
		t.Fatalf("expected permanent wechat error, got %v", err)
	}
	if sendRequests != 1 {
		t.Fatalf("expected no retry for permanent error, got %d send requests", sendRequests)
	}
}
