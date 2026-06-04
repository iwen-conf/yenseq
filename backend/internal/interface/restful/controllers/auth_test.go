package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	jwt "github.com/iwen-conf/utils-pkg/jwt"
)

func TestRefreshRejectsAccessToken(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	tm := jwt.MustNewTokenManager("Cloudpsi-Test-Secret-2026!Refresh")
	t.Cleanup(tm.Shutdown)

	accessToken, err := tm.GenerateToken("user-1", &jwt.TokenOptions{TokenType: jwt.AccessToken, ExpiresIn: time.Hour})
	if err != nil {
		t.Fatalf("generate access token: %v", err)
	}

	ctrl := &Controllers{tokenManager: tm}
	router := gin.New()
	router.POST("/auth/refresh", ctrl.Refresh)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", strings.NewReader(`{"refresh_token":"`+accessToken+`"}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", recorder.Code)
	}

	var payload map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload["code"] != "INVALID_TOKEN" {
		t.Fatalf("expected INVALID_TOKEN code, got %#v", payload["code"])
	}
}
