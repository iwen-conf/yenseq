package controllers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authService "cloudpsi-backend/internal/usecase/auth"
	"github.com/gin-gonic/gin"
)

type stubAuthService struct {
	wechatParams       authService.WechatLoginParams
	wechatResult       *authService.AuthResult
	wechatErr          error
	onePassKeyIdentity authService.OnePassKeyIdentity
	onePassKeyResult   *authService.AuthResult
	onePassKeyErr      error
}

func (s *stubAuthService) Register(context.Context, authService.RegisterParams) (*authService.AuthResult, error) {
	return nil, nil
}

func (s *stubAuthService) Login(context.Context, authService.LoginParams) (*authService.AuthResult, error) {
	return nil, nil
}

func (s *stubAuthService) LoginWithWechatCode(_ context.Context, p authService.WechatLoginParams) (*authService.AuthResult, error) {
	s.wechatParams = p
	return s.wechatResult, s.wechatErr
}

func (s *stubAuthService) BindWechatCode(context.Context, string, authService.WechatLoginParams) (*authService.AuthResult, error) {
	return nil, nil
}

func (s *stubAuthService) SyncOIDCUser(context.Context, authService.OIDCProfile) (*authService.AuthResult, error) {
	return nil, nil
}

func (s *stubAuthService) BindOIDCProfile(context.Context, string, authService.OIDCProfile) (*authService.AuthResult, error) {
	return nil, nil
}

func (s *stubAuthService) SyncOnePassKeyUser(_ context.Context, identity authService.OnePassKeyIdentity) (*authService.AuthResult, error) {
	s.onePassKeyIdentity = identity
	return s.onePassKeyResult, s.onePassKeyErr
}

func TestAuthOptionsReportsOnePassKeyHeader(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	ctrl := &Controllers{}
	router := gin.New()
	router.GET("/auth/options", ctrl.AuthOptions)

	req := httptest.NewRequest(http.MethodGet, "/auth/options", nil)
	req.Header.Set("X-HC-User-ID", "lazycat-user")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"onepasskey_enabled":true`) {
		t.Fatalf("expected onepasskey enabled, body=%s", resp.Body.String())
	}
}

func TestAuthOptionsShowsConfiguredOnePassKeyWithoutHeader(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	ctrl := &Controllers{}
	router := gin.New()
	router.GET("/auth/options", ctrl.AuthOptions)

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/auth/options", nil))

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"onepasskey_enabled":true`) {
		t.Fatalf("expected onepasskey enabled by config, body=%s", resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"onepasskey_available":false`) {
		t.Fatalf("expected onepasskey unavailable without header, body=%s", resp.Body.String())
	}
}

func TestOnePassKeyLoginUsesLazycatHeaders(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	authStub := &stubAuthService{
		onePassKeyResult: &authService.AuthResult{
			AccessToken:         "access-token",
			RefreshToken:        "refresh-token",
			AccessTokenExpires:  3600,
			RefreshTokenExpires: 7200,
			User: authService.CurrentUser{
				ID:           "user-1",
				Status:       "active",
				Email:        "lazycat-user@onepasskey.local",
				Nickname:     "lazycat-user",
				Role:         "admin",
				AuthProvider: "onepasskey",
			},
		},
	}
	ctrl := &Controllers{authService: authStub}
	router := gin.New()
	router.POST("/auth/onepasskey/login", ctrl.OnePassKeyLogin)

	req := httptest.NewRequest(http.MethodPost, "/auth/onepasskey/login", nil)
	req.Header.Set("X-HC-User-ID", "lazycat-user")
	req.Header.Set("X-HC-User-Role", "ADMIN")
	req.Header.Set("X-HC-Device-ID", "device-1")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if authStub.onePassKeyIdentity.UserID != "lazycat-user" ||
		authStub.onePassKeyIdentity.UserRole != "ADMIN" ||
		authStub.onePassKeyIdentity.DeviceID != "device-1" {
		t.Fatalf("unexpected onepasskey identity: %#v", authStub.onePassKeyIdentity)
	}
	if !strings.Contains(resp.Body.String(), `"access_token":"access-token"`) {
		t.Fatalf("expected access token in response, body=%s", resp.Body.String())
	}
}

func TestOnePassKeyLoginRejectsMissingHeader(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	ctrl := &Controllers{authService: &stubAuthService{}}
	router := gin.New()
	router.POST("/auth/onepasskey/login", ctrl.OnePassKeyLogin)

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, httptest.NewRequest(http.MethodPost, "/auth/onepasskey/login", nil))

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"code":"ONEPASSKEY_UNAVAILABLE"`) {
		t.Fatalf("expected ONEPASSKEY_UNAVAILABLE, body=%s", resp.Body.String())
	}
}

func TestWechatLoginUsesCodeAndReturnsTokens(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	authStub := &stubAuthService{
		wechatResult: &authService.AuthResult{
			AccessToken:         "wechat-access",
			RefreshToken:        "wechat-refresh",
			AccessTokenExpires:  3600,
			RefreshTokenExpires: 7200,
			User: authService.CurrentUser{
				ID:           "wechat-user",
				Status:       "active",
				Email:        "openid@wechat.local",
				Nickname:     "微信用户",
				Role:         "warehouse_clerk",
				AuthProvider: "wechat",
			},
		},
	}
	ctrl := &Controllers{authService: authStub}
	router := gin.New()
	router.POST("/auth/wechat/login", ctrl.WechatLogin)

	req := httptest.NewRequest(http.MethodPost, "/auth/wechat/login", strings.NewReader(`{"code":"wx-code"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if authStub.wechatParams.Code != "wx-code" {
		t.Fatalf("expected controller to pass wx-code, got %#v", authStub.wechatParams)
	}
	if !strings.Contains(resp.Body.String(), `"access_token":"wechat-access"`) {
		t.Fatalf("expected access token in response, body=%s", resp.Body.String())
	}
}

func TestWechatLoginReportsDisabled(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	ctrl := &Controllers{authService: &stubAuthService{wechatErr: errors.New("WECHAT_LOGIN_DISABLED")}}
	router := gin.New()
	router.POST("/auth/wechat/login", ctrl.WechatLogin)

	req := httptest.NewRequest(http.MethodPost, "/auth/wechat/login", strings.NewReader(`{"code":"wx-code"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"code":"WECHAT_LOGIN_DISABLED"`) {
		t.Fatalf("expected WECHAT_LOGIN_DISABLED, body=%s", resp.Body.String())
	}
}
