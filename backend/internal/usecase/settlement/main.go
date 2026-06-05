package settlement

import (
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"context"
	"errors"
	"fmt"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/usecase/shared"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) Contract {
	return &Service{db: db}
}

func (s *Service) ListLedgers(ctx context.Context, p ListLedgersParams) ([]entities.SettlementLedger, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	limit := p.Limit
	if limit <= 0 {
		limit = 100
	}
	q := s.db.WithContext(ctx).Order("occurred_at desc").Limit(limit)
	if v := strings.TrimSpace(p.Direction); v != "" {
		q = q.Where("direction = ?", v)
	}
	if v := strings.TrimSpace(p.CounterpartyType); v != "" {
		q = q.Where("counterparty_type = ?", v)
	}
	if v := strings.TrimSpace(p.Status); v != "" {
		q = q.Where("status = ?", v)
	}
	if v := strings.TrimSpace(p.CounterpartyName); v != "" {
		q = q.Where("counterparty_name like ?", "%"+v+"%")
	}
	var items []entities.SettlementLedger
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Service) GetLedger(ctx context.Context, id string) (*entities.SettlementLedger, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	var item entities.SettlementLedger
	if err := s.db.WithContext(ctx).First(&item, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (s *Service) ListTransactions(ctx context.Context, p ListTransactionsParams) ([]entities.SettlementTransaction, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	limit := p.Limit
	if limit <= 0 {
		limit = 100
	}
	q := s.db.WithContext(ctx).Order("occurred_at desc").Limit(limit)
	if v := strings.TrimSpace(p.LedgerID); v != "" {
		q = q.Where("ledger_id = ?", v)
	}
	var items []entities.SettlementTransaction
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Service) RegisterReceipt(ctx context.Context, p RegisterTxParams) (*RegisterTxResult, error) {
	return s.registerTx(ctx, shared.SettlementTxDirectionReceipt, "settlement.receipt_registered", p)
}

func (s *Service) RegisterPayment(ctx context.Context, p RegisterTxParams) (*RegisterTxResult, error) {
	return s.registerTx(ctx, shared.SettlementTxDirectionPayment, "settlement.payment_registered", p)
}

func (s *Service) registerTx(ctx context.Context, direction, auditAction string, p RegisterTxParams) (*RegisterTxResult, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	if err := shared.EnsureAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), p.ActorRole, shared.PermissionManageSettlement, "owner", "admin"); err != nil {
		return nil, err
	}
	var ledger *entities.SettlementLedger
	var txRecord *entities.SettlementTransaction
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		ledger, txRecord, err = shared.ApplyTransaction(ctx, sqlitepersist.NewGormTxQuerier(tx), shared.ApplyTransactionParams{
			LedgerID:       p.LedgerID,
			Direction:      direction,
			AmountCents:    p.AmountCents,
			OccurredAt:     p.OccurredAt,
			Remark:         p.Remark,
			Attachments:    p.Attachments,
			CreatedBy:      p.CreatedBy,
			IdempotencyKey: p.IdempotencyKey,
		})
		if err != nil {
			return err
		}
		return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), auditAction, "SettlementLedger", ledger.ID, ledger.SourceDocNo, p.CreatedBy, map[string]any{
			"ledger_id":                ledger.ID,
			"transaction_id":           txRecord.ID,
			"transaction_direction":    txRecord.Direction,
			"amount_cents":             txRecord.AmountCents,
			"amount_outstanding_cents": ledger.AmountOutstandingCents,
			"attachment_count":         len(txRecord.Attachments),
			"status":                   ledger.Status,
		})
	})
	if err != nil {
		return nil, err
	}
	return &RegisterTxResult{Ledger: ledger, Transaction: txRecord}, nil
}

func (s *Service) ListCounterpartySummary(ctx context.Context, p ListSummaryParams) ([]CounterpartySummary, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	limit := p.Limit
	if limit <= 0 {
		limit = 100
	}
	type row struct {
		CounterpartyID             string
		CounterpartyName           string
		OpenLedgerCount            int64
		ReceivableOpenLedgerCount  int64
		PayableOpenLedgerCount     int64
		AmountDueCents             int64
		AmountSettledCents         int64
		AmountOutstandingCents     int64
		ReceivableDueCents         int64
		ReceivableSettledCents     int64
		ReceivableOutstandingCents int64
		PayableDueCents            int64
		PayableSettledCents        int64
		PayableOutstandingCents    int64
		NetOutstandingCents        int64
	}
	receivable := shared.SettlementDirectionReceivable
	payable := shared.SettlementDirectionPayable
	q := s.db.WithContext(ctx).
		Model(&entities.SettlementLedger{}).
		Select(fmt.Sprintf(
			"counterparty_id as counterparty_id, "+
				"counterparty_name as counterparty_name, "+
				"sum(case when amount_outstanding_cents > 0 then 1 else 0 end) as open_ledger_count, "+
				"sum(case when direction = '%s' and amount_outstanding_cents > 0 then 1 else 0 end) as receivable_open_ledger_count, "+
				"sum(case when direction = '%s' and amount_outstanding_cents > 0 then 1 else 0 end) as payable_open_ledger_count, "+
				"coalesce(sum(amount_due_cents),0) as amount_due_cents, "+
				"coalesce(sum(amount_settled_cents),0) as amount_settled_cents, "+
				"coalesce(sum(amount_outstanding_cents),0) as amount_outstanding_cents, "+
				"coalesce(sum(case when direction = '%s' then amount_due_cents else 0 end),0) as receivable_due_cents, "+
				"coalesce(sum(case when direction = '%s' then amount_settled_cents else 0 end),0) as receivable_settled_cents, "+
				"coalesce(sum(case when direction = '%s' then amount_outstanding_cents else 0 end),0) as receivable_outstanding_cents, "+
				"coalesce(sum(case when direction = '%s' then amount_due_cents else 0 end),0) as payable_due_cents, "+
				"coalesce(sum(case when direction = '%s' then amount_settled_cents else 0 end),0) as payable_settled_cents, "+
				"coalesce(sum(case when direction = '%s' then amount_outstanding_cents else 0 end),0) as payable_outstanding_cents, "+
				"coalesce(sum(case when direction = '%s' then amount_outstanding_cents else 0 end),0) - "+
				"coalesce(sum(case when direction = '%s' then amount_outstanding_cents else 0 end),0) as net_outstanding_cents",
			receivable,
			payable,
			receivable,
			receivable,
			receivable,
			payable,
			payable,
			payable,
			receivable,
			payable,
		)).
		Group("counterparty_id, counterparty_name").
		Order("amount_outstanding_cents desc, counterparty_name asc").
		Limit(limit)
	if v := strings.TrimSpace(p.CounterpartyType); v != "" {
		q = q.Where("counterparty_type = ?", v)
	}
	if v := strings.TrimSpace(p.Keyword); v != "" {
		q = q.Where("counterparty_name like ?", "%"+v+"%")
	}
	var rows []row
	if err := q.Scan(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]CounterpartySummary, 0, len(rows))
	for _, r := range rows {
		items = append(items, CounterpartySummary{
			CounterpartyID:             r.CounterpartyID,
			CounterpartyName:           r.CounterpartyName,
			OpenLedgerCount:            r.OpenLedgerCount,
			ReceivableOpenLedgerCount:  r.ReceivableOpenLedgerCount,
			PayableOpenLedgerCount:     r.PayableOpenLedgerCount,
			AmountDueCents:             r.AmountDueCents,
			AmountSettledCents:         r.AmountSettledCents,
			AmountOutstandingCents:     r.AmountOutstandingCents,
			ReceivableDueCents:         r.ReceivableDueCents,
			ReceivableSettledCents:     r.ReceivableSettledCents,
			ReceivableOutstandingCents: r.ReceivableOutstandingCents,
			PayableDueCents:            r.PayableDueCents,
			PayableSettledCents:        r.PayableSettledCents,
			PayableOutstandingCents:    r.PayableOutstandingCents,
			NetOutstandingCents:        r.NetOutstandingCents,
		})
	}
	return items, nil
}
