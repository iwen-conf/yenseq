package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"github.com/gin-gonic/gin"
)

func TestRegisterAllRegistersConfiguredAPIPrefixes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	RegisterAll(&Config{
		Engine:      engine,
		Prefixes:    []string{"/v1", "/api/v1"},
		Controllers: &controllers.Controllers{},
		PublicMiddlewares: []gin.HandlerFunc{func(ctx *gin.Context) {
			ctx.AbortWithStatus(http.StatusTeapot)
		}},
		AuthOnlyMiddlewares: []gin.HandlerFunc{func(ctx *gin.Context) {
			ctx.AbortWithStatus(http.StatusNonAuthoritativeInfo)
		}},
		AuthzMiddlewares: []gin.HandlerFunc{func(ctx *gin.Context) {
			ctx.AbortWithStatus(http.StatusAccepted)
		}},
	})

	assertRouteStatus(t, engine, http.MethodPost, "/v1/auth/login", http.StatusTeapot)
	assertRouteStatus(t, engine, http.MethodPost, "/api/v1/auth/login", http.StatusTeapot)
	assertRouteStatus(t, engine, http.MethodGet, "/v1/admin-console", http.StatusNonAuthoritativeInfo)
	assertRouteStatus(t, engine, http.MethodGet, "/api/v1/admin/backups/manifest", http.StatusNonAuthoritativeInfo)
	assertRouteStatus(t, engine, http.MethodPost, "/v1/ai-query", http.StatusAccepted)
	assertRouteStatus(t, engine, http.MethodPost, "/api/v1/ai-query", http.StatusAccepted)
	assertRouteStatus(t, engine, http.MethodPost, "/api/v1/mcp", http.StatusAccepted)
	assertRouteStatus(t, engine, http.MethodGet, "/api/v1/settlements/receivables", http.StatusAccepted)
	assertRouteStatus(t, engine, http.MethodGet, "/api/v1/settlements/payables", http.StatusAccepted)
}

func TestRegisterAllDefaultsToAPIV1Prefix(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	RegisterAll(&Config{
		Engine:      engine,
		Controllers: &controllers.Controllers{},
		PublicMiddlewares: []gin.HandlerFunc{func(ctx *gin.Context) {
			ctx.AbortWithStatus(http.StatusTeapot)
		}},
	})

	assertRouteStatus(t, engine, http.MethodPost, "/api/v1/auth/login", http.StatusTeapot)
	assertRouteStatus(t, engine, http.MethodPost, "/v1/auth/login", http.StatusNotFound)
}

func TestRegisterAllScopesUploadMiddlewareToSettlementAttachments(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	engine.Use(gin.CustomRecovery(func(ctx *gin.Context, recovered any) {
		ctx.AbortWithStatus(http.StatusInternalServerError)
	}))
	RegisterAll(&Config{
		Engine:      engine,
		Prefixes:    []string{"/api/v1"},
		Controllers: &controllers.Controllers{},
		AuthzMiddlewares: []gin.HandlerFunc{func(ctx *gin.Context) {
			ctx.Set(middlewares.ContextCurrentRoleKey, "owner")
			ctx.Next()
		}},
		UploadMiddlewares: []gin.HandlerFunc{func(ctx *gin.Context) {
			ctx.AbortWithStatus(http.StatusTeapot)
		}},
	})

	assertRouteStatus(t, engine, http.MethodPost, "/api/v1/settlements/attachments", http.StatusTeapot)
	assertRouteStatus(t, engine, http.MethodPost, "/api/v1/settlements/receivables/ledger-1/receipts", http.StatusInternalServerError)
	assertRouteStatus(t, engine, http.MethodPost, "/api/v1/settlements/payables/ledger-1/payments", http.StatusInternalServerError)
}

func assertRouteStatus(t *testing.T, engine *gin.Engine, method, path string, expected int) {
	t.Helper()

	req := httptest.NewRequest(method, path, nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != expected {
		t.Fatalf("%s %s: expected status %d, got %d body=%s", method, path, expected, w.Code, w.Body.String())
	}
}
