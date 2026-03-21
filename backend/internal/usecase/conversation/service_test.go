package conversation

import (
	"context"
	"fmt"
	"testing"

	"cloudpsi-backend/internal/domain/entities"
	sqlite "cloudpsi-backend/internal/infrastructure/persistence/sqlite"
	piUC "cloudpsi-backend/internal/usecase/purchaseinbound"
	soUC "cloudpsi-backend/internal/usecase/salesoutbound"
	"cloudpsi-backend/internal/usecase/shared"
	saUC "cloudpsi-backend/internal/usecase/stockadjust"
	scUC "cloudpsi-backend/internal/usecase/stockcount"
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
	return NewService(
		piUC.NewService(db),
		soUC.NewService(db),
		scUC.NewService(db),
		saUC.NewService(db),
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
	purchaseService := piUC.NewService(db)
	inbound, err := purchaseService.CreateDraft(context.Background(), piUC.CreateDraftParams{
		CreatedBy:    "owner-1",
		SupplierName: "预置供应商",
		Lines:        []piUC.LineParam{{ProductName: "纸巾", Qty: 10, UnitPriceCents: 500}},
	})
	if err != nil {
		t.Fatalf("seed inbound draft: %v", err)
	}
	if _, err := purchaseService.Submit(context.Background(), inbound.ID, "owner-1"); err != nil {
		t.Fatalf("submit inbound: %v", err)
	}
	if _, err := purchaseService.Approve(context.Background(), inbound.ID, "owner-1"); err != nil {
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
