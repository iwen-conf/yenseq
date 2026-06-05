package settlement

import (
	"context"
	"errors"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/usecase/shared"
)

type Service struct {
	q           repositories.Querier
	txManager   repositories.TxManager
	settlements repositories.Settlement
}

func NewService(
	q repositories.Querier,
	txManager repositories.TxManager,
	settlements repositories.Settlement,
) Contract {
	return &Service{
		q:           q,
		txManager:   txManager,
		settlements: settlements,
	}
}

func (s *Service) ListLedgers(ctx context.Context, p ListLedgersParams) ([]entities.SettlementLedger, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}
	return s.settlements.ListLedgers(ctx, repositories.SettlementLedgerFilter{
		Direction:        p.Direction,
		CounterpartyType: p.CounterpartyType,
		Status:           p.Status,
		CounterpartyName: p.CounterpartyName,
		Limit:            p.Limit,
	})
}

func (s *Service) GetLedger(ctx context.Context, id string) (*entities.SettlementLedger, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}
	return s.settlements.GetLedger(ctx, id)
}

func (s *Service) ListTransactions(ctx context.Context, p ListTransactionsParams) ([]entities.SettlementTransaction, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}
	return s.settlements.ListTransactions(ctx, repositories.SettlementTransactionFilter{
		LedgerID: p.LedgerID,
		Limit:    p.Limit,
	})
}

func (s *Service) RegisterReceipt(ctx context.Context, p RegisterTxParams) (*RegisterTxResult, error) {
	return s.registerTx(ctx, shared.SettlementTxDirectionReceipt, "settlement.receipt_registered", p)
}

func (s *Service) RegisterPayment(ctx context.Context, p RegisterTxParams) (*RegisterTxResult, error) {
	return s.registerTx(ctx, shared.SettlementTxDirectionPayment, "settlement.payment_registered", p)
}

func (s *Service) registerTx(ctx context.Context, direction, auditAction string, p RegisterTxParams) (*RegisterTxResult, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, p.ActorRole, shared.PermissionManageSettlement, "owner", "admin"); err != nil {
		return nil, err
	}
	var ledger *entities.SettlementLedger
	var txRecord *entities.SettlementTransaction
	err := s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		var err error
		ledger, txRecord, err = shared.ApplyTransaction(txCtx, q, shared.ApplyTransactionParams{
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
		return shared.WriteAuditLog(txCtx, q, auditAction, "SettlementLedger", ledger.ID, ledger.SourceDocNo, p.CreatedBy, map[string]any{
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
	if err := s.ensureReady(); err != nil {
		return nil, err
	}
	rows, err := s.settlements.ListCounterpartySummary(ctx, repositories.SettlementSummaryFilter{
		CounterpartyType: p.CounterpartyType,
		Keyword:          p.Keyword,
		Limit:            p.Limit,
	})
	if err != nil {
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

func (s *Service) ensureReady() error {
	if s == nil || s.q == nil || s.txManager == nil || s.settlements == nil {
		return errors.New("service unavailable")
	}
	return nil
}
