package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"cloudpsi-backend/configs"
	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"cloudpsi-backend/internal/interface/restful/livesync"
	fnService "cloudpsi-backend/internal/usecase/freightnotification"
	"cloudpsi-backend/internal/usecase/supplychaintest"
	workflowService "cloudpsi-backend/internal/usecase/workflow"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func stringPtrValue(v string) *string {
	return &v
}

func newFreightNotificationController(t *testing.T, db *gorm.DB, threshold time.Duration, hub livesync.Bus) *Controllers {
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
	return &Controllers{
		workflowEngine: engine,
		liveSyncHub:    hub,
		freightService: fnService.New(
			sqlitepersist.NewGormQuerier(db),
			repo.NewFreightRecordRepository(db),
			repo.NewNotificationStateRepository(db),
			repo.NewUserRepository(db),
			repo.NewOrderRequestRepository(db),
			repo.NewStoreTransferRepository(db),
			repo.NewStockDamageRepository(db),
			repo.NewAssetClaimRepository(db),
			repo.NewAssetRepairRepository(db),
			repo.NewAssetScrapRepository(db),
			repo.NewWorkflowInstanceRepository(db),
			engine,
			threshold,
		),
	}
}

func seedFreightBizDocs(t *testing.T, db *gorm.DB) {
	t.Helper()
	now := time.Now().UTC()
	mustCreate := func(value any) {
		t.Helper()
		if err := db.Create(value).Error; err != nil {
			t.Fatalf("seed freight biz doc: %v", err)
		}
	}
	mustCreate(&entities.PurchaseInbound{
		ID:            "pi_store_a",
		No:            "PI-A",
		Status:        "approved",
		SupplierID:    "supplier_a",
		SupplierName:  "供应商A",
		StoreID:       stringPtrValue(supplychaintest.StoreAID),
		OrgNodeID:     stringPtrValue(supplychaintest.OrgStoreAID),
		WarehouseID:   supplychaintest.WarehouseAID,
		WarehouseName: "WH-A",
		OccurredAt:    now,
		DueAt:         now.Add(24 * time.Hour),
		CreatedBy:     supplychaintest.UserManagerA,
		CreatedAt:     now,
	})
	mustCreate(&entities.PurchaseInbound{
		ID:            "pi_store_b",
		No:            "PI-B",
		Status:        "approved",
		SupplierID:    "supplier_b",
		SupplierName:  "供应商B",
		StoreID:       stringPtrValue(supplychaintest.StoreBID),
		OrgNodeID:     stringPtrValue(supplychaintest.OrgStoreBID),
		WarehouseID:   supplychaintest.WarehouseBID,
		WarehouseName: "WH-B",
		OccurredAt:    now,
		DueAt:         now.Add(24 * time.Hour),
		CreatedBy:     supplychaintest.UserManagerB,
		CreatedAt:     now,
	})
	mustCreate(&entities.OrderRequest{
		ID:               "or_notify_a",
		No:               "OR-A",
		StoreID:          supplychaintest.StoreAID,
		OrgNodeID:        supplychaintest.OrgStoreAID,
		Status:           "submitted",
		TotalAmountCents: 1200,
		CreatedBy:        supplychaintest.UserManagerA,
		CreatedAt:        now,
		UpdatedAt:        now,
	})
	mustCreate(&entities.StoreTransfer{
		ID:               "st_notify_a",
		No:               "ST-A",
		FromStoreID:      supplychaintest.StoreAID,
		ToStoreID:        supplychaintest.StoreBID,
		OrgNodeID:        supplychaintest.OrgStoreAID,
		Status:           "submitted",
		TotalAmountCents: 2400,
		CreatedBy:        supplychaintest.UserManagerA,
		CreatedAt:        now,
		UpdatedAt:        now,
	})
	mustCreate(&entities.StockDamage{
		ID:               "sd_notify_a",
		No:               "SD-A",
		StoreID:          supplychaintest.StoreAID,
		OrgNodeID:        supplychaintest.OrgStoreAID,
		Status:           "submitted",
		TotalAmountCents: 600,
		Reason:           "broken",
		CreatedBy:        supplychaintest.UserManagerA,
		CreatedAt:        now,
		UpdatedAt:        now,
	})
	mustCreate(&entities.StockCount{
		ID:            "sc_notify_a",
		No:            "SC-A",
		Status:        "pending_review",
		WarehouseID:   supplychaintest.WarehouseAID,
		WarehouseName: "WH-A",
		OccurredAt:    now,
		Remark:        "count check",
		CreatedBy:     supplychaintest.UserManagerA,
		CreatedAt:     now,
	})
	mustCreate(&entities.StockAdjust{
		ID:            "sa_notify_a",
		No:            "SA-A",
		Status:        "pending_review",
		WarehouseID:   supplychaintest.WarehouseAID,
		WarehouseName: "WH-A",
		Reason:        "damage adjustment",
		OccurredAt:    now,
		CreatedBy:     supplychaintest.UserManagerA,
		CreatedAt:     now,
	})
	mustCreate(&entities.Asset{
		ID:        "asset_a",
		Code:      "ASSET-A",
		Name:      "门店平板",
		OrgNodeID: supplychaintest.OrgStoreAID,
		StoreID:   stringPtrValue(supplychaintest.StoreAID),
		Status:    "in_stock",
		CreatedAt: now,
		UpdatedAt: now,
	})
	mustCreate(&entities.AssetClaim{
		ID:          "ac_notify_a",
		No:          "AC-A",
		AssetID:     "asset_a",
		RequesterID: supplychaintest.UserManagerA,
		OrgNodeID:   supplychaintest.OrgStoreAID,
		Purpose:     "门店巡检",
		Status:      "draft",
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	mustCreate(&entities.AssetRepair{
		ID:          "ar_notify_a",
		No:          "AR-A",
		AssetID:     "asset_a",
		RequesterID: supplychaintest.UserManagerA,
		OrgNodeID:   supplychaintest.OrgStoreAID,
		Problem:     "屏幕损坏",
		Status:      "draft",
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	mustCreate(&entities.AssetScrap{
		ID:          "as_notify_a",
		No:          "AS-A",
		AssetID:     "asset_a",
		RequesterID: supplychaintest.UserManagerA,
		OrgNodeID:   supplychaintest.OrgStoreAID,
		Reason:      "无法维修",
		Status:      "draft",
		CreatedAt:   now,
		UpdatedAt:   now,
	})
}

func seedWorkflowTaskNotification(t *testing.T, db *gorm.DB) string {
	t.Helper()
	now := time.Now().UTC().Add(-2 * time.Hour)
	inst := &entities.WorkflowInstance{
		ID:                "wf_inst_or_notify",
		DefinitionID:      "wf_order_request",
		DefinitionCode:    "order_request",
		DefinitionVersion: 1,
		DefinitionSnapshot: entities.JSONValue{
			"code": "order_request",
		},
		BizType:      "order_request",
		BizID:        "or_notify_a",
		BizOrgNodeID: supplychaintest.OrgStoreAID,
		CurrentNode:  "store_manager_review",
		Status:       "running",
		StartedBy:    "clerk_a",
		StartedAt:    now,
	}
	task := &entities.WorkflowTask{
		ID:              "wf_task_or_notify",
		InstanceID:      inst.ID,
		Node:            "store_manager_review",
		AssigneeType:    "role_based",
		AssigneeRef:     "store_manager",
		CandidateUserID: stringPtrValue(supplychaintest.UserManagerA),
		Status:          "pending",
		CreatedAt:       now,
	}
	if err := db.Create(inst).Error; err != nil {
		t.Fatalf("seed workflow inst: %v", err)
	}
	if err := db.Create(task).Error; err != nil {
		t.Fatalf("seed workflow task: %v", err)
	}
	return task.ID
}

func seedRejectedAudit(t *testing.T, db *gorm.DB, action, docID, docNo, actorID string, at time.Time) string {
	t.Helper()
	id := uuid.NewString()
	if err := db.Create(&entities.AuditLog{
		ID:        id,
		Action:    action,
		DocType:   strings.Split(action, ".")[0],
		DocID:     docID,
		DocNo:     docNo,
		ActorID:   actorID,
		CreatedAt: at,
	}).Error; err != nil {
		t.Fatalf("seed audit log: %v", err)
	}
	return id
}

func seedRejectComment(t *testing.T, db *gorm.DB, bizType, bizID, comment string, at time.Time) {
	t.Helper()
	inst := &entities.WorkflowInstance{
		ID:                "wf_inst_" + bizID,
		DefinitionID:      "wf_" + bizType,
		DefinitionCode:    bizType,
		DefinitionVersion: 1,
		DefinitionSnapshot: entities.JSONValue{
			"code": bizType,
		},
		BizType:      bizType,
		BizID:        bizID,
		BizOrgNodeID: supplychaintest.OrgStoreAID,
		CurrentNode:  "store_manager_review",
		Status:       "rejected",
		StartedBy:    supplychaintest.UserManagerA,
		StartedAt:    at.Add(-time.Hour),
		FinishedAt:   &at,
	}
	task := &entities.WorkflowTask{
		ID:              "wf_task_" + bizID,
		InstanceID:      inst.ID,
		Node:            "store_manager_review",
		AssigneeType:    "role_based",
		AssigneeRef:     "store_manager",
		CandidateUserID: stringPtrValue(supplychaintest.UserManagerA),
		Status:          "done",
		Action:          "reject",
		Comment:         comment,
		ActedBy:         supplychaintest.UserManagerA,
		ActedAt:         &at,
		CreatedAt:       at.Add(-2 * time.Hour),
	}
	if err := db.Create(inst).Error; err != nil {
		t.Fatalf("seed reject inst: %v", err)
	}
	if err := db.Create(task).Error; err != nil {
		t.Fatalf("seed reject task: %v", err)
	}
}

func TestFreightRecordSoftDeleteAndScopeIsolation(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newFreightNotificationController(t, db, time.Hour, nil)
	seedFreightBizDocs(t, db)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, supplychaintest.UserManagerA, "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:     supplychaintest.UserManagerA,
			BaseRole:   "store_manager",
			Mode:       authdomain.ScopeModeOrg,
			StoreIDs:   []string{supplychaintest.StoreAID},
			OrgNodeIDs: []string{supplychaintest.OrgStoreAID},
		})
		c.Next()
	})
	router.POST("/freight-records", ctrl.CreateFreightRecord)
	router.GET("/freight-records", ctrl.ListFreightRecords)
	router.GET("/freight-records/summary", ctrl.SummarizeFreightRecords)
	router.DELETE("/freight-records/:id", ctrl.DeleteFreightRecord)

	createReq := httptest.NewRequest(http.MethodPost, "/freight-records", bytes.NewBufferString(`{"biz_type":"PurchaseInbound","biz_id":"pi_store_a","carrier":"SF","tracking_no":"trk-1","amount_cents":1200}`))
	createReq.Header.Set("Content-Type", "application/json")
	createResp := httptest.NewRecorder()
	router.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("create freight expected 201, got %d body=%s", createResp.Code, createResp.Body.String())
	}
	var created struct {
		Data entities.FreightRecord `json:"data"`
	}
	if err := json.Unmarshal(createResp.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create freight: %v", err)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/freight-records", nil)
	listResp := httptest.NewRecorder()
	router.ServeHTTP(listResp, listReq)
	if !bytes.Contains(listResp.Body.Bytes(), []byte(created.Data.ID)) {
		t.Fatalf("list should include freight row, body=%s", listResp.Body.String())
	}

	summaryReq := httptest.NewRequest(http.MethodGet, "/freight-records/summary?biz_type=PurchaseInbound&biz_id=pi_store_a", nil)
	summaryResp := httptest.NewRecorder()
	router.ServeHTTP(summaryResp, summaryReq)
	if !bytes.Contains(summaryResp.Body.Bytes(), []byte(`"count":1`)) || !bytes.Contains(summaryResp.Body.Bytes(), []byte(`"unpaid_amount_cents":1200`)) {
		t.Fatalf("unexpected summary before delete: %s", summaryResp.Body.String())
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/freight-records/"+created.Data.ID, nil)
	deleteResp := httptest.NewRecorder()
	router.ServeHTTP(deleteResp, deleteReq)
	if deleteResp.Code != http.StatusOK {
		t.Fatalf("delete expected 200, got %d body=%s", deleteResp.Code, deleteResp.Body.String())
	}

	listResp = httptest.NewRecorder()
	router.ServeHTTP(listResp, listReq)
	if bytes.Contains(listResp.Body.Bytes(), []byte(created.Data.ID)) {
		t.Fatalf("soft-deleted freight should be hidden from list: %s", listResp.Body.String())
	}
	summaryResp = httptest.NewRecorder()
	router.ServeHTTP(summaryResp, summaryReq)
	if bytes.Contains(summaryResp.Body.Bytes(), []byte(`"count":1`)) {
		t.Fatalf("soft-deleted freight should be hidden from summary: %s", summaryResp.Body.String())
	}

	managerBReq := httptest.NewRequest(http.MethodGet, "/freight-records?biz_type=PurchaseInbound&biz_id=pi_store_a", nil)
	managerBResp := httptest.NewRecorder()
	routerB := gin.New()
	routerB.Use(func(c *gin.Context) {
		setControllerAuthContext(c, supplychaintest.UserManagerB, "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:     supplychaintest.UserManagerB,
			BaseRole:   "store_manager",
			Mode:       authdomain.ScopeModeOrg,
			StoreIDs:   []string{supplychaintest.StoreBID},
			OrgNodeIDs: []string{supplychaintest.OrgStoreBID},
		})
		c.Next()
	})
	routerB.GET("/freight-records", ctrl.ListFreightRecords)
	routerB.ServeHTTP(managerBResp, managerBReq)
	if bytes.Contains(managerBResp.Body.Bytes(), []byte("pi_store_a")) {
		t.Fatalf("store B should not see store A freight: %s", managerBResp.Body.String())
	}
}

func TestFreightRecordMutationsWriteAuditInUsecase(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newFreightNotificationController(t, db, time.Hour, nil)
	seedFreightBizDocs(t, db)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, supplychaintest.UserManagerA, "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:     supplychaintest.UserManagerA,
			BaseRole:   "store_manager",
			Mode:       authdomain.ScopeModeOrg,
			StoreIDs:   []string{supplychaintest.StoreAID},
			OrgNodeIDs: []string{supplychaintest.OrgStoreAID},
		})
		c.Next()
	})
	router.POST("/freight-records", ctrl.CreateFreightRecord)
	router.PATCH("/freight-records/:id", ctrl.UpdateFreightRecord)
	router.POST("/freight-records/:id/mark-paid", ctrl.MarkFreightRecordPaid)
	router.DELETE("/freight-records/:id", ctrl.DeleteFreightRecord)

	createReq := httptest.NewRequest(http.MethodPost, "/freight-records", bytes.NewBufferString(`{"biz_type":"PurchaseInbound","biz_id":"pi_store_a","carrier":"SF","tracking_no":"trk-audit","amount_cents":1200}`))
	createReq.Header.Set("Content-Type", "application/json")
	createResp := httptest.NewRecorder()
	router.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("create freight expected 201, got %d body=%s", createResp.Code, createResp.Body.String())
	}
	var created struct {
		Data entities.FreightRecord `json:"data"`
	}
	if err := json.Unmarshal(createResp.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create freight: %v", err)
	}

	updateReq := httptest.NewRequest(http.MethodPatch, "/freight-records/"+created.Data.ID, bytes.NewBufferString(`{"carrier":"JD","tracking_no":"trk-audit-2","amount_cents":1500,"remark":"updated"}`))
	updateReq.Header.Set("Content-Type", "application/json")
	updateResp := httptest.NewRecorder()
	router.ServeHTTP(updateResp, updateReq)
	if updateResp.Code != http.StatusOK {
		t.Fatalf("update freight expected 200, got %d body=%s", updateResp.Code, updateResp.Body.String())
	}

	paidReq := httptest.NewRequest(http.MethodPost, "/freight-records/"+created.Data.ID+"/mark-paid", nil)
	paidResp := httptest.NewRecorder()
	router.ServeHTTP(paidResp, paidReq)
	if paidResp.Code != http.StatusOK {
		t.Fatalf("mark paid expected 200, got %d body=%s", paidResp.Code, paidResp.Body.String())
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/freight-records/"+created.Data.ID, nil)
	deleteResp := httptest.NewRecorder()
	router.ServeHTTP(deleteResp, deleteReq)
	if deleteResp.Code != http.StatusOK {
		t.Fatalf("delete freight expected 200, got %d body=%s", deleteResp.Code, deleteResp.Body.String())
	}

	var logs []entities.AuditLog
	if err := db.Where("doc_type = ? AND doc_id = ?", "FreightRecord", created.Data.ID).Order("created_at ASC").Find(&logs).Error; err != nil {
		t.Fatalf("load freight audit logs: %v", err)
	}
	if len(logs) != 4 {
		t.Fatalf("expected 4 freight audit logs, got %+v", logs)
	}
	gotActions := make([]string, 0, len(logs))
	for _, item := range logs {
		if item.ActorID != supplychaintest.UserManagerA {
			t.Fatalf("expected audit actor %q, got %+v", supplychaintest.UserManagerA, item)
		}
		gotActions = append(gotActions, item.Action)
	}
	wantActions := []string{"freight_record.created", "freight_record.updated", "freight_record.paid", "freight_record.deleted"}
	if !reflect.DeepEqual(gotActions, wantActions) {
		t.Fatalf("unexpected freight audit actions: got=%v want=%v", gotActions, wantActions)
	}
	if !strings.Contains(logs[1].DetailJSON, `"amount":1500`) {
		t.Fatalf("expected update audit detail to include new amount, got %s", logs[1].DetailJSON)
	}
}

func TestNotificationFeedCoversThreeSourcesAndUnreadCount(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	ctrl := newFreightNotificationController(t, db, time.Hour, nil)
	seedFreightBizDocs(t, db)
	taskID := seedWorkflowTaskNotification(t, db)
	rejectAt := time.Now().UTC().Add(-90 * time.Minute)
	rejectID := seedRejectedAudit(t, db, "order_request.rejected", "or_notify_a", "OR-A", supplychaintest.UserManagerB, rejectAt)
	purchaseRejectID := seedRejectedAudit(t, db, "purchase_inbound.rejected", "pi_store_a", "PI-A", supplychaintest.UserManagerB, rejectAt.Add(time.Minute))
	countRejectID := seedRejectedAudit(t, db, "stock_count.rejected", "sc_notify_a", "SC-A", supplychaintest.UserManagerB, rejectAt.Add(2*time.Minute))
	adjustRejectID := seedRejectedAudit(t, db, "stock_adjust.rejected", "sa_notify_a", "SA-A", supplychaintest.UserManagerB, rejectAt.Add(3*time.Minute))
	assetClaimRejectID := seedRejectedAudit(t, db, "asset_claim.rejected", "ac_notify_a", "AC-A", supplychaintest.UserManagerB, rejectAt.Add(4*time.Minute))
	assetRepairRejectID := seedRejectedAudit(t, db, "asset_repair.rejected", "ar_notify_a", "AR-A", supplychaintest.UserManagerB, rejectAt.Add(5*time.Minute))
	assetScrapRejectID := seedRejectedAudit(t, db, "asset_scrap.rejected", "as_notify_a", "AS-A", supplychaintest.UserManagerB, rejectAt.Add(6*time.Minute))
	seedRejectComment(t, db, "order_request", "or_notify_a", "库存不足", rejectAt)
	seedRejectComment(t, db, "stock_count", "sc_notify_a", "盘点数据异常", rejectAt.Add(2*time.Minute))
	seedRejectComment(t, db, "asset_claim", "ac_notify_a", "领用理由不足", rejectAt.Add(4*time.Minute))
	overdue := &entities.FreightRecord{
		ID:            "fr_overdue_a",
		No:            "FR-A",
		BizType:       "PurchaseInbound",
		BizID:         "pi_store_a",
		OrgNodeID:     supplychaintest.OrgStoreAID,
		AmountCents:   8800,
		PaymentStatus: "unpaid",
		CreatedBy:     supplychaintest.UserManagerA,
		CreatedAt:     time.Now().UTC().Add(-2 * time.Hour),
		UpdatedAt:     time.Now().UTC().Add(-2 * time.Hour),
	}
	if err := db.Create(overdue).Error; err != nil {
		t.Fatalf("seed overdue freight: %v", err)
	}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, supplychaintest.UserManagerA, "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:       supplychaintest.UserManagerA,
			BaseRole:     "store_manager",
			Mode:         authdomain.ScopeModeOrg,
			StoreIDs:     []string{supplychaintest.StoreAID},
			WarehouseIDs: []string{supplychaintest.WarehouseAID},
			OrgNodeIDs:   []string{supplychaintest.OrgStoreAID},
		})
		c.Next()
	})
	router.GET("/notifications", ctrl.ListNotifications)
	router.GET("/notifications/unread-count", ctrl.GetNotificationUnreadCount)

	feedReq := httptest.NewRequest(http.MethodGet, "/notifications?limit=10", nil)
	feedResp := httptest.NewRecorder()
	router.ServeHTTP(feedResp, feedReq)
	if feedResp.Code != http.StatusOK {
		t.Fatalf("notifications expected 200, got %d body=%s", feedResp.Code, feedResp.Body.String())
	}
	body := feedResp.Body.String()
	for _, want := range []string{taskID, rejectID, purchaseRejectID, countRejectID, adjustRejectID, assetClaimRejectID, assetRepairRejectID, assetScrapRejectID, overdue.ID} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected notification %s in body=%s", want, body)
		}
	}
	for _, want := range []string{"库存不足", "盘点数据异常", "领用理由不足", "采购入库单", "盘点单", "调整单", "固定资产领用单", "固定资产维修单", "固定资产报废单"} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected %q in notification body=%s", want, body)
		}
	}

	countReq := httptest.NewRequest(http.MethodGet, "/notifications/unread-count", nil)
	countResp := httptest.NewRecorder()
	router.ServeHTTP(countResp, countReq)
	if !bytes.Contains(countResp.Body.Bytes(), []byte(`"count":9`)) {
		t.Fatalf("expected unread count 9, got %s", countResp.Body.String())
	}
}

func TestNotificationSubscribeOptionsExposeConfiguredMiniappTemplates(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	ctrl := &Controllers{miniappConfig: configs.MiniappConfig{
		WorkflowSubscribeTemplateID: "tpl-workflow",
		RejectedSubscribeTemplateID: "tpl-rejected",
	}}
	router := gin.New()
	router.GET("/notifications/subscribe-options", ctrl.GetNotificationSubscribeOptions)

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/notifications/subscribe-options", nil))

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	body := resp.Body.String()
	if !strings.Contains(body, `"enabled":true`) ||
		!strings.Contains(body, `"template_id":"tpl-workflow"`) ||
		!strings.Contains(body, `"template_id":"tpl-rejected"`) {
		t.Fatalf("expected configured template ids in body=%s", body)
	}
}

func TestNotificationReadEndpointsAreIdempotentAndPublishSync(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	hub := livesync.NewHub()
	ctrl := newFreightNotificationController(t, db, time.Hour, hub)
	seedFreightBizDocs(t, db)
	taskID := seedWorkflowTaskNotification(t, db)
	rejectAt := time.Now().UTC().Add(-90 * time.Minute)
	seedRejectedAudit(t, db, "order_request.rejected", "or_notify_a", "OR-A", supplychaintest.UserManagerB, rejectAt)
	seedRejectComment(t, db, "order_request", "or_notify_a", "库存不足", rejectAt)
	if err := db.Create(&entities.FreightRecord{
		ID:            "fr_overdue_sync",
		No:            "FR-SYNC",
		BizType:       "PurchaseInbound",
		BizID:         "pi_store_a",
		OrgNodeID:     supplychaintest.OrgStoreAID,
		AmountCents:   100,
		PaymentStatus: "unpaid",
		CreatedBy:     supplychaintest.UserManagerA,
		CreatedAt:     time.Now().UTC().Add(-2 * time.Hour),
		UpdatedAt:     time.Now().UTC().Add(-2 * time.Hour),
	}).Error; err != nil {
		t.Fatalf("seed overdue freight for sync: %v", err)
	}

	events, unsubscribe := hub.Subscribe(context.Background())
	defer unsubscribe()

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, supplychaintest.UserManagerA, "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:     supplychaintest.UserManagerA,
			BaseRole:   "store_manager",
			Mode:       authdomain.ScopeModeOrg,
			StoreIDs:   []string{supplychaintest.StoreAID},
			OrgNodeIDs: []string{supplychaintest.OrgStoreAID},
		})
		c.Next()
	})
	router.POST("/notifications/:source_type/:source_id/read", ctrl.MarkNotificationRead)
	router.POST("/notifications/mark-all-read", ctrl.MarkAllNotificationsRead)
	router.GET("/notifications/unread-count", ctrl.GetNotificationUnreadCount)

	readReq := httptest.NewRequest(http.MethodPost, "/notifications/workflow_task/"+taskID+"/read", nil)
	readResp := httptest.NewRecorder()
	router.ServeHTTP(readResp, readReq)
	if readResp.Code != http.StatusOK {
		t.Fatalf("mark read expected 200, got %d body=%s", readResp.Code, readResp.Body.String())
	}
	expectLiveSyncEvent(t, events, []string{scopeDashboard, scopeAudit})

	readResp = httptest.NewRecorder()
	router.ServeHTTP(readResp, readReq)
	if readResp.Code != http.StatusOK {
		t.Fatalf("second mark read expected 200, got %d body=%s", readResp.Code, readResp.Body.String())
	}
	expectLiveSyncEvent(t, events, []string{scopeDashboard, scopeAudit})

	var states []entities.NotificationState
	if err := db.Where("user_id = ? AND source_type = ? AND source_id = ?", supplychaintest.UserManagerA, "workflow_task", taskID).Find(&states).Error; err != nil {
		t.Fatalf("load notification states: %v", err)
	}
	if len(states) != 1 || states[0].ReadAt == nil {
		t.Fatalf("expected one read state row, got %+v", states)
	}

	countReq := httptest.NewRequest(http.MethodGet, "/notifications/unread-count", nil)
	countResp := httptest.NewRecorder()
	router.ServeHTTP(countResp, countReq)
	if !bytes.Contains(countResp.Body.Bytes(), []byte(`"count":2`)) {
		t.Fatalf("expected unread count 2 after reading workflow task, got %s", countResp.Body.String())
	}

	markAllReq := httptest.NewRequest(http.MethodPost, "/notifications/mark-all-read", nil)
	markAllResp := httptest.NewRecorder()
	router.ServeHTTP(markAllResp, markAllReq)
	if markAllResp.Code != http.StatusOK {
		t.Fatalf("mark all read expected 200, got %d body=%s", markAllResp.Code, markAllResp.Body.String())
	}
	expectLiveSyncEvent(t, events, []string{scopeDashboard, scopeAudit})

	countResp = httptest.NewRecorder()
	router.ServeHTTP(countResp, countReq)
	if !bytes.Contains(countResp.Body.Bytes(), []byte(`"count":0`)) {
		t.Fatalf("expected unread count 0 after mark all read, got %s", countResp.Body.String())
	}
}

func TestNotificationUnreadCountDropsCompletedTaskAndHonorsScope(t *testing.T) {
	t.Parallel()

	db := openControllerTestDB(t)
	ctrl := newFreightNotificationController(t, db, time.Hour, nil)
	seedFreightBizDocs(t, db)
	taskID := seedWorkflowTaskNotification(t, db)

	managerA := &authdomain.ActorScope{
		UserID:     supplychaintest.UserManagerA,
		BaseRole:   "store_manager",
		Mode:       authdomain.ScopeModeOrg,
		StoreIDs:   []string{supplychaintest.StoreAID},
		OrgNodeIDs: []string{supplychaintest.OrgStoreAID},
	}
	managerB := &authdomain.ActorScope{
		UserID:     supplychaintest.UserManagerB,
		BaseRole:   "store_manager",
		Mode:       authdomain.ScopeModeOrg,
		StoreIDs:   []string{supplychaintest.StoreBID},
		OrgNodeIDs: []string{supplychaintest.OrgStoreBID},
	}

	count, err := ctrl.freightService.GetNotificationUnreadCount(context.Background(), managerA, supplychaintest.UserManagerA)
	if err != nil || count != 1 {
		t.Fatalf("manager A unread count before completion = %d err=%v", count, err)
	}
	countB, err := ctrl.freightService.GetNotificationUnreadCount(context.Background(), managerB, supplychaintest.UserManagerB)
	if err != nil || countB != 0 {
		t.Fatalf("manager B should not see store A task, count=%d err=%v", countB, err)
	}

	taskRepo := repo.NewWorkflowTaskRepository(db)
	task, err := taskRepo.GetByID(context.Background(), taskID)
	if err != nil || task == nil {
		t.Fatalf("load workflow task: %+v err=%v", task, err)
	}
	task.Status = "done"
	task.Action = "approve"
	now := time.Now().UTC()
	task.ActedAt = &now
	if err := taskRepo.Update(context.Background(), task); err != nil {
		t.Fatalf("complete workflow task: %v", err)
	}

	count, err = ctrl.freightService.GetNotificationUnreadCount(context.Background(), managerA, supplychaintest.UserManagerA)
	if err != nil || count != 0 {
		t.Fatalf("manager A unread count after completion = %d err=%v", count, err)
	}
}

func TestNotificationMutationRoutesPublishSyncScopes(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openControllerTestDB(t)
	hub := livesync.NewHub()
	ctrl := newFreightNotificationController(t, db, time.Hour, hub)
	seedFreightBizDocs(t, db)
	events, unsubscribe := hub.Subscribe(context.Background())
	defer unsubscribe()

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, supplychaintest.UserManagerA, "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:     supplychaintest.UserManagerA,
			BaseRole:   "store_manager",
			Mode:       authdomain.ScopeModeOrg,
			StoreIDs:   []string{supplychaintest.StoreAID},
			OrgNodeIDs: []string{supplychaintest.OrgStoreAID},
		})
		c.Next()
	})
	router.POST("/freight-records", ctrl.CreateFreightRecord)
	router.POST("/notifications/document_rejected/reject-1/dismiss", ctrl.DismissNotification)

	createReq := httptest.NewRequest(http.MethodPost, "/freight-records", bytes.NewBufferString(`{"biz_type":"PurchaseInbound","biz_id":"pi_store_a","carrier":"SF","tracking_no":"trk-sync","amount_cents":300}`))
	createReq.Header.Set("Content-Type", "application/json")
	createResp := httptest.NewRecorder()
	router.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("create freight expected 201, got %d body=%s", createResp.Code, createResp.Body.String())
	}
	expectLiveSyncEvent(t, events, []string{scopeSettlement, scopeDashboard, scopeAudit})

	dismissReq := httptest.NewRequest(http.MethodPost, "/notifications/document_rejected/reject-1/dismiss", nil)
	dismissResp := httptest.NewRecorder()
	router.ServeHTTP(dismissResp, dismissReq)
	if dismissResp.Code != http.StatusOK {
		t.Fatalf("dismiss notification expected 200, got %d body=%s", dismissResp.Code, dismissResp.Body.String())
	}
	expectLiveSyncEvent(t, events, []string{scopeDashboard, scopeAudit})
}

func TestExpectLiveSyncEventHelperOrder(t *testing.T) {
	t.Parallel()

	ch := make(chan livesync.Event, 1)
	ch <- livesync.Event{Scopes: []string{scopeDashboard, scopeAudit}}
	expectLiveSyncEvent(t, ch, []string{scopeDashboard, scopeAudit})

	if got, want := reflect.TypeOf(expectLiveSyncEvent).Kind(), reflect.Func; got != want {
		t.Fatalf("helper type changed unexpectedly: got=%v want=%v", got, want)
	}
}
