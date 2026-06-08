package middlewares

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"github.com/gin-gonic/gin"
)

type stubScopeResolver struct {
	scope      *authdomain.ActorScope
	err        error
	userID     string
	activeRole string
}

func (r *stubScopeResolver) Resolve(_ context.Context, userID string, activeRole string) (*authdomain.ActorScope, error) {
	r.userID = userID
	r.activeRole = activeRole
	if r.err != nil {
		return nil, r.err
	}
	if r.scope != nil {
		return r.scope, nil
	}
	return &authdomain.ActorScope{UserID: userID, BaseRole: activeRole, Mode: authdomain.ScopeModeOrg}, nil
}

func TestScopeMiddlewareAppliesActiveRoleHeader(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	resolver := &stubScopeResolver{
		scope: &authdomain.ActorScope{
			UserID:         "u_multi",
			BaseRole:       "buyer",
			AvailableRoles: []string{"buyer", "store_manager"},
			Mode:           authdomain.ScopeModeOrg,
			StoreIDs:       []string{"store_b"},
		},
	}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(ContextUserIDKey, "u_multi")
		c.Set(ContextCurrentRoleKey, "store_manager")
		c.Next()
	})
	router.Use(ScopeMiddleware(resolver))
	router.GET("/protected", func(c *gin.Context) {
		if got := c.GetString(ContextCurrentRoleKey); got != "buyer" {
			t.Fatalf("expected active role buyer, got %q", got)
		}
		scope, _ := c.Get(authdomain.CtxKeyActorScope)
		if actor, _ := scope.(*authdomain.ActorScope); actor == nil || actor.BaseRole != "buyer" {
			t.Fatalf("unexpected actor scope: %+v", scope)
		}
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set(ActiveRoleHeader, "buyer")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d body=%s", recorder.Code, recorder.Body.String())
	}
	if resolver.userID != "u_multi" || resolver.activeRole != "buyer" {
		t.Fatalf("unexpected resolver args: user=%q role=%q", resolver.userID, resolver.activeRole)
	}
}

func TestScopeMiddlewareRejectsUnavailableActiveRole(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(ContextUserIDKey, "u_multi")
		c.Set(ContextCurrentRoleKey, "store_manager")
		c.Next()
	})
	router.Use(ScopeMiddleware(&stubScopeResolver{err: errors.New("ROLE_NOT_AVAILABLE")}))
	router.GET("/protected", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set(ActiveRoleHeader, "seller")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", recorder.Code, recorder.Body.String())
	}
}
