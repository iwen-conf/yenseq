package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"cloudpsi-backend/internal/interface/restful/livesync"
	useradminService "cloudpsi-backend/internal/usecase/useradmin"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func newUserAdminController(db *gorm.DB) *Controllers {
	userRepo := repo.NewUserRepository(db)
	storeRepo := repo.NewStoreRepository(db)
	userSvc := useradminService.New(userRepo)
	if srv, ok := userSvc.(*useradminService.Service); ok {
		srv.WithQuerier(sqlitepersist.NewGormQuerier(db))
		srv.WithTxManager(sqlitepersist.NewGormTxManager(db))
		srv.WithStores(storeRepo)
	}
	return &Controllers{
		userAdminService: userSvc,
	}
}

func seedOwnerForUserAdmin(t *testing.T, db *gorm.DB, id string) {
	t.Helper()
	userRepo := repo.NewUserRepository(db)
	if err := userRepo.Create(context.Background(), &entities.User{
		ID:        id,
		Status:    "active",
		Email:     "owner@example.com",
		Nickname:  "Owner",
		Role:      "owner",
		CreatedAt: openNow(),
	}); err != nil {
		t.Fatalf("seed owner: %v", err)
	}
}

func openNow() time.Time { return time.Now().UTC() }

func seedScopeFixtures(t *testing.T, db *gorm.DB) {
	t.Helper()
	now := openNow()
	mustCreate := func(value any) {
		t.Helper()
		if err := db.Create(value).Error; err != nil {
			t.Fatalf("seed fixture: %v", err)
		}
	}
	companyParent := (*string)(nil)
	regionParent := "org_company"
	storeAParent := "org_region"
	storeBParent := "org_region"
	mustCreate(&entities.OrgNode{ID: "org_company", ParentID: companyParent, Kind: "company", Code: "company", Name: "总部", Path: "/company", Depth: 0, Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.OrgNode{ID: "org_region", ParentID: &regionParent, Kind: "region", Code: "region", Name: "区域", Path: "/company/region", Depth: 1, Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.OrgNode{ID: "org_store_a", ParentID: &storeAParent, Kind: "store", Code: "store-a", Name: "门店A节点", Path: "/company/region/store-a", Depth: 2, Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.OrgNode{ID: "org_store_b", ParentID: &storeBParent, Kind: "store", Code: "store-b", Name: "门店B节点", Path: "/company/region/store-b", Depth: 2, Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.Store{ID: "store_a", OrgNodeID: "org_store_a", WarehouseID: "wh_a", Contact: "门店A", Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.Store{ID: "store_b", OrgNodeID: "org_store_b", WarehouseID: "wh_b", Contact: "门店B", Status: "active", CreatedAt: now, UpdatedAt: now})
}

func TestGetCurrentUserScopeOrgScoped(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	seedScopeFixtures(t, db)
	ctrl := newUserAdminController(db)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:     "manager-a",
			BaseRole:   "store_manager",
			Mode:       authdomain.ScopeModeOrg,
			OrgNodeIDs: []string{"org_store_a"},
			StoreIDs:   []string{"store_a"},
		})
		c.Next()
	})
	router.GET("/me/scope", ctrl.GetCurrentUserScope)

	req := httptest.NewRequest(http.MethodGet, "/me/scope", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Data struct {
			Mode       string   `json:"mode"`
			BaseRole   string   `json:"base_role"`
			StoreIDs   []string `json:"store_ids"`
			OrgNodeIDs []string `json:"org_node_ids"`
			Stores     []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"stores"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Data.Mode != "org" || payload.Data.BaseRole != "store_manager" {
		t.Fatalf("unexpected mode/base_role: %+v", payload.Data)
	}
	if len(payload.Data.StoreIDs) != 1 || payload.Data.StoreIDs[0] != "store_a" {
		t.Fatalf("unexpected store_ids: %+v", payload.Data.StoreIDs)
	}
	if len(payload.Data.Stores) != 1 || payload.Data.Stores[0].ID != "store_a" {
		t.Fatalf("unexpected stores: %+v", payload.Data.Stores)
	}
}

func TestGetCurrentUserScopeGlobalActorSeesAllStores(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	seedScopeFixtures(t, db)
	ctrl := newUserAdminController(db)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:     "owner-1",
			BaseRole:   "owner",
			Mode:       authdomain.ScopeModeGlobal,
			OrgNodeIDs: []string{"org_company"},
		})
		c.Next()
	})
	router.GET("/me/scope", ctrl.GetCurrentUserScope)

	req := httptest.NewRequest(http.MethodGet, "/me/scope", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Data struct {
			Mode   string `json:"mode"`
			Stores []struct {
				ID string `json:"id"`
			} `json:"stores"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Data.Mode != "global" {
		t.Fatalf("unexpected mode: %+v", payload.Data)
	}
	if len(payload.Data.Stores) != 2 {
		t.Fatalf("expected 2 stores, got %+v", payload.Data.Stores)
	}
}

func TestGetCurrentUserScopeNilScopeFailsSafe(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	seedScopeFixtures(t, db)
	ctrl := newUserAdminController(db)

	router := gin.New()
	router.GET("/me/scope", ctrl.GetCurrentUserScope)

	req := httptest.NewRequest(http.MethodGet, "/me/scope", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Data struct {
			Mode     string   `json:"mode"`
			StoreIDs []string `json:"store_ids"`
			Stores   []struct {
				ID string `json:"id"`
			} `json:"stores"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Data.Mode != "org" {
		t.Fatalf("unexpected mode: %+v", payload.Data)
	}
	if len(payload.Data.StoreIDs) != 0 || len(payload.Data.Stores) != 0 {
		t.Fatalf("nil scope should return empty stores, got %+v", payload.Data)
	}
}

func TestUserAdminHandlersMissingServiceReturnInternalError(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	ctrl := &Controllers{}

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		route  func(*gin.Engine)
	}{
		{
			name:   "get current user",
			method: http.MethodGet,
			path:   "/me",
			route: func(router *gin.Engine) {
				router.GET("/me", ctrl.GetCurrentUser)
			},
		},
		{
			name:   "get current user scope",
			method: http.MethodGet,
			path:   "/me/scope",
			route: func(router *gin.Engine) {
				router.GET("/me/scope", ctrl.GetCurrentUserScope)
			},
		},
		{
			name:   "list users",
			method: http.MethodGet,
			path:   "/users",
			route: func(router *gin.Engine) {
				router.GET("/users", ctrl.ListUsers)
			},
		},
		{
			name:   "create user",
			method: http.MethodPost,
			path:   "/users",
			body:   `{"email":"member@example.com","nickname":"成员","password":"password123","role":"seller"}`,
			route: func(router *gin.Engine) {
				router.POST("/users", ctrl.CreateUser)
			},
		},
		{
			name:   "update user role",
			method: http.MethodPatch,
			path:   "/users/member-1/role",
			body:   `{"role":"buyer"}`,
			route: func(router *gin.Engine) {
				router.PATCH("/users/:id/role", ctrl.UpdateUserRole)
			},
		},
		{
			name:   "update user status",
			method: http.MethodPatch,
			path:   "/users/member-1/status",
			body:   `{"status":"inactive"}`,
			route: func(router *gin.Engine) {
				router.PATCH("/users/:id/status", ctrl.UpdateUserStatus)
			},
		},
		{
			name:   "reset user password",
			method: http.MethodPost,
			path:   "/users/member-1/password",
			body:   `{"password":"password123"}`,
			route: func(router *gin.Engine) {
				router.POST("/users/:id/password", ctrl.ResetUserPassword)
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			router := gin.New()
			router.Use(func(c *gin.Context) {
				setControllerAuthContext(c, "owner-1", "owner")
				c.Next()
			})
			tt.route(router)

			req := httptest.NewRequest(tt.method, tt.path, bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			if resp.Code != http.StatusInternalServerError {
				t.Fatalf("expected 500, got %d body=%s", resp.Code, resp.Body.String())
			}
		})
	}
}

func TestCreateUserWritesAuditLog(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newUserAdminController(db)
	ctrl.liveSyncHub = livesync.NewHub()
	events, unsubscribe := ctrl.liveSyncHub.Subscribe(context.Background())
	defer unsubscribe()
	seedOwnerForUserAdmin(t, db, "owner-1")

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "owner-1", "owner")
		c.Next()
	})
	router.POST("/users", ctrl.CreateUser)

	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(`{"email":"member@example.com","nickname":"新成员","password":"password123","role":"seller"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body=%s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Data entities.User `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	var logs []entities.AuditLog
	if err := db.Find(&logs, "action = ?", "user.created").Error; err != nil {
		t.Fatalf("query logs: %v", err)
	}
	if len(logs) != 1 || logs[0].DocID != payload.Data.ID || logs[0].DocNo != "member@example.com" {
		t.Fatalf("unexpected audit logs: %+v", logs)
	}
	expectLiveSyncEvent(t, events, []string{scopeTeam, scopeAudit})
}

func TestUpdateUserStatusWritesAuditLog(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newUserAdminController(db)
	ctrl.liveSyncHub = livesync.NewHub()
	events, unsubscribe := ctrl.liveSyncHub.Subscribe(context.Background())
	defer unsubscribe()
	seedOwnerForUserAdmin(t, db, "owner-1")

	userRepo := repo.NewUserRepository(db)
	if err := userRepo.Create(context.Background(), &entities.User{
		ID:        "member-1",
		Status:    "active",
		Email:     "member@example.com",
		Nickname:  "成员",
		Role:      "seller",
		CreatedAt: openNow(),
	}); err != nil {
		t.Fatalf("seed member: %v", err)
	}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "owner-1", "owner")
		c.Next()
	})
	router.PATCH("/users/:id/status", ctrl.UpdateUserStatus)

	req := httptest.NewRequest(http.MethodPatch, "/users/member-1/status", bytes.NewBufferString(`{"status":"inactive"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}

	var logs []entities.AuditLog
	if err := db.Find(&logs, "action = ?", "user.status_updated").Error; err != nil {
		t.Fatalf("query logs: %v", err)
	}
	if len(logs) != 1 || logs[0].DocID != "member-1" {
		t.Fatalf("unexpected audit logs: %+v", logs)
	}
	expectLiveSyncEvent(t, events, []string{scopeTeam, scopeAudit})
}

func TestUpdateUserRoleWritesAuditLog(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newUserAdminController(db)
	ctrl.liveSyncHub = livesync.NewHub()
	events, unsubscribe := ctrl.liveSyncHub.Subscribe(context.Background())
	defer unsubscribe()
	seedOwnerForUserAdmin(t, db, "owner-1")

	userRepo := repo.NewUserRepository(db)
	if err := userRepo.Create(context.Background(), &entities.User{
		ID:        "member-2",
		Status:    "active",
		Email:     "member2@example.com",
		Nickname:  "成员2",
		Role:      "seller",
		CreatedAt: openNow(),
	}); err != nil {
		t.Fatalf("seed member: %v", err)
	}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "owner-1", "owner")
		c.Next()
	})
	router.PATCH("/users/:id/role", ctrl.UpdateUserRole)

	req := httptest.NewRequest(http.MethodPatch, "/users/member-2/role", bytes.NewBufferString(`{"role":"buyer"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}

	var logs []entities.AuditLog
	if err := db.Find(&logs, "action = ?", "user.role_updated").Error; err != nil {
		t.Fatalf("query logs: %v", err)
	}
	if len(logs) != 1 || logs[0].DocID != "member-2" {
		t.Fatalf("unexpected audit logs: %+v", logs)
	}
	expectLiveSyncEvent(t, events, []string{scopeTeam, scopeAudit})
}
