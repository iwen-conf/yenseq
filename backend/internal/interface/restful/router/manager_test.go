package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"github.com/gin-gonic/gin"
)

func TestNewManagerSetupAssignsServerHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	server := &http.Server{Addr: ":0"}
	manager := NewManager(server, &controllers.Controllers{}, nil, nil, nil, nil, nil, 0)

	if manager.server != server {
		t.Fatal("expected manager to keep the provided server")
	}

	gotServer := manager.Setup()
	if gotServer != server {
		t.Fatal("expected Setup to return the same server")
	}
	if server.Handler == nil {
		t.Fatal("expected Setup to assign server handler")
	}

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	server.Handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected health status 200, got %d body=%s", w.Code, w.Body.String())
	}
	if w.Header().Get("X-Request-Id") == "" {
		t.Fatal("expected request id middleware to set X-Request-Id")
	}
}

func TestNewManagerSetupCreatesServerWhenNil(t *testing.T) {
	gin.SetMode(gin.TestMode)

	manager := NewManager(nil, &controllers.Controllers{}, nil, nil, nil, nil, nil, 0)
	server := manager.Setup()

	if server == nil {
		t.Fatal("expected Setup to return a server")
	}
	if server.Handler == nil {
		t.Fatal("expected Setup to assign handler on generated server")
	}
}

func TestBuildSeparateAuthMiddlewares(t *testing.T) {
	manager := NewManager(&http.Server{}, &controllers.Controllers{}, nil, nil, nil, nil, nil, 0)

	authOnly, authorized := manager.buildSeparateAuthMiddlewares()
	if len(authOnly) != 2 {
		t.Fatalf("expected auth-only chain to contain auth middlewares, got %d", len(authOnly))
	}
	if len(authorized) != 4 {
		t.Fatalf("expected authorized chain to contain auth and authorization middlewares, got %d", len(authorized))
	}
}

func TestRequestIDMiddlewareUsesExistingHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(middlewares.RequestID())
	router.GET("/ping", func(ctx *gin.Context) {
		if got := ctx.GetString(responses.ContextRequestIDKey); got != "req-123" {
			t.Fatalf("expected request id req-123, got %q", got)
		}
		ctx.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("X-Request-Id", "req-123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", w.Code)
	}
	if got := w.Header().Get("X-Request-Id"); got != "req-123" {
		t.Fatalf("expected echoed request id req-123, got %q", got)
	}
}
