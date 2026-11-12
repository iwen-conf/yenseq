package purchaseinbound

import (
	"context"
	"errors"
	"testing"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"cloudpsi-backend/internal/usecase/shared"
)

type failingStockMovement struct {
	repositories.StockMovement
	err error
}

func (f failingStockMovement) CreateManyWithQuerier(ctx context.Context, q repositories.Querier, items []entities.StockMovement) error {
	if err := f.StockMovement.CreateManyWithQuerier(ctx, q, items); err != nil {
		return err
	}
	return f.err
}

func TestPurchaseApproveRollsBackMovementAndActionRecordOnFailure(t *testing.T) {
	t.Parallel()

	db, ctx, service, doc := purchasePostingFixture(t)
	if _, err := service.Submit(shared.WithIdempotencyKey(ctx, "fault-submit"), doc.ID, "owner_a"); err != nil {
		t.Fatalf("submit: %v", err)
	}
	q := sqlite.NewGormQuerier(db)
	tx := sqlite.NewGormTxManager(db)
	failing := failingStockMovement{StockMovement: repo.NewStockMovementRepository(db), err: errors.New("injected payable failure")}
	approveService := New(q, tx, repo.NewPurchaseInboundRepository(db), failing)
	_, err := approveService.Approve(shared.WithIdempotencyKey(ctx, "fault-approve"), doc.ID, "owner_a", "owner")
	if err == nil || err.Error() != "injected payable failure" {
		t.Fatalf("expected injected failure, got %v", err)
	}
	assertPurchasePosting(t, db, doc.ID, shared.DocStatusPendingReview, 10, 0, 0)
	var actions int64
	if err := db.Model(&entities.PurchaseInboundActionIdempotency{}).Where("document_id = ? AND action = ?", doc.ID, "approve").Count(&actions).Error; err != nil {
		t.Fatal(err)
	}
	if actions != 0 {
		t.Fatalf("rolled-back approval left %d action records", actions)
	}
}
