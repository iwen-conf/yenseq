package middlewares

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"cloudpsi-backend/internal/domain/entities"
	"github.com/gin-gonic/gin"
)

type stubUserRepo struct {
	user *entities.User
}

func (r *stubUserRepo) Create(context.Context, *entities.User) error { return nil }
func (r *stubUserRepo) Count(context.Context) (int64, error)         { return 1, nil }
func (r *stubUserRepo) List(context.Context, int, string) ([]entities.User, error) {
	if r.user == nil {
		return nil, nil
	}
	return []entities.User{*r.user}, nil
}
func (r *stubUserRepo) GetByID(context.Context, string) (*entities.User, error) {
	return r.user, nil
}
func (r *stubUserRepo) GetByEmail(context.Context, string) (*entities.User, error) {
	return r.user, nil
}
func (r *stubUserRepo) GetByOIDCSubject(context.Context, string) (*entities.User, error) {
	return r.user, nil
}
func (r *stubUserRepo) Update(context.Context, *entities.User) error         { return nil }
func (r *stubUserRepo) UpdateRole(context.Context, string, string) error     { return nil }
func (r *stubUserRepo) UpdateStatus(context.Context, string, string) error   { return nil }
func (r *stubUserRepo) UpdatePassword(context.Context, string, string) error { return nil }

func TestRequireRolesRejectsForbiddenRole(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", "u_buyer")
		c.Next()
	})
	router.Use(LoadCurrentUser(&stubUserRepo{user: &entities.User{ID: "u_buyer", Status: "active", Role: "buyer"}}))
	router.Use(RequireRoles("owner", "admin"))
	router.GET("/protected", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", recorder.Code)
	}
}

func TestRequireRolesAllowsAdmin(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", "u_admin")
		c.Next()
	})
	router.Use(LoadCurrentUser(&stubUserRepo{user: &entities.User{ID: "u_admin", Status: "active", Role: "admin"}}))
	router.Use(RequireRoles("owner", "admin"))
	router.GET("/protected", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", recorder.Code)
	}
}
