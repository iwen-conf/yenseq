package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	repo "cloudpsi-backend/internal/infrastructure/persistence/sqlite/repository"
	"cloudpsi-backend/internal/interfaces/rest/livesync"
	useradminUC "cloudpsi-backend/internal/usecase/useradmin"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func newUserAdminController(db *gorm.DB) *Controllers {
	userRepo := repo.NewUserRepository(db)
	userSvc := useradminUC.NewService(userRepo)
	if srv, ok := userSvc.(*useradminUC.Service); ok {
		srv.WithDB(db)
	}
	return &Controllers{
		db:               db,
		repos:            Repos{Users: userRepo},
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
		c.Set("user_id", "owner-1")
		c.Set("user_role", "owner")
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
		c.Set("user_id", "owner-1")
		c.Set("user_role", "owner")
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
		c.Set("user_id", "owner-1")
		c.Set("user_role", "owner")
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
