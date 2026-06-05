package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	ahpService "cloudpsi-backend/internal/usecase/adhocpurchase"
	"cloudpsi-backend/internal/usecase/supplychaintest"
	workflowService "cloudpsi-backend/internal/usecase/workflow"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func newAdHocPurchaseController(t *testing.T, db *gorm.DB) *Controllers {
	t.Helper()
	supplychaintest.Seed(t, db)
	engine := workflowService.New(
		repo.NewWorkflowDefinitionRepository(db),
		repo.NewWorkflowInstanceRepository(db),
		repo.NewWorkflowTaskRepository(db),
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		repo.NewUserStoreMembershipRepository(db),
	)
	svc := ahpService.New(
		sqlitepersist.NewGormQuerier(db),
		repo.NewAdHocPurchaseRepository(db),
		repo.NewStoreRepository(db),
		repo.NewProductRepository(db),
		repo.NewStockMovementRepository(db),
		newDocumentExportPurchaseInboundService(db),
	)
	if srv, ok := svc.(*ahpService.Service); ok {
		srv.WithWorkflowEngine(engine)
	}
	if wf, ok := engine.(*workflowService.Service); ok {
		wf.WithCallbacks(
			func(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error {
				return svc.HandleWorkflowApproved(ctx, inst.BizID, actorID)
			},
			func(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error {
				return svc.HandleWorkflowRejected(ctx, inst.BizID, actorID)
			},
		)
	}
	return &Controllers{
		adHocPurchaseService: svc,
		workflowEngine:       engine,
	}
}

func TestCreateAdHocPurchaseMapsInvalidKindTo400(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newAdHocPurchaseController(t, db)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, supplychaintest.UserManagerA, "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:   supplychaintest.UserManagerA,
			BaseRole: "store_manager",
			Mode:     authdomain.ScopeModeOrg,
			StoreIDs: []string{supplychaintest.StoreAID},
		})
		c.Next()
	})
	router.POST("/ad-hoc-purchases", ctrl.CreateAdHocPurchase)

	body := `{"kind":"invalid","reason":"urgent","items":[{"product_id":"` + supplychaintest.ProductAlphaID + `","quantity":1}]}`
	req := httptest.NewRequest(http.MethodPost, "/ad-hoc-purchases", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), "INVALID_KIND") {
		t.Fatalf("expected INVALID_KIND in body, got %s", resp.Body.String())
	}
}

func TestAdHocPurchaseCreateListGetAndResubmit(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newAdHocPurchaseController(t, db)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, supplychaintest.UserManagerA, "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:   supplychaintest.UserManagerA,
			BaseRole: "store_manager",
			Mode:     authdomain.ScopeModeOrg,
			StoreIDs: []string{supplychaintest.StoreAID},
		})
		c.Next()
	})
	router.POST("/ad-hoc-purchases", ctrl.CreateAdHocPurchase)
	router.GET("/ad-hoc-purchases", ctrl.ListAdHocPurchases)
	router.GET("/ad-hoc-purchases/:id", ctrl.GetAdHocPurchase)
	router.POST("/ad-hoc-purchases/:id/resubmit", ctrl.ResubmitAdHocPurchase)

	createBody := `{"kind":"purchase","reason":"urgent","items":[{"product_id":"` + supplychaintest.ProductAlphaID + `","quantity":2}]}`
	createReq := httptest.NewRequest(http.MethodPost, "/ad-hoc-purchases", bytes.NewBufferString(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createResp := httptest.NewRecorder()
	router.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body=%s", createResp.Code, createResp.Body.String())
	}

	var created struct {
		Data entities.AdHocPurchase `json:"data"`
	}
	if err := json.Unmarshal(createResp.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.Data.Kind != "purchase" || created.Data.Status != "submitted" {
		t.Fatalf("unexpected created doc: %+v", created.Data)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/ad-hoc-purchases", nil)
	listResp := httptest.NewRecorder()
	router.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK {
		t.Fatalf("expected 200 from list, got %d, body=%s", listResp.Code, listResp.Body.String())
	}
	if !bytes.Contains(listResp.Body.Bytes(), []byte(created.Data.ID)) {
		t.Fatalf("list response missing created doc: %s", listResp.Body.String())
	}

	getReq := httptest.NewRequest(http.MethodGet, "/ad-hoc-purchases/"+created.Data.ID, nil)
	getResp := httptest.NewRecorder()
	router.ServeHTTP(getResp, getReq)
	if getResp.Code != http.StatusOK {
		t.Fatalf("expected 200 from get, got %d, body=%s", getResp.Code, getResp.Body.String())
	}

	taskRepo := repo.NewWorkflowTaskRepository(db)
	tasks, err := taskRepo.ListPendingByCandidate(context.Background(), supplychaintest.UserManagerA)
	if err != nil {
		t.Fatalf("load workflow tasks: %v", err)
	}
	if len(tasks) == 0 {
		t.Fatalf("expected pending workflow task for resubmit test")
	}
	if err := ctrl.workflowEngine.Act(context.Background(), tasks[0].ID, supplychaintest.UserManagerA, "reject", "send back to draft"); err != nil {
		t.Fatalf("reject to draft: %v", err)
	}

	resubmitReq := httptest.NewRequest(http.MethodPost, "/ad-hoc-purchases/"+created.Data.ID+"/resubmit", nil)
	resubmitResp := httptest.NewRecorder()
	router.ServeHTTP(resubmitResp, resubmitReq)
	if resubmitResp.Code != http.StatusOK {
		t.Fatalf("expected 200 from resubmit, got %d, body=%s", resubmitResp.Code, resubmitResp.Body.String())
	}
}

func TestAdHocPurchaseScopeIsolation(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newAdHocPurchaseController(t, db)
	now := time.Now().UTC()
	if err := db.Create(&entities.AdHocPurchase{
		ID:               "ap_store_a",
		No:               "AP-A",
		StoreID:          supplychaintest.StoreAID,
		OrgNodeID:        supplychaintest.OrgStoreAID,
		Kind:             "purchase",
		Status:           "submitted",
		TotalAmountCents: 1000,
		Reason:           "urgent",
		CreatedBy:        supplychaintest.UserManagerA,
		CreatedAt:        now,
		UpdatedAt:        now,
	}).Error; err != nil {
		t.Fatalf("seed ap_store_a: %v", err)
	}
	if err := db.Create(&entities.AdHocPurchase{
		ID:               "ap_store_b",
		No:               "AP-B",
		StoreID:          supplychaintest.StoreBID,
		OrgNodeID:        supplychaintest.OrgStoreBID,
		Kind:             "registration",
		Status:           "submitted",
		TotalAmountCents: 2000,
		Reason:           "register",
		CreatedBy:        supplychaintest.UserManagerB,
		CreatedAt:        now,
		UpdatedAt:        now,
	}).Error; err != nil {
		t.Fatalf("seed ap_store_b: %v", err)
	}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, supplychaintest.UserManagerB, "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:   supplychaintest.UserManagerB,
			BaseRole: "store_manager",
			Mode:     authdomain.ScopeModeOrg,
			StoreIDs: []string{supplychaintest.StoreBID},
		})
		c.Next()
	})
	router.GET("/ad-hoc-purchases", ctrl.ListAdHocPurchases)
	router.GET("/ad-hoc-purchases/:id", ctrl.GetAdHocPurchase)

	listReq := httptest.NewRequest(http.MethodGet, "/ad-hoc-purchases", nil)
	listResp := httptest.NewRecorder()
	router.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK {
		t.Fatalf("expected 200 from list, got %d, body=%s", listResp.Code, listResp.Body.String())
	}
	if !bytes.Contains(listResp.Body.Bytes(), []byte("ap_store_b")) || bytes.Contains(listResp.Body.Bytes(), []byte("ap_store_a")) {
		t.Fatalf("unexpected scoped list response: %s", listResp.Body.String())
	}

	getReq := httptest.NewRequest(http.MethodGet, "/ad-hoc-purchases/ap_store_a", nil)
	getResp := httptest.NewRecorder()
	router.ServeHTTP(getResp, getReq)
	if getResp.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for foreign doc, got %d body=%s", getResp.Code, getResp.Body.String())
	}
}
