package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cloudpsi-backend/internal/infrastructure/support/security"
	"github.com/gin-gonic/gin"
)

func TestAuthAcceptsBearerToken(t *testing.T) {
	t.Parallel()

	router, jwtService := newAuthTestRouter(t)
	token, err := jwtService.SignAccessToken("user-1")
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestAuthAcceptsQueryToken(t *testing.T) {
	t.Parallel()

	router, jwtService := newAuthTestRouter(t)
	token, err := jwtService.SignAccessToken("user-1")
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/protected?access_token="+token, nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestAuthRejectsMissingToken(t *testing.T) {
	t.Parallel()

	router, _ := newAuthTestRouter(t)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/protected", nil))

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestAuthRejectsRefreshToken(t *testing.T) {
	t.Parallel()

	router, jwtService := newAuthTestRouter(t)
	token, err := jwtService.SignRefreshToken("user-1")
	if err != nil {
		t.Fatalf("sign refresh token: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestOptionalAuthSetsUserForValidAccessToken(t *testing.T) {
	t.Parallel()

	router, jwtService := newOptionalAuthTestRouter(t)
	token, err := jwtService.SignAccessToken("user-1")
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/public", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestOptionalAuthAllowsMissingOrInvalidToken(t *testing.T) {
	t.Parallel()

	router, _ := newOptionalAuthTestRouter(t)
	for _, req := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/public", nil),
		func() *http.Request {
			req := httptest.NewRequest(http.MethodGet, "/public", nil)
			req.Header.Set("Authorization", "Bearer invalid")
			return req
		}(),
	} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		if recorder.Code != http.StatusNoContent {
			t.Fatalf("expected 204, got %d body=%s", recorder.Code, recorder.Body.String())
		}
	}
}

func newAuthTestRouter(t *testing.T) (*gin.Engine, *security.JWTService) {
	t.Helper()

	gin.SetMode(gin.TestMode)
	jwtService, err := security.NewJWTService("Cloudpsi-Middleware-Test-Secret-2026", time.Hour, 24*time.Hour)
	if err != nil {
		t.Fatalf("new jwt service: %v", err)
	}

	router := gin.New()
	router.Use(Auth(AuthContext{JWTService: jwtService}))
	router.GET("/protected", func(ctx *gin.Context) {
		if got := ctx.GetString(ContextUserIDKey); got != "user-1" {
			t.Fatalf("expected user_id user-1, got %q", got)
		}
		ctx.Status(http.StatusNoContent)
	})
	return router, jwtService
}

func newOptionalAuthTestRouter(t *testing.T) (*gin.Engine, *security.JWTService) {
	t.Helper()

	gin.SetMode(gin.TestMode)
	jwtService, err := security.NewJWTService("Cloudpsi-Middleware-Test-Secret-2026", time.Hour, 24*time.Hour)
	if err != nil {
		t.Fatalf("new jwt service: %v", err)
	}

	router := gin.New()
	router.Use(OptionalAuth(AuthContext{JWTService: jwtService}))
	router.GET("/public", func(ctx *gin.Context) {
		if ctx.GetString(ContextUserIDKey) == "user-1" {
			ctx.Status(http.StatusAccepted)
			return
		}
		ctx.Status(http.StatusNoContent)
	})
	return router, jwtService
}
