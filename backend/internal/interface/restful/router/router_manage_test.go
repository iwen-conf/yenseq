package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

func TestNewManagerSetupAssignsServerHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	server := &http.Server{Addr: ":0"}
	manager := NewManager(server, &controllers.Controllers{}, nil, nil, nil, nil, nil)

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
}

func TestNewManagerSetupCreatesServerWhenNil(t *testing.T) {
	gin.SetMode(gin.TestMode)

	manager := NewManager(nil, &controllers.Controllers{}, nil, nil, nil, nil, nil)
	server := manager.Setup()

	if server == nil {
		t.Fatal("expected Setup to return a server")
	}
	if server.Handler == nil {
		t.Fatal("expected Setup to assign handler on generated server")
	}
}
