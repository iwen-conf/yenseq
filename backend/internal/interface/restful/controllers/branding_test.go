package controllers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGetBrandingLogoReturnsPNG(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	ctrl := &Controllers{}
	router := gin.New()
	router.GET("/branding/logo.png", ctrl.GetBrandingLogo)

	resp := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/branding/logo.png", nil)
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
	if got := resp.Header().Get("Content-Type"); got != brandingLogoContentType {
		t.Fatalf("expected content type %q, got %q", brandingLogoContentType, got)
	}
	if got := resp.Header().Get("Cache-Control"); got == "" {
		t.Fatal("expected Cache-Control header")
	}
	if !bytes.HasPrefix(resp.Body.Bytes(), []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		t.Fatal("expected PNG signature")
	}
}
