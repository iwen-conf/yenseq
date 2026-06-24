package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	mcpsessionmemory "cloudpsi-backend/internal/infrastructure/support/mcpsession/memory"
	authService "cloudpsi-backend/internal/usecase/auth"
	mcpsessionService "cloudpsi-backend/internal/usecase/mcpsession"
	"github.com/gin-gonic/gin"
)

func TestMCPListsCloudPSITools(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	ctrl := &Controllers{}
	router := gin.New()
	router.POST("/mcp", ctrl.HandleMCP)

	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), "cloudpsi_login") || !strings.Contains(resp.Body.String(), "cloudpsi_api_call") || !strings.Contains(resp.Body.String(), "cloudpsi_ai_query") || !strings.Contains(resp.Body.String(), "cloudpsi_backup_manifest") {
		t.Fatalf("expected CloudPSI MCP tools, got %s", resp.Body.String())
	}
}

func TestMCPInfoEndpointSupportsHTTPProbe(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	ctrl := &Controllers{}
	router := gin.New()
	router.GET("/mcp", ctrl.HandleMCPInfo)
	router.OPTIONS("/mcp", ctrl.HandleMCPOptions)

	req := httptest.NewRequest(http.MethodGet, "/mcp?view=default", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"transport":"streamable-http"`) || !strings.Contains(resp.Body.String(), "cloudpsi_login") {
		t.Fatalf("expected MCP metadata response, got %s", resp.Body.String())
	}

	req = httptest.NewRequest(http.MethodOptions, "/mcp?view=default", nil)
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d, body=%s", resp.Code, resp.Body.String())
	}
}

func TestMCPLoginCreatesReusableSession(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	ctrl := &Controllers{mcpSessionService: newTestMCPSessionService()}
	router := gin.New()
	router.POST("/mcp", ctrl.HandleMCP)

	req := httptest.NewRequest(
		http.MethodPost,
		"/mcp",
		bytes.NewBufferString(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"cloudpsi_login","arguments":{"email":"owner@example.test","password":"secret-password"}}}`),
	)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	var payload struct {
		Result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		} `json:"result"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Result.IsError || len(payload.Result.Content) != 1 {
		t.Fatalf("unexpected MCP result: %+v body=%s", payload.Result, resp.Body.String())
	}
	if !strings.Contains(payload.Result.Content[0].Text, `"session_id"`) || !strings.Contains(payload.Result.Content[0].Text, `owner@example.test`) {
		t.Fatalf("expected session response, got %s", payload.Result.Content[0].Text)
	}
}

func TestMCPAPICallUsesStoredSessionToken(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	sessionService := newTestMCPSessionService()
	session, err := sessionService.Login(context.Background(), mcpsessionService.LoginParams{Email: "owner@example.test", Password: "secret-password"})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	ctrl := &Controllers{mcpSessionService: sessionService}
	router := gin.New()
	router.POST("/api/v1/mcp", ctrl.HandleMCP)
	router.GET("/api/v1/probe", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"seen_auth": ctx.GetHeader("Authorization"), "keyword": ctx.Query("keyword")})
	})
	server := httptest.NewServer(router)
	defer server.Close()

	body := `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"cloudpsi_api_call","arguments":{"session_id":"` + session.ID + `","path":"/probe","query":{"keyword":"sku-1"}}}}`
	req, err := http.NewRequest(http.MethodPost, server.URL+"/api/v1/mcp", bytes.NewBufferString(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("call mcp: %v", err)
	}
	defer resp.Body.Close()
	payload, err := ioReadAllString(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.StatusCode, payload)
	}
	if !strings.Contains(payload, "Bearer access-token") || !strings.Contains(payload, "sku-1") {
		t.Fatalf("expected proxied API response, got %s", payload)
	}
}

func TestMCPBackupManifestToolReturnsContent(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db, _ := openFileControllerTestDB(t)
	uploadDir := t.TempDir()
	seedOwnerAndSeller(t, db)
	seedReferencedSettlementAttachment(t, db, uploadDir)
	ctrl := newBackupController(t, db, uploadDir)
	sessionService := newTestMCPSessionService()
	session, err := sessionService.Login(context.Background(), mcpsessionService.LoginParams{Email: "owner@example.test", Password: "secret-password"})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	ctrl.mcpSessionService = sessionService
	router := gin.New()
	router.POST("/mcp", ctrl.HandleMCP)

	req := httptest.NewRequest(
		http.MethodPost,
		"/mcp",
		bytes.NewBufferString(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"cloudpsi_backup_manifest","arguments":{"session_id":"`+session.ID+`"}}}`),
	)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	var payload struct {
		Result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		} `json:"result"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Result.IsError || len(payload.Result.Content) != 1 {
		t.Fatalf("unexpected MCP result: %+v body=%s", payload.Result, resp.Body.String())
	}
	if !strings.Contains(payload.Result.Content[0].Text, `"attachment_count": 1`) {
		t.Fatalf("expected backup manifest content, got %s", payload.Result.Content[0].Text)
	}
}

type fakeMCPAuthService struct{}

func (fakeMCPAuthService) Register(context.Context, authService.RegisterParams) (*authService.AuthResult, error) {
	return nil, nil
}

func (fakeMCPAuthService) Login(_ context.Context, p authService.LoginParams) (*authService.AuthResult, error) {
	return &authService.AuthResult{
		AccessToken:         "access-token",
		RefreshToken:        "refresh-token",
		AccessTokenExpires:  int64(time.Hour.Seconds()),
		RefreshTokenExpires: int64((24 * time.Hour).Seconds()),
		User: authService.CurrentUser{
			ID:       "owner-1",
			Email:    p.Email,
			Nickname: "Owner",
			Role:     "owner",
			Status:   "active",
		},
	}, nil
}

func (fakeMCPAuthService) LoginWithWechatCode(context.Context, authService.WechatLoginParams) (*authService.AuthResult, error) {
	return nil, nil
}

func (fakeMCPAuthService) BindWechatCode(context.Context, string, authService.WechatLoginParams) (*authService.AuthResult, error) {
	return nil, nil
}

func (fakeMCPAuthService) SyncOIDCUser(context.Context, authService.OIDCProfile) (*authService.AuthResult, error) {
	return nil, nil
}

func (fakeMCPAuthService) BindOIDCProfile(context.Context, string, authService.OIDCProfile) (*authService.AuthResult, error) {
	return nil, nil
}

func (fakeMCPAuthService) SyncOnePassKeyUser(context.Context, authService.OnePassKeyIdentity) (*authService.AuthResult, error) {
	return nil, nil
}

func ioReadAllString(r interface{ Read([]byte) (int, error) }) (string, error) {
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func newTestMCPSessionService() mcpsessionService.Contract {
	return mcpsessionService.New(fakeMCPAuthService{}, fakeMCPTokenManager{}, mcpsessionmemory.NewStore())
}

type fakeMCPTokenManager struct{}

func (fakeMCPTokenManager) SignAccessToken(string) (string, error) {
	return "access-token", nil
}

func (fakeMCPTokenManager) ParseRefreshToken(string) (*mcpsessionService.TokenClaims, error) {
	return &mcpsessionService.TokenClaims{Subject: "owner-1"}, nil
}

func (fakeMCPTokenManager) AccessTokenTTL() time.Duration {
	return time.Hour
}
