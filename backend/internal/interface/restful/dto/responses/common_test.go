package responses

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSuccessIncludesExistingRequestIDTrace(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/ok", func(ctx *gin.Context) {
		Success(ctx, gin.H{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	req.Header.Set("X-Request-Id", "req-123")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Header().Get("X-Request-Id") != "req-123" {
		t.Fatalf("expected echoed request id, got %q", recorder.Header().Get("X-Request-Id"))
	}
	var payload Response[map[string]bool]
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.TraceID != "req-123" {
		t.Fatalf("expected trace req-123, got %q", payload.TraceID)
	}
}

func TestErrorResponseGeneratesTraceID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/bad", func(ctx *gin.Context) {
		BadRequest(ctx, "INVALID", "invalid request")
	})

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/bad", nil))

	headerID := recorder.Header().Get("X-Request-Id")
	if headerID == "" {
		t.Fatal("expected generated request id header")
	}
	var payload Response[any]
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.TraceID != headerID {
		t.Fatalf("expected trace %q, got %q", headerID, payload.TraceID)
	}
}
