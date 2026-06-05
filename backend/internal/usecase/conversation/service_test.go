package conversation

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	piService "cloudpsi-backend/internal/usecase/purchaseinbound"
	prService "cloudpsi-backend/internal/usecase/purchasereturn"
	soService "cloudpsi-backend/internal/usecase/salesoutbound"
	srService "cloudpsi-backend/internal/usecase/salesreturn"
	"cloudpsi-backend/internal/usecase/shared"
	saService "cloudpsi-backend/internal/usecase/stockadjust"
	scService "cloudpsi-backend/internal/usecase/stockcount"
	"gorm.io/gorm"
)

func openConversationTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := sqlite.OpenDB(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name()))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqlite.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	return db
}

func newConversationTestService(t *testing.T, db *gorm.DB) Contract {
	t.Helper()
	return New(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		newConversationPurchaseInboundService(db),
		newConversationPurchaseReturnService(db),
		newConversationSalesOutboundService(db),
		newConversationSalesReturnService(db),
		newConversationStockCountService(db),
		newConversationStockAdjustService(db),
	)
}

func newConversationSalesReturnService(db *gorm.DB) srService.Contract {
	return srService.New(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		repo.NewSalesOutboundRepository(db),
		repo.NewSalesReturnRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func newConversationSalesOutboundService(db *gorm.DB) soService.Contract {
	return soService.New(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		repo.NewSalesOutboundRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func newConversationPurchaseReturnService(db *gorm.DB) prService.Contract {
	return prService.New(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		repo.NewPurchaseInboundRepository(db),
		repo.NewPurchaseReturnRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func newConversationPurchaseInboundService(db *gorm.DB) piService.Contract {
	return piService.New(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		repo.NewPurchaseInboundRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func newConversationStockCountService(db *gorm.DB) scService.Contract {
	return scService.New(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		repo.NewStockCountRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func newConversationStockAdjustService(db *gorm.DB) saService.Contract {
	return saService.New(
		sqlite.NewGormQuerier(db),
		sqlite.NewGormTxManager(db),
		repo.NewStockAdjustRepository(db),
		repo.NewStockMovementRepository(db),
	)
}

func createCommittedDraft(t *testing.T, service Contract, userID string, messages ...string) *CommitResult {
	t.Helper()
	ctx := context.Background()
	conversation, err := service.CreateConversation(ctx, userID)
	if err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	for _, message := range messages {
		if _, _, err := service.SendMessage(ctx, userID, conversation.ID, message); err != nil {
			t.Fatalf("send message %q: %v", message, err)
		}
	}
	result, err := service.Commit(ctx, userID, conversation.ID)
	if err != nil {
		t.Fatalf("commit conversation: %v", err)
	}
	return result
}

func seedConversationAdminConsoleSettings(t *testing.T, db *gorm.DB, mutate func(*shared.AdminConsoleSettings)) {
	t.Helper()
	settings := shared.DefaultAdminConsoleSettings()
	if mutate != nil {
		mutate(&settings)
	}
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
}

func TestCommitPurchaseInboundStopsAtPendingReview(t *testing.T) {
	t.Parallel()

	db := openConversationTestDB(t)
	service := newConversationTestService(t, db)
	result := createCommittedDraft(t, service, "owner-1", "入库", "可乐 5 3.2", "杭州供应商")

	if result.DocType != "purchase_inbound" {
		t.Fatalf("unexpected doc type: %s", result.DocType)
	}
	if result.Status != shared.DocStatusPendingReview {
		t.Fatalf("unexpected status: %s", result.Status)
	}

	var doc entities.PurchaseInbound
	if err := db.First(&doc, "id = ?", result.DocID).Error; err != nil {
		t.Fatalf("load purchase doc: %v", err)
	}
	if doc.Status != shared.DocStatusPendingReview {
		t.Fatalf("doc status = %s, want %s", doc.Status, shared.DocStatusPendingReview)
	}
	if doc.ApprovedBy != "" || !doc.CompletedAt.IsZero() {
		t.Fatalf("purchase doc should not be approved yet: %+v", doc)
	}

	var ledgers []entities.SettlementLedger
	if err := db.Find(&ledgers, "source_doc_id = ?", doc.ID).Error; err != nil {
		t.Fatalf("load ledgers: %v", err)
	}
	if len(ledgers) != 0 {
		t.Fatalf("expected no ledger before approval, got %d", len(ledgers))
	}

	var movements []entities.StockMovement
	if err := db.Find(&movements, "doc_id = ?", doc.ID).Error; err != nil {
		t.Fatalf("load stock movements: %v", err)
	}
	if len(movements) != 0 {
		t.Fatalf("expected no stock movement before approval, got %d", len(movements))
	}
}

func TestCommitSalesOutboundStopsAtPendingReview(t *testing.T) {
	t.Parallel()

	db := openConversationTestDB(t)
	purchaseService := newConversationPurchaseInboundService(db)
	inbound, err := purchaseService.CreateDraft(context.Background(), piService.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "预置供应商",
		Lines:        []piService.LineParam{{ProductName: "纸巾", Qty: 10, UnitPriceCents: 500}},
	})
	if err != nil {
		t.Fatalf("seed inbound draft: %v", err)
	}
	if _, err := purchaseService.Submit(context.Background(), inbound.ID, "owner-1"); err != nil {
		t.Fatalf("submit inbound: %v", err)
	}
	if _, err := purchaseService.Approve(context.Background(), inbound.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve inbound: %v", err)
	}

	service := newConversationTestService(t, db)
	result := createCommittedDraft(t, service, "owner-1", "出库", "纸巾 4 8", "零售客户")

	if result.DocType != "sales_outbound" {
		t.Fatalf("unexpected doc type: %s", result.DocType)
	}
	if result.Status != shared.DocStatusPendingReview {
		t.Fatalf("unexpected status: %s", result.Status)
	}

	var doc entities.SalesOutbound
	if err := db.First(&doc, "id = ?", result.DocID).Error; err != nil {
		t.Fatalf("load sales doc: %v", err)
	}
	if doc.Status != shared.DocStatusPendingReview {
		t.Fatalf("doc status = %s, want %s", doc.Status, shared.DocStatusPendingReview)
	}
	if doc.ApprovedBy != "" || !doc.CompletedAt.IsZero() {
		t.Fatalf("sales doc should not be approved yet: %+v", doc)
	}

	var ledgers []entities.SettlementLedger
	if err := db.Find(&ledgers, "source_doc_id = ?", doc.ID).Error; err != nil {
		t.Fatalf("load ledgers: %v", err)
	}
	if len(ledgers) != 0 {
		t.Fatalf("expected no receivable ledger before approval, got %d", len(ledgers))
	}

	var movements []entities.StockMovement
	if err := db.Find(&movements, "doc_id = ?", doc.ID).Error; err != nil {
		t.Fatalf("load stock movements: %v", err)
	}
	if len(movements) != 0 {
		t.Fatalf("expected no stock movement before approval, got %d", len(movements))
	}
}

func TestCommitStockCountStopsAtPendingReview(t *testing.T) {
	t.Parallel()

	db := openConversationTestDB(t)
	service := newConversationTestService(t, db)
	result := createCommittedDraft(t, service, "owner-1", "盘点", "可乐 8")

	if result.DocType != "stock_count" {
		t.Fatalf("unexpected doc type: %s", result.DocType)
	}
	if result.Status != shared.DocStatusPendingReview {
		t.Fatalf("unexpected status: %s", result.Status)
	}

	var doc entities.StockCount
	if err := db.First(&doc, "id = ?", result.DocID).Error; err != nil {
		t.Fatalf("load stock count doc: %v", err)
	}
	if doc.Status != shared.DocStatusPendingReview {
		t.Fatalf("doc status = %s, want %s", doc.Status, shared.DocStatusPendingReview)
	}
	if doc.ApprovedBy != "" || !doc.CompletedAt.IsZero() {
		t.Fatalf("stock count doc should not be approved yet: %+v", doc)
	}

	var movements []entities.StockMovement
	if err := db.Find(&movements, "doc_id = ?", doc.ID).Error; err != nil {
		t.Fatalf("load stock movements: %v", err)
	}
	if len(movements) != 0 {
		t.Fatalf("expected no stock movement before approval, got %d", len(movements))
	}
}

func TestCommitStockAdjustStopsAtPendingReview(t *testing.T) {
	t.Parallel()

	db := openConversationTestDB(t)
	service := newConversationTestService(t, db)
	result := createCommittedDraft(t, service, "owner-1", "调整", "可乐 -2", "报损")

	if result.DocType != "stock_adjust" {
		t.Fatalf("unexpected doc type: %s", result.DocType)
	}
	if result.Status != shared.DocStatusPendingReview {
		t.Fatalf("unexpected status: %s", result.Status)
	}

	var doc entities.StockAdjust
	if err := db.First(&doc, "id = ?", result.DocID).Error; err != nil {
		t.Fatalf("load stock adjust doc: %v", err)
	}
	if doc.Status != shared.DocStatusPendingReview {
		t.Fatalf("doc status = %s, want %s", doc.Status, shared.DocStatusPendingReview)
	}
	if doc.ApprovedBy != "" || !doc.CompletedAt.IsZero() {
		t.Fatalf("stock adjust doc should not be approved yet: %+v", doc)
	}

	var movements []entities.StockMovement
	if err := db.Find(&movements, "doc_id = ?", doc.ID).Error; err != nil {
		t.Fatalf("load stock movements: %v", err)
	}
	if len(movements) != 0 {
		t.Fatalf("expected no stock movement before approval, got %d", len(movements))
	}
}

func TestCommitPurchaseReturnStopsAtPendingReview(t *testing.T) {
	t.Parallel()

	db := openConversationTestDB(t)
	purchaseService := newConversationPurchaseInboundService(db)
	inbound, err := purchaseService.CreateDraft(context.Background(), piService.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "退货供应商",
		Lines:        []piService.LineParam{{ProductName: "酸奶", Qty: 6, UnitPriceCents: 450}},
	})
	if err != nil {
		t.Fatalf("seed inbound draft: %v", err)
	}
	if _, err := purchaseService.Submit(context.Background(), inbound.ID, "owner-1"); err != nil {
		t.Fatalf("submit inbound: %v", err)
	}
	if _, err := purchaseService.Approve(context.Background(), inbound.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve inbound: %v", err)
	}

	service := newConversationTestService(t, db)
	result := createCommittedDraft(t, service, "owner-1", "采购退货", inbound.No)

	if result.DocType != "purchase_return" {
		t.Fatalf("unexpected doc type: %s", result.DocType)
	}
	if result.Status != shared.DocStatusPendingReview {
		t.Fatalf("unexpected status: %s", result.Status)
	}

	var doc entities.PurchaseReturn
	if err := db.First(&doc, "id = ?", result.DocID).Error; err != nil {
		t.Fatalf("load purchase return doc: %v", err)
	}
	if doc.Status != shared.DocStatusPendingReview {
		t.Fatalf("doc status = %s, want %s", doc.Status, shared.DocStatusPendingReview)
	}
}

func TestCommitSalesReturnStopsAtPendingReview(t *testing.T) {
	t.Parallel()

	db := openConversationTestDB(t)
	purchaseService := newConversationPurchaseInboundService(db)
	inbound, err := purchaseService.CreateDraft(context.Background(), piService.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "预置供应商",
		Lines:        []piService.LineParam{{ProductName: "饼干", Qty: 8, UnitPriceCents: 300}},
	})
	if err != nil {
		t.Fatalf("seed inbound draft: %v", err)
	}
	if _, err := purchaseService.Submit(context.Background(), inbound.ID, "owner-1"); err != nil {
		t.Fatalf("submit inbound: %v", err)
	}
	if _, err := purchaseService.Approve(context.Background(), inbound.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve inbound: %v", err)
	}
	salesService := newConversationSalesOutboundService(db)
	outbound, err := salesService.CreateDraft(context.Background(), soService.CreateDraftParams{
		CreatedBy:    "owner-1",
		CustomerName: "零售客户",
		Lines:        []soService.LineParam{{ProductName: "饼干", Qty: 2, UnitPriceCents: 650}},
	})
	if err != nil {
		t.Fatalf("seed outbound draft: %v", err)
	}
	if _, err := salesService.Submit(context.Background(), outbound.ID, "owner-1"); err != nil {
		t.Fatalf("submit outbound: %v", err)
	}
	if _, err := salesService.Approve(context.Background(), outbound.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve outbound: %v", err)
	}

	service := newConversationTestService(t, db)
	result := createCommittedDraft(t, service, "owner-1", "销售退货", outbound.No)

	if result.DocType != "sales_return" {
		t.Fatalf("unexpected doc type: %s", result.DocType)
	}
	if result.Status != shared.DocStatusPendingReview {
		t.Fatalf("unexpected status: %s", result.Status)
	}

	var doc entities.SalesReturn
	if err := db.First(&doc, "id = ?", result.DocID).Error; err != nil {
		t.Fatalf("load sales return doc: %v", err)
	}
	if doc.Status != shared.DocStatusPendingReview {
		t.Fatalf("doc status = %s, want %s", doc.Status, shared.DocStatusPendingReview)
	}
}

func TestCommitPurchaseReturnAfterQuantityEdit(t *testing.T) {
	t.Parallel()

	db := openConversationTestDB(t)
	purchaseService := newConversationPurchaseInboundService(db)
	inbound, err := purchaseService.CreateDraft(context.Background(), piService.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "退货供应商",
		Lines:        []piService.LineParam{{ProductName: "牛奶", Qty: 6, UnitPriceCents: 500}},
	})
	if err != nil {
		t.Fatalf("seed inbound draft: %v", err)
	}
	if _, err := purchaseService.Submit(context.Background(), inbound.ID, "owner-1"); err != nil {
		t.Fatalf("submit inbound: %v", err)
	}
	if _, err := purchaseService.Approve(context.Background(), inbound.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve inbound: %v", err)
	}

	service := newConversationTestService(t, db)
	ctx := context.Background()
	conv, err := service.CreateConversation(ctx, "owner-1")
	if err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	messages := []string{"采购退货", inbound.No, "改数量 2", "加备注 部分退货"}
	for _, message := range messages {
		if _, _, err := service.SendMessage(ctx, "owner-1", conv.ID, message); err != nil {
			t.Fatalf("send message %q: %v", message, err)
		}
	}
	result, err := service.Commit(ctx, "owner-1", conv.ID)
	if err != nil {
		t.Fatalf("commit conversation: %v", err)
	}

	var doc entities.PurchaseReturn
	if err := db.Preload("Lines").First(&doc, "id = ?", result.DocID).Error; err != nil {
		t.Fatalf("load purchase return doc: %v", err)
	}
	if doc.Remark != "部分退货" {
		t.Fatalf("unexpected return remark: %s", doc.Remark)
	}
	if len(doc.Lines) != 1 || doc.Lines[0].Qty != 2 {
		t.Fatalf("unexpected return lines: %+v", doc.Lines)
	}
}

func TestCommitSalesReturnAfterSourceSwitch(t *testing.T) {
	t.Parallel()

	db := openConversationTestDB(t)
	purchaseService := newConversationPurchaseInboundService(db)
	for _, product := range []string{"面包", "可颂"} {
		inbound, err := purchaseService.CreateDraft(context.Background(), piService.CreateDraftParams{
			CreatedBy:    "owner-1",
			SupplierName: "预置供应商",
			Lines:        []piService.LineParam{{ProductName: product, Qty: 10, UnitPriceCents: 300}},
		})
		if err != nil {
			t.Fatalf("seed inbound draft: %v", err)
		}
		if _, err := purchaseService.Submit(context.Background(), inbound.ID, "owner-1"); err != nil {
			t.Fatalf("submit inbound: %v", err)
		}
		if _, err := purchaseService.Approve(context.Background(), inbound.ID, "owner-1", "owner"); err != nil {
			t.Fatalf("approve inbound: %v", err)
		}
	}
	salesService := newConversationSalesOutboundService(db)
	first, err := salesService.CreateDraft(context.Background(), soService.CreateDraftParams{
		CreatedBy:    "owner-1",
		CustomerName: "零售客户",
		Lines:        []soService.LineParam{{ProductName: "面包", Qty: 2, UnitPriceCents: 700}},
	})
	if err != nil {
		t.Fatalf("seed first outbound: %v", err)
	}
	if _, err := salesService.Submit(context.Background(), first.ID, "owner-1"); err != nil {
		t.Fatalf("submit first outbound: %v", err)
	}
	if _, err := salesService.Approve(context.Background(), first.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve first outbound: %v", err)
	}
	second, err := salesService.CreateDraft(context.Background(), soService.CreateDraftParams{
		CreatedBy:    "owner-1",
		CustomerName: "零售客户",
		Lines:        []soService.LineParam{{ProductName: "可颂", Qty: 3, UnitPriceCents: 800}},
	})
	if err != nil {
		t.Fatalf("seed second outbound: %v", err)
	}
	if _, err := salesService.Submit(context.Background(), second.ID, "owner-1"); err != nil {
		t.Fatalf("submit second outbound: %v", err)
	}
	if _, err := salesService.Approve(context.Background(), second.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve second outbound: %v", err)
	}

	service := newConversationTestService(t, db)
	ctx := context.Background()
	conv, err := service.CreateConversation(ctx, "owner-1")
	if err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	messages := []string{"销售退货", first.No, "改原单 " + second.No, "可颂 1"}
	for _, message := range messages {
		if _, _, err := service.SendMessage(ctx, "owner-1", conv.ID, message); err != nil {
			t.Fatalf("send message %q: %v", message, err)
		}
	}
	result, err := service.Commit(ctx, "owner-1", conv.ID)
	if err != nil {
		t.Fatalf("commit conversation: %v", err)
	}

	var doc entities.SalesReturn
	if err := db.Preload("Lines").First(&doc, "id = ?", result.DocID).Error; err != nil {
		t.Fatalf("load sales return doc: %v", err)
	}
	if doc.SourceDocNo != second.No {
		t.Fatalf("expected switched source doc %s, got %s", second.No, doc.SourceDocNo)
	}
	if len(doc.Lines) != 1 || doc.Lines[0].ProductName != "可颂" || doc.Lines[0].Qty != 1 {
		t.Fatalf("unexpected sales return lines: %+v", doc.Lines)
	}
}

func TestQueryInventoryConversation(t *testing.T) {
	t.Parallel()

	db := openConversationTestDB(t)
	purchaseService := newConversationPurchaseInboundService(db)
	doc, err := purchaseService.CreateDraft(context.Background(), piService.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "库存供应商",
		Lines:        []piService.LineParam{{ProductName: "橙汁", Qty: 7, UnitPriceCents: 420}},
	})
	if err != nil {
		t.Fatalf("create inbound: %v", err)
	}
	if _, err := purchaseService.Submit(context.Background(), doc.ID, "owner-1"); err != nil {
		t.Fatalf("submit inbound: %v", err)
	}
	if _, err := purchaseService.Approve(context.Background(), doc.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve inbound: %v", err)
	}

	service := newConversationTestService(t, db)
	conv, err := service.CreateConversation(context.Background(), "owner-1")
	if err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	reply, draft, err := service.SendMessage(context.Background(), "owner-1", conv.ID, "查库存 橙汁")
	if err != nil {
		t.Fatalf("send inventory query: %v", err)
	}
	if reply.Type != "INFO" || !strings.Contains(reply.Text, "橙汁：7") {
		t.Fatalf("unexpected inventory reply: %+v", reply)
	}
	if draft.Intent != "stock.query" {
		t.Fatalf("unexpected draft intent: %s", draft.Intent)
	}
}

func TestQueryDocumentsConversation(t *testing.T) {
	t.Parallel()

	db := openConversationTestDB(t)
	purchaseService := newConversationPurchaseInboundService(db)
	doc, err := purchaseService.CreateDraft(context.Background(), piService.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "待审核供应商",
		Lines:        []piService.LineParam{{ProductName: "矿泉水", Qty: 2, UnitPriceCents: 200}},
	})
	if err != nil {
		t.Fatalf("create inbound: %v", err)
	}
	if _, err := purchaseService.Submit(context.Background(), doc.ID, "owner-1"); err != nil {
		t.Fatalf("submit inbound: %v", err)
	}

	service := newConversationTestService(t, db)
	conv, err := service.CreateConversation(context.Background(), "owner-1")
	if err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	reply, draft, err := service.SendMessage(context.Background(), "owner-1", conv.ID, "查单据 采购 待审核")
	if err != nil {
		t.Fatalf("send document query: %v", err)
	}
	if reply.Type != "INFO" || !strings.Contains(reply.Text, doc.No) || !strings.Contains(reply.Text, shared.DocStatusPendingReview) {
		t.Fatalf("unexpected document reply: %+v", reply)
	}
	if draft.Intent != "document.query" {
		t.Fatalf("unexpected draft intent: %s", draft.Intent)
	}
}

func TestCreateMasterDataConversation(t *testing.T) {
	t.Parallel()

	db := openConversationTestDB(t)
	service := newConversationTestService(t, db)
	conv, err := service.CreateConversation(context.Background(), "owner-1")
	if err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	reply, draft, err := service.SendMessage(context.Background(), "owner-1", conv.ID, "建商品 燕麦奶")
	if err != nil {
		t.Fatalf("send masterdata create: %v", err)
	}
	if reply.Type != "INFO" || !strings.Contains(reply.Text, "燕麦奶") {
		t.Fatalf("unexpected masterdata reply: %+v", reply)
	}
	if draft.Intent != "masterdata.create" {
		t.Fatalf("unexpected draft intent: %s", draft.Intent)
	}

	var product entities.Product
	if err := db.First(&product, "name = ?", "燕麦奶").Error; err != nil {
		t.Fatalf("load created product: %v", err)
	}
}

func TestCommitPurchaseInboundAfterDraftEdits(t *testing.T) {
	t.Parallel()

	db := openConversationTestDB(t)
	service := newConversationTestService(t, db)
	ctx := context.Background()
	conv, err := service.CreateConversation(ctx, "owner-1")
	if err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	messages := []string{"入库", "可乐 5 3.2", "杭州供应商", "改数量 8", "改单价 4.5", "加备注 急单"}
	for _, message := range messages {
		if _, _, err := service.SendMessage(ctx, "owner-1", conv.ID, message); err != nil {
			t.Fatalf("send message %q: %v", message, err)
		}
	}
	result, err := service.Commit(ctx, "owner-1", conv.ID)
	if err != nil {
		t.Fatalf("commit conversation: %v", err)
	}

	var doc entities.PurchaseInbound
	if err := db.Preload("Lines").First(&doc, "id = ?", result.DocID).Error; err != nil {
		t.Fatalf("load purchase doc: %v", err)
	}
	if doc.Remark != "急单" {
		t.Fatalf("unexpected remark: %s", doc.Remark)
	}
	if len(doc.Lines) != 1 {
		t.Fatalf("unexpected line count: %d", len(doc.Lines))
	}
	if doc.Lines[0].Qty != 8 || doc.Lines[0].UnitPriceCents != 450 {
		t.Fatalf("unexpected line after edits: %+v", doc.Lines[0])
	}
}

func TestConversationNormalizesPurchasePriceWithoutEditPermission(t *testing.T) {
	t.Parallel()

	db := openConversationTestDB(t)
	if err := db.Create(&entities.Product{
		ID:                        "product-chat-purchase",
		Status:                    "active",
		Name:                      "默认价可乐",
		DefaultPurchasePriceCents: 320,
		DefaultTaxRateBps:         1300,
		TaxMode:                   "EXCLUSIVE",
		CreatedAt:                 time.Now().UTC(),
		UpdatedAt:                 time.Now().UTC(),
	}).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}
	seedConversationAdminConsoleSettings(t, db, func(settings *shared.AdminConsoleSettings) {
		settings.Permissions.Buyer.EditPurchasePrice = false
	})

	service := newConversationTestService(t, db)
	ctx := shared.WithActorRole(context.Background(), "buyer")
	conv, err := service.CreateConversation(ctx, "buyer-1")
	if err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	if _, _, err := service.SendMessage(ctx, "buyer-1", conv.ID, "入库"); err != nil {
		t.Fatalf("start conversation: %v", err)
	}
	reply, draft, err := service.SendMessage(ctx, "buyer-1", conv.ID, "默认价可乐 5 4.5")
	if err != nil {
		t.Fatalf("send line: %v", err)
	}
	if !strings.Contains(reply.Text, "当前角色没有采购改价权限") {
		t.Fatalf("expected permission note, got %+v", reply)
	}
	if got, _ := intValue(draft.Lines[0]["unit_price_cents"]); got != 320 {
		t.Fatalf("expected normalized purchase price 320, got %+v", draft.Lines[0])
	}
	if _, _, err := service.SendMessage(ctx, "buyer-1", conv.ID, "杭州供应商"); err != nil {
		t.Fatalf("send supplier: %v", err)
	}
	result, err := service.Commit(ctx, "buyer-1", conv.ID)
	if err != nil {
		t.Fatalf("commit conversation: %v", err)
	}

	var doc entities.PurchaseInbound
	if err := db.Preload("Lines").First(&doc, "id = ?", result.DocID).Error; err != nil {
		t.Fatalf("load purchase doc: %v", err)
	}
	if len(doc.Lines) != 1 || doc.Lines[0].UnitPriceCents != 320 {
		t.Fatalf("unexpected purchase lines after conversation commit: %+v", doc.Lines)
	}
}

func TestConversationNormalizesSalesPriceWithoutEditPermission(t *testing.T) {
	t.Parallel()

	db := openConversationTestDB(t)
	if err := db.Create(&entities.Product{
		ID:                    "product-chat-sales",
		Status:                "active",
		Name:                  "默认价纸巾",
		DefaultSalePriceCents: 680,
		DefaultTaxRateBps:     600,
		TaxMode:               "EXCLUSIVE",
		CreatedAt:             time.Now().UTC(),
		UpdatedAt:             time.Now().UTC(),
	}).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}
	seedConversationAdminConsoleSettings(t, db, func(settings *shared.AdminConsoleSettings) {
		settings.Permissions.Seller.EditSalesPrice = false
	})

	service := newConversationTestService(t, db)
	ctx := shared.WithActorRole(context.Background(), "seller")
	conv, err := service.CreateConversation(ctx, "seller-1")
	if err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	if _, _, err := service.SendMessage(ctx, "seller-1", conv.ID, "出库"); err != nil {
		t.Fatalf("start conversation: %v", err)
	}
	reply, draft, err := service.SendMessage(ctx, "seller-1", conv.ID, "默认价纸巾 2 10")
	if err != nil {
		t.Fatalf("send line: %v", err)
	}
	if !strings.Contains(reply.Text, "当前角色没有销售改价权限") {
		t.Fatalf("expected permission note, got %+v", reply)
	}
	if got, _ := intValue(draft.Lines[0]["unit_price_cents"]); got != 680 {
		t.Fatalf("expected normalized sales price 680, got %+v", draft.Lines[0])
	}
	if _, _, err := service.SendMessage(ctx, "seller-1", conv.ID, "零售客户"); err != nil {
		t.Fatalf("send customer: %v", err)
	}
	result, err := service.Commit(ctx, "seller-1", conv.ID)
	if err != nil {
		t.Fatalf("commit conversation: %v", err)
	}

	var doc entities.SalesOutbound
	if err := db.Preload("Lines").First(&doc, "id = ?", result.DocID).Error; err != nil {
		t.Fatalf("load sales doc: %v", err)
	}
	if len(doc.Lines) != 1 || doc.Lines[0].UnitPriceCents != 680 {
		t.Fatalf("unexpected sales lines after conversation commit: %+v", doc.Lines)
	}
}

func TestDeleteAndAppendDraftLineBeforeCommit(t *testing.T) {
	t.Parallel()

	db := openConversationTestDB(t)
	purchaseService := newConversationPurchaseInboundService(db)
	inbound, err := purchaseService.CreateDraft(context.Background(), piService.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "预置供应商",
		Lines:        []piService.LineParam{{ProductName: "纸巾", Qty: 10, UnitPriceCents: 500}},
	})
	if err != nil {
		t.Fatalf("seed inbound draft: %v", err)
	}
	if _, err := purchaseService.Submit(context.Background(), inbound.ID, "owner-1"); err != nil {
		t.Fatalf("submit inbound: %v", err)
	}
	if _, err := purchaseService.Approve(context.Background(), inbound.ID, "owner-1", "owner"); err != nil {
		t.Fatalf("approve inbound: %v", err)
	}

	service := newConversationTestService(t, db)
	ctx := context.Background()
	conv, err := service.CreateConversation(ctx, "owner-1")
	if err != nil {
		t.Fatalf("create conversation: %v", err)
	}
	messages := []string{"出库", "纸巾 3 8", "零售客户", "删除一行", "再来一行 雪碧 4 6.5"}
	for _, message := range messages {
		reply, _, err := service.SendMessage(ctx, "owner-1", conv.ID, message)
		if err != nil {
			t.Fatalf("send message %q: %v", message, err)
		}
		if message == "删除一行" && reply.Type != "QUESTION" {
			t.Fatalf("expected question after delete, got %+v", reply)
		}
	}
	result, err := service.Commit(ctx, "owner-1", conv.ID)
	if err != nil {
		t.Fatalf("commit conversation: %v", err)
	}

	var doc entities.SalesOutbound
	if err := db.Preload("Lines").First(&doc, "id = ?", result.DocID).Error; err != nil {
		t.Fatalf("load sales doc: %v", err)
	}
	if len(doc.Lines) != 1 {
		t.Fatalf("unexpected line count: %d", len(doc.Lines))
	}
	if doc.Lines[0].ProductName != "雪碧" || doc.Lines[0].Qty != 4 || doc.Lines[0].UnitPriceCents != 650 {
		t.Fatalf("unexpected sales line after replace: %+v", doc.Lines[0])
	}
}
