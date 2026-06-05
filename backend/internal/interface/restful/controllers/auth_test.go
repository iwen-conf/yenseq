package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cloudpsi-backend/internal/infrastructure/support/security"
	"github.com/gin-gonic/gin"
)

func TestRefreshRejectsAccessToken(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	jwtService, err := security.NewJWTService("Cloudpsi-Test-Secret-2026!Refresh", 3600, 30*24*3600)
	if err != nil {
		t.Fatalf("new jwt service: %v", err)
	}
	t.Cleanup(jwtService.Shutdown)

	accessToken, err := jwtService.SignAccessToken("user-1")
	if err != nil {
		t.Fatalf("generate access token: %v", err)
	}

	ctrl := &Controllers{tokenManager: jwtService}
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
