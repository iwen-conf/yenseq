package controllers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"cloudpsi-backend/internal/interface/restful/livesync"
	"github.com/gin-gonic/gin"
)

func expectLiveSyncEvent(t *testing.T, events <-chan livesync.Event, scopes []string) {
	t.Helper()

	select {
	case event := <-events:
		if !reflect.DeepEqual(event.Scopes, scopes) {
			t.Fatalf("unexpected live sync scopes: got=%v want=%v", event.Scopes, scopes)
		}
	case <-time.After(time.Second):
		t.Fatalf("expected live sync event, got timeout")
	}
}

func TestStreamLiveSyncEmitsPublishedEvents(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	ctrl := &Controllers{liveSyncHub: livesync.NewHub()}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", "owner-1")
		c.Set("user_role", "owner")
		c.Next()
	})
	router.GET("/sync/events", ctrl.StreamLiveSync)

	reqCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/sync/events", nil).WithContext(reqCtx)
	resp := httptest.NewRecorder()
	done := make(chan struct{})

	go func() {
		router.ServeHTTP(resp, req)
		close(done)
	}()

	time.Sleep(30 * time.Millisecond)
	ctrl.publishLiveSync(scopeDashboard, scopeAudit)
	time.Sleep(30 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatalf("stream handler did not exit after cancel")
	}

	body := resp.Body.String()
	if !strings.Contains(body, "event:sync") {
		t.Fatalf("expected sync event in body, got %s", body)
	}
	if !strings.Contains(body, `"scopes":["dashboard","audit"]`) {
		t.Fatalf("expected scopes in body, got %s", body)
	}
	if contentType := resp.Header().Get("Content-Type"); !strings.Contains(contentType, "text/event-stream") {
		t.Fatalf("expected event stream content type, got %s", contentType)
	}
}
