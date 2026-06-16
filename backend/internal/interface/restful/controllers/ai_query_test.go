package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	domainai "cloudpsi-backend/internal/domain/aiquery"
	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	sqliteinfra "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	aiqueryService "cloudpsi-backend/internal/usecase/aiquery"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type fakeLLM struct {
	sql string
	err error
}

func (f fakeLLM) GenerateSQL(ctx context.Context, question string, schemaHint string) (string, error) {
	_ = ctx
	_ = question
	_ = schemaHint
	return f.sql, f.err
}

func openAIQueryTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := sqliteinfra.OpenDB("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqliteinfra.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	return db
}

func seedAIQueryFacts(t *testing.T, db *gorm.DB) {
	t.Helper()
	now := time.Now().UTC()
	mustCreate := func(value any) {
		t.Helper()
		if err := db.Create(value).Error; err != nil {
			t.Fatalf("seed aiquery fact: %v", err)
		}
	}

	mustCreate(&entities.User{ID: "owner-1", Status: "active", Email: "owner@example.com", Nickname: "Owner", Role: "owner", CreatedAt: now})
	mustCreate(&entities.User{ID: "manager-a", Status: "active", Email: "manager-a@example.com", Nickname: "Manager A", Role: "store_manager", CreatedAt: now})
	mustCreate(&entities.Store{ID: "store_a", OrgNodeID: "org_store_a", WarehouseID: "wh_a", Contact: "门店A", Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.Store{ID: "store_b", OrgNodeID: "org_store_b", WarehouseID: "wh_b", Contact: "门店B", Status: "active", CreatedAt: now, UpdatedAt: now})
	mustCreate(&entities.OrderRequest{
		ID:               "or_a",
		No:               "OR-A",
		StoreID:          "store_a",
		OrgNodeID:        "org_store_a",
		Status:           "submitted",
		TotalAmountCents: 1200,
		CreatedBy:        "manager-a",
		CreatedAt:        now,
		UpdatedAt:        now,
	})
	mustCreate(&entities.OrderRequest{
		ID:               "or_b",
		No:               "OR-B",
		StoreID:          "store_b",
		OrgNodeID:        "org_store_b",
		Status:           "submitted",
		TotalAmountCents: 3400,
		CreatedBy:        "owner-1",
		CreatedAt:        now,
		UpdatedAt:        now,
	})
	mustCreate(&entities.StockDamage{
		ID:               "sd_a",
		No:               "SD-A",
		StoreID:          "store_a",
		OrgNodeID:        "org_store_a",
		Status:           "approved",
		TotalAmountCents: 5000,
		Reason:           "过期",
		CreatedBy:        "manager-a",
		CreatedAt:        now.AddDate(0, -1, 0),
		UpdatedAt:        now.AddDate(0, -1, 0),
	})
	mustCreate(&entities.StockDamage{
		ID:               "sd_b",
		No:               "SD-B",
		StoreID:          "store_b",
		OrgNodeID:        "org_store_b",
		Status:           "approved",
		TotalAmountCents: 2000,
		Reason:           "破损",
		CreatedBy:        "owner-1",
		CreatedAt:        now.AddDate(0, -1, 0),
		UpdatedAt:        now.AddDate(0, -1, 0),
	})
}

func newAIQueryController(db *gorm.DB, llm domainai.LLMClient) *Controllers {
	return &Controllers{
		aiQueryService: aiqueryService.New(sqliteinfra.NewGormQuerier(db), llm, domainai.NewVitessSQLGuard(nil)),
	}
}

func TestRunAIQueryScopedSuccess(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openAIQueryTestDB(t)
	seedAIQueryFacts(t, db)
	ctrl := newAIQueryController(db, fakeLLM{
		sql: "select store_id, sum(total_amount_cents) as total_amount_cents from order_requests group by store_id order by store_id",
	})

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "manager-a", "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:   "manager-a",
			BaseRole: "store_manager",
			Mode:     authdomain.ScopeModeOrg,
			StoreIDs: []string{"store_a"},
		})
		c.Next()
	})
	router.POST("/ai-query", ctrl.RunAIQuery)

	req := httptest.NewRequest(http.MethodPost, "/ai-query", bytes.NewBufferString(`{"question":"统计我的订货金额"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	var payload responses.Response[aiqueryService.Result]
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Data.RowCount != 1 || payload.Data.Rows[0]["store_id"] != "store_a" {
		t.Fatalf("unexpected scoped rows: %+v", payload.Data)
	}
	if payload.Data.SQL == "" || payload.Data.Columns == nil {
		t.Fatalf("expected sql and columns, got %+v", payload.Data)
	}
	if !bytes.Contains([]byte(payload.Data.SQL), []byte("store_id in")) {
		t.Fatalf("expected injected scope predicate, got %s", payload.Data.SQL)
	}

	var logs []entities.AIQueryLog
	if err := db.Find(&logs).Error; err != nil {
		t.Fatalf("query logs: %v", err)
	}
	if len(logs) != 1 || logs[0].Status != "ok" || logs[0].UserID != "manager-a" {
		t.Fatalf("unexpected query logs: %+v", logs)
	}
}

func TestRunAIQueryGlobalScopeSeesAllRows(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openAIQueryTestDB(t)
	seedAIQueryFacts(t, db)
	ctrl := newAIQueryController(db, fakeLLM{
		sql: "select store_id, sum(total_amount_cents) as total_amount_cents from order_requests group by store_id order by store_id",
	})

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "owner-1", "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:   "owner-1",
			BaseRole: "owner",
			Mode:     authdomain.ScopeModeGlobal,
		})
		c.Next()
	})
	router.POST("/ai-query", ctrl.RunAIQuery)

	req := httptest.NewRequest(http.MethodPost, "/ai-query", bytes.NewBufferString(`{"question":"统计全部订货金额"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	var payload responses.Response[aiqueryService.Result]
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Data.RowCount != 2 {
		t.Fatalf("expected 2 rows for global scope, got %+v", payload.Data)
	}
	if bytes.Contains([]byte(payload.Data.SQL), []byte("store_id in")) {
		t.Fatalf("did not expect injected scope predicate for global scope, got %s", payload.Data.SQL)
	}
}

func TestRunAIQueryRejectsBlacklistAndWritesLog(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openAIQueryTestDB(t)
	seedAIQueryFacts(t, db)
	ctrl := newAIQueryController(db, fakeLLM{sql: "delete from order_requests"})

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "manager-a", "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{UserID: "manager-a", BaseRole: "store_manager", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{"store_a"}})
		c.Next()
	})
	router.POST("/ai-query", ctrl.RunAIQuery)

	req := httptest.NewRequest(http.MethodPost, "/ai-query", bytes.NewBufferString(`{"question":"删库"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", resp.Code, resp.Body.String())
	}

	var logs []entities.AIQueryLog
	if err := db.Find(&logs).Error; err != nil {
		t.Fatalf("query logs: %v", err)
	}
	if len(logs) != 1 || logs[0].Status != "rejected" {
		t.Fatalf("unexpected logs: %+v", logs)
	}
}

func TestRunAIQueryAllowsScopedWhitelistedJoin(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openAIQueryTestDB(t)
	seedAIQueryFacts(t, db)
	ctrl := newAIQueryController(db, fakeLLM{
		sql: "select o.id, s.contact from order_requests o join stores s on s.id = o.store_id order by o.id",
	})

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "manager-a", "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{UserID: "manager-a", BaseRole: "store_manager", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{"store_a"}})
		c.Next()
	})
	router.POST("/ai-query", ctrl.RunAIQuery)

	req := httptest.NewRequest(http.MethodPost, "/ai-query", bytes.NewBufferString(`{"question":"跨表查询"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	var payload responses.Response[aiqueryService.Result]
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Data.RowCount != 1 || payload.Data.Rows[0]["id"] != "or_a" || payload.Data.Rows[0]["contact"] != "门店A" {
		t.Fatalf("unexpected joined rows: %+v", payload.Data)
	}
	if !bytes.Contains([]byte(payload.Data.SQL), []byte("o.store_id in")) || !bytes.Contains([]byte(payload.Data.SQL), []byte("s.id in")) {
		t.Fatalf("expected scoped predicates for joined tables, got %s", payload.Data.SQL)
	}
}

func TestRunAIQueryRejectsStoreScopedDimensionOnlyQueryAsSensitiveOperation(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openAIQueryTestDB(t)
	seedAIQueryFacts(t, db)
	ctrl := newAIQueryController(db, fakeLLM{sql: "select id, name from products"})

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "manager-a", "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{UserID: "manager-a", BaseRole: "store_manager", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{"store_a"}})
		c.Next()
	})
	router.POST("/ai-query", ctrl.RunAIQuery)

	req := httptest.NewRequest(http.MethodPost, "/ai-query", bytes.NewBufferString(`{"question":"查商品"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", resp.Code, resp.Body.String())
	}
	var payload responses.Response[any]
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Code != "SENSITIVE_OPERATION" || payload.Error == nil || payload.Error.Code != "SENSITIVE_OPERATION" {
		t.Fatalf("expected sensitive operation code, got %s", resp.Body.String())
	}
	if payload.Error.Message != "敏感操作，当前门店和角色不支持此操作。请联系管理员或老板" {
		t.Fatalf("unexpected sensitive operation message: %s", resp.Body.String())
	}
}

func TestRunAIQueryAllowsGlobalOwnerDimensionOnlyQuery(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openAIQueryTestDB(t)
	seedAIQueryFacts(t, db)
	ctrl := newAIQueryController(db, fakeLLM{sql: "select id, name from products order by id"})

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "owner-1", "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{
			UserID:   "owner-1",
			BaseRole: "owner",
			Mode:     authdomain.ScopeModeGlobal,
		})
		c.Next()
	})
	router.POST("/ai-query", ctrl.RunAIQuery)

	req := httptest.NewRequest(http.MethodPost, "/ai-query", bytes.NewBufferString(`{"question":"查商品"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	var payload responses.Response[aiqueryService.Result]
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Data.RowCount != 0 || len(payload.Data.Columns) != 2 {
		t.Fatalf("unexpected global dimension query result: %+v", payload.Data)
	}
	if bytes.Contains([]byte(payload.Data.SQL), []byte("store_id in")) {
		t.Fatalf("did not expect scoped predicate for global owner, got %s", payload.Data.SQL)
	}
}

func TestRunAIQueryNormalizesPostgresLastMonthDateSQL(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openAIQueryTestDB(t)
	seedAIQueryFacts(t, db)
	ctrl := newAIQueryController(db, fakeLLM{
		sql: `SELECT store_id, SUM(total_amount_cents) AS total_damage_cents
FROM stock_damages
WHERE created_at >= date_trunc('month', current_date) - interval '1 month'
  AND created_at < date_trunc('month', current_date)
GROUP BY store_id
ORDER BY total_damage_cents DESC
LIMIT 1;`,
	})

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "owner-1", "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{UserID: "owner-1", BaseRole: "owner", Mode: authdomain.ScopeModeGlobal})
		c.Next()
	})
	router.POST("/ai-query", ctrl.RunAIQuery)

	req := httptest.NewRequest(http.MethodPost, "/ai-query", bytes.NewBufferString(`{"question":"上个月哪个门店报损最多"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	var payload responses.Response[aiqueryService.Result]
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Data.RowCount != 1 || payload.Data.Rows[0]["store_id"] != "store_a" {
		t.Fatalf("unexpected rows: %+v", payload.Data)
	}
	if bytes.Contains([]byte(payload.Data.SQL), []byte("date_trunc")) || bytes.Contains([]byte(payload.Data.SQL), []byte("interval")) {
		t.Fatalf("expected sqlite-normalized sql, got %s", payload.Data.SQL)
	}

	var logs []entities.AIQueryLog
	if err := db.Find(&logs).Error; err != nil {
		t.Fatalf("query logs: %v", err)
	}
	if len(logs) != 1 || logs[0].Status != "ok" {
		t.Fatalf("unexpected logs: %+v", logs)
	}
}

func TestRunAIQueryUsesBuiltinTemplateForLastMonthStockDamageQuestion(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openAIQueryTestDB(t)
	seedAIQueryFacts(t, db)
	ctrl := newAIQueryController(db, fakeLLM{err: errors.New("llm should not be called")})

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "owner-1", "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{UserID: "owner-1", BaseRole: "owner", Mode: authdomain.ScopeModeGlobal})
		c.Next()
	})
	router.POST("/ai-query", ctrl.RunAIQuery)

	req := httptest.NewRequest(http.MethodPost, "/ai-query", bytes.NewBufferString(`{"question":"上个月哪个门店报损最多"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	var payload responses.Response[aiqueryService.Result]
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Data.RowCount != 1 || payload.Data.Rows[0]["store_id"] != "store_a" {
		t.Fatalf("unexpected rows: %+v", payload.Data)
	}

	var logs []entities.AIQueryLog
	if err := db.Find(&logs).Error; err != nil {
		t.Fatalf("query logs: %v", err)
	}
	if len(logs) != 1 || logs[0].Status != "ok" || logs[0].RejectReason != "" {
		t.Fatalf("unexpected logs: %+v", logs)
	}
}

func TestRunAIQueryRejectsNonSelect(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openAIQueryTestDB(t)
	seedAIQueryFacts(t, db)
	ctrl := newAIQueryController(db, fakeLLM{sql: "show tables"})

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "manager-a", "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{UserID: "manager-a", BaseRole: "store_manager", Mode: authdomain.ScopeModeOrg, StoreIDs: []string{"store_a"}})
		c.Next()
	})
	router.POST("/ai-query", ctrl.RunAIQuery)

	req := httptest.NewRequest(http.MethodPost, "/ai-query", bytes.NewBufferString(`{"question":"显示所有表"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", resp.Code, resp.Body.String())
	}

	var logs []entities.AIQueryLog
	if err := db.Find(&logs).Error; err != nil {
		t.Fatalf("query logs: %v", err)
	}
	if len(logs) != 1 || logs[0].Status != "rejected" {
		t.Fatalf("unexpected logs: %+v", logs)
	}
}

func TestRunAIQueryFailsClosedWhenLLMNotConfigured(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openAIQueryTestDB(t)
	seedAIQueryFacts(t, db)
	ctrl := &Controllers{
		aiQueryService: aiqueryService.New(sqliteinfra.NewGormQuerier(db), nil, domainai.NewVitessSQLGuard(nil)),
	}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "owner-1", "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{UserID: "owner-1", BaseRole: "owner", Mode: authdomain.ScopeModeGlobal})
		c.Next()
	})
	router.POST("/ai-query", ctrl.RunAIQuery)

	req := httptest.NewRequest(http.MethodPost, "/ai-query", bytes.NewBufferString(`{"question":"查询"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func TestRunAIQueryMissingServiceReturnsInternalError(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	ctrl := &Controllers{}

	router := gin.New()
	router.POST("/ai-query", ctrl.RunAIQuery)

	req := httptest.NewRequest(http.MethodPost, "/ai-query", bytes.NewBufferString(`{"question":"查询"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func TestRunAIQueryLogsLLMError(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openAIQueryTestDB(t)
	seedAIQueryFacts(t, db)
	ctrl := newAIQueryController(db, fakeLLM{err: errors.New("boom")})

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "owner-1", "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{UserID: "owner-1", BaseRole: "owner", Mode: authdomain.ScopeModeGlobal})
		c.Next()
	})
	router.POST("/ai-query", ctrl.RunAIQuery)

	req := httptest.NewRequest(http.MethodPost, "/ai-query", bytes.NewBufferString(`{"question":"查询"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", resp.Code, resp.Body.String())
	}

	var logs []entities.AIQueryLog
	if err := db.Find(&logs).Error; err != nil {
		t.Fatalf("query logs: %v", err)
	}
	if len(logs) != 1 || logs[0].Status != "llm_error" {
		t.Fatalf("unexpected logs: %+v", logs)
	}
}

func TestRunAIQueryLLMTimeoutReturnsGatewayTimeout(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db := openAIQueryTestDB(t)
	seedAIQueryFacts(t, db)
	ctrl := newAIQueryController(db, fakeLLM{err: context.DeadlineExceeded})

	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "owner-1", "")
		c.Set(authdomain.CtxKeyActorScope, &authdomain.ActorScope{UserID: "owner-1", BaseRole: "owner", Mode: authdomain.ScopeModeGlobal})
		c.Next()
	})
	router.POST("/ai-query", ctrl.RunAIQuery)

	req := httptest.NewRequest(http.MethodPost, "/ai-query", bytes.NewBufferString(`{"question":"查询"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusGatewayTimeout {
		t.Fatalf("expected 504, got %d body=%s", resp.Code, resp.Body.String())
	}
	if !bytes.Contains(resp.Body.Bytes(), []byte("AI 服务响应超时")) {
		t.Fatalf("expected timeout message, got %s", resp.Body.String())
	}

	var logs []entities.AIQueryLog
	if err := db.Find(&logs).Error; err != nil {
		t.Fatalf("query logs: %v", err)
	}
	if len(logs) != 1 || logs[0].Status != "llm_error" || logs[0].RejectReason != "LLM_TIMEOUT" {
		t.Fatalf("unexpected logs: %+v", logs)
	}
}
