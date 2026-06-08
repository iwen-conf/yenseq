package middlewares

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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
		c.Set(ContextUserIDKey, "u_buyer")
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
		c.Set(ContextUserIDKey, "u_admin")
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

func TestRequireConsolePermissionRejectsDisabledCapability(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openMiddlewareTestDB(t)
	settings := shared.DefaultAdminConsoleSettings()
	settings.Permissions.Admin.ManageUsers = false
	settings.UpdatedAt = time.Now().UTC()
	raw, err := json.Marshal(settings)
	if err != nil {
		t.Fatalf("marshal settings: %v", err)
	}
	if err := db.Create(&entities.SystemSetting{
		Key:       shared.AdminConsoleSettingKey,
		ValueJSON: string(raw),
		UpdatedBy: "owner-1",
		UpdatedAt: settings.UpdatedAt,
	}).Error; err != nil {
		t.Fatalf("seed settings: %v", err)
	}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(ContextUserIDKey, "u_admin")
		c.Next()
	})
	router.Use(LoadCurrentUser(&stubUserRepo{user: &entities.User{ID: "u_admin", Status: "active", Role: "admin"}}))
	router.Use(RequireConsolePermission(sqlite.NewGormQuerier(db), shared.PermissionManageUsers, "owner", "admin"))
	router.GET("/protected", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", recorder.Code)
	}
}

func TestRequireConsolePermissionAllowsConfiguredRole(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openMiddlewareTestDB(t)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(ContextUserIDKey, "u_auditor")
		c.Next()
	})
	router.Use(LoadCurrentUser(&stubUserRepo{user: &entities.User{ID: "u_auditor", Status: "active", Role: "auditor"}}))
	router.Use(RequireConsolePermission(sqlite.NewGormQuerier(db), shared.PermissionViewAudit, "owner", "admin", "auditor"))
	router.GET("/protected", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", recorder.Code)
	}
}

func TestRequireAnyConsolePermissionAllowsOneMatchingCapability(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openMiddlewareTestDB(t)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(ContextUserIDKey, "u_warehouse")
		c.Next()
	})
	router.Use(LoadCurrentUser(&stubUserRepo{user: &entities.User{ID: "u_warehouse", Status: "active", Role: "warehouse_clerk"}}))
	router.Use(RequireAnyConsolePermission(sqlite.NewGormQuerier(db),
		ConsolePermissionRequirement{Capability: shared.PermissionManageSettlement, Roles: []string{"owner", "admin"}},
		ConsolePermissionRequirement{Capability: shared.PermissionCreateStockAdjust, Roles: []string{"warehouse_clerk"}},
	))
	router.POST("/attachments", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/attachments", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", recorder.Code)
	}
}

func TestRequireAnyConsolePermissionRejectsWhenAllCapabilitiesFail(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openMiddlewareTestDB(t)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(ContextUserIDKey, "u_auditor")
		c.Next()
	})
	router.Use(LoadCurrentUser(&stubUserRepo{user: &entities.User{ID: "u_auditor", Status: "active", Role: "auditor"}}))
	router.Use(RequireAnyConsolePermission(sqlite.NewGormQuerier(db),
		ConsolePermissionRequirement{Capability: shared.PermissionManageSettlement, Roles: []string{"owner", "admin"}},
		ConsolePermissionRequirement{Capability: shared.PermissionCreateStockAdjust, Roles: []string{"warehouse_clerk"}},
	))
	router.POST("/attachments", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/attachments", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", recorder.Code)
	}
}

func openMiddlewareTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := sqlite.OpenDB("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqlite.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	return db
}
