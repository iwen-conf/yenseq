package settlement

import (
	"context"
	"errors"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/usecase/shared"
)

type Service struct {
	q           repositories.Querier
	txManager   repositories.TxManager
	settlements repositories.Settlement
}

func New(
	q repositories.Querier,
	txManager repositories.TxManager,
	settlements repositories.Settlement,
) Contract {
	// 1. 返回“settlement.New”的业务处理结果
	return &Service{
		q:           q,
		txManager:   txManager,
		settlements: settlements,
	}
}

func (s *Service) ListLedgers(ctx context.Context, p ListLedgersParams) ([]entities.SettlementLedger, error) {
	// 1. 调用“s.ensureReady”校验“settlement.ListLedgers”的业务前置条件或分支条件
	if err := s.ensureReady(); err != nil {
		return nil, err
	}
	// 2. 调用“s.settlements.ListLedgers”生成并返回“settlement.ListLedgers”的业务处理结果
	return s.settlements.ListLedgers(ctx, repositories.SettlementLedgerFilter{
		Actor:            p.Actor,
		Direction:        p.Direction,
		CounterpartyType: p.CounterpartyType,
		Status:           p.Status,
		CounterpartyName: p.CounterpartyName,
		Limit:            p.Limit,
	})
}

func (s *Service) GetLedger(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.SettlementLedger, error) {
	// 1. 调用“s.ensureReady”校验“settlement.GetLedger”的业务前置条件或分支条件
	if err := s.ensureReady(); err != nil {
		return nil, err
	}
	// 2. 调用“s.settlements.GetLedger”生成并返回“settlement.GetLedger”的业务处理结果
	return s.settlements.GetLedger(ctx, actor, id)
}

func (s *Service) ListTransactions(ctx context.Context, p ListTransactionsParams) ([]entities.SettlementTransaction, error) {
	// 1. 调用“s.ensureReady”校验“settlement.ListTransactions”的业务前置条件或分支条件
	if err := s.ensureReady(); err != nil {
		return nil, err
	}
	// 2. 调用“s.settlements.ListTransactions”生成并返回“settlement.ListTransactions”的业务处理结果
	return s.settlements.ListTransactions(ctx, repositories.SettlementTransactionFilter{
		Actor:    p.Actor,
		LedgerID: p.LedgerID,
		Limit:    p.Limit,
	})
}

func (s *Service) RegisterReceipt(ctx context.Context, p RegisterTxParams) (*RegisterTxResult, error) {
	// 1. 调用“s.registerTx”生成并返回“settlement.RegisterReceipt”的业务处理结果
	return s.registerTx(ctx, shared.SettlementTxDirectionReceipt, "settlement.receipt_registered", p)
}

func (s *Service) RegisterPayment(ctx context.Context, p RegisterTxParams) (*RegisterTxResult, error) {
	// 1. 调用“s.registerTx”生成并返回“settlement.RegisterPayment”的业务处理结果
	return s.registerTx(ctx, shared.SettlementTxDirectionPayment, "settlement.payment_registered", p)
}

func (s *Service) registerTx(ctx context.Context, direction, auditAction string, p RegisterTxParams) (*RegisterTxResult, error) {
	// 1. 调用“s.ensureReady”校验“settlement.registerTx”的业务前置条件或分支条件
	if err := s.ensureReady(); err != nil {
		return nil, err
	}
	// 2. 调用“shared.EnsureAdminConsolePermission”校验“settlement.registerTx”的业务前置条件或分支条件
	if err := shared.EnsureAdminConsolePermission(ctx, s.q, p.ActorRole, shared.PermissionManageSettlement, "owner", "admin"); err != nil {
		return nil, err
	}
	if scopedLedger, err := s.GetLedger(ctx, p.Actor, p.LedgerID); err != nil {
		return nil, err
	} else if scopedLedger == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 3. 在“settlement.registerTx”中声明业务处理所需数据
	var ledger *entities.SettlementLedger
	// 4. 在“settlement.registerTx”中声明业务处理所需数据
	var txRecord *entities.SettlementTransaction
	// 5. 调用“s.txManager.Exec”获取或更新“settlement.registerTx”的业务数据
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
	// 6. 在“settlement.registerTx”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 返回“settlement.registerTx”的业务处理结果
	return &RegisterTxResult{Ledger: ledger, Transaction: txRecord}, nil
}

func (s *Service) ListCounterpartySummary(ctx context.Context, p ListSummaryParams) ([]CounterpartySummary, error) {
	// 1. 调用“s.ensureReady”校验“settlement.ListCounterpartySummary”的业务前置条件或分支条件
	if err := s.ensureReady(); err != nil {
		return nil, err
	}
	// 2. 调用“s.settlements.ListCounterpartySummary”获取或更新“settlement.ListCounterpartySummary”的业务数据
	rows, err := s.settlements.ListCounterpartySummary(ctx, repositories.SettlementSummaryFilter{
		Actor:            p.Actor,
		CounterpartyType: p.CounterpartyType,
		Keyword:          p.Keyword,
		Limit:            p.Limit,
	})
	// 3. 在“settlement.ListCounterpartySummary”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“make”获取或更新“settlement.ListCounterpartySummary”的业务数据
	items := make([]CounterpartySummary, 0, len(rows))
	// 5. 调用“append”遍历并处理“settlement.ListCounterpartySummary”的业务数据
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
	// 6. 返回“settlement.ListCounterpartySummary”的业务处理结果
	return items, nil
}

func (s *Service) ensureReady() error {
	// 1. 调用“errors.New”校验“settlement.ensureReady”的业务前置条件或分支条件
	if s == nil || s.q == nil || s.txManager == nil || s.settlements == nil {
		return errors.New("service unavailable")
	}
	// 2. 返回“settlement.ensureReady”的业务处理结果
	return nil
}
