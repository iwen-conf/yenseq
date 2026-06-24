package repository

import (
	"context"
	"errors"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"gorm.io/gorm"
)

const (
	settlementDirectionReceivable = "RECEIVABLE"
	settlementDirectionPayable    = "PAYABLE"
)

type Settlement struct {
	q repositories.Querier
}

func NewSettlementRepository(db *gorm.DB) repositories.Settlement {
	return &Settlement{q: sqlitepersist.NewGormQuerier(db)}
}

func (r *Settlement) ListLedgers(ctx context.Context, filter repositories.SettlementLedgerFilter) ([]entities.SettlementLedger, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}
	q := r.querier()
	if q == nil {
		return nil, errors.New("nil querier")
	}
	query := settlementLedgerSelectSQL() + `
		WHERE 1 = 1
	`
	args := make([]any, 0, 5)
	if v := strings.TrimSpace(filter.Direction); v != "" {
		args = append(args, v)
		query += " AND direction = $" + itoa(len(args))
	}
	if v := strings.TrimSpace(filter.CounterpartyType); v != "" {
		args = append(args, v)
		query += " AND counterparty_type = $" + itoa(len(args))
	}
	if v := strings.TrimSpace(filter.Status); v != "" {
		args = append(args, v)
		query += " AND status = $" + itoa(len(args))
	}
	if v := strings.TrimSpace(filter.CounterpartyName); v != "" {
		args = append(args, "%"+v+"%")
		query += " AND counterparty_name LIKE $" + itoa(len(args))
	}
	var blocked bool
	query, args, blocked = appendSettlementScopeSQL(query, args, filter.Actor, "settlement_ledgers")
	if blocked {
		return []entities.SettlementLedger{}, nil
	}
	args = append(args, limit)
	query += " ORDER BY occurred_at DESC LIMIT $" + itoa(len(args))

	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.SettlementLedger, 0)
	for rows.Next() {
		var item entities.SettlementLedger
		if err := scanSettlementLedger(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Settlement) GetLedger(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.SettlementLedger, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	q := r.querier()
	if q == nil {
		return nil, errors.New("nil querier")
	}
	query := settlementLedgerSelectSQL() + `
		WHERE id = $1
	`
	args := []any{id}
	var blocked bool
	query, args, blocked = appendSettlementScopeSQL(query, args, actor, "settlement_ledgers")
	if blocked {
		return nil, nil
	}
	var item entities.SettlementLedger
	if err := scanSettlementLedger(q.QueryRow(ctx, query, args...), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *Settlement) ListTransactions(ctx context.Context, filter repositories.SettlementTransactionFilter) ([]entities.SettlementTransaction, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}
	q := r.querier()
	if q == nil {
		return nil, errors.New("nil querier")
	}
	query := settlementTransactionSelectSQL() + `
		WHERE 1 = 1
	`
	args := make([]any, 0, 2)
	if v := strings.TrimSpace(filter.LedgerID); v != "" {
		args = append(args, v)
		query += " AND ledger_id = $" + itoa(len(args))
	}
	var blocked bool
	query, args, blocked = appendSettlementTransactionScopeSQL(query, args, filter.Actor)
	if blocked {
		return []entities.SettlementTransaction{}, nil
	}
	args = append(args, limit)
	query += " ORDER BY occurred_at DESC LIMIT $" + itoa(len(args))

	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.SettlementTransaction, 0)
	for rows.Next() {
		var item entities.SettlementTransaction
		if err := scanSettlementTransaction(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Settlement) ListCounterpartySummary(ctx context.Context, filter repositories.SettlementSummaryFilter) ([]repositories.SettlementCounterpartySummary, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}
	q := r.querier()
	if q == nil {
		return nil, errors.New("nil querier")
	}
	args := []any{settlementDirectionReceivable, settlementDirectionPayable}
	query := `
		SELECT counterparty_id,
		       counterparty_name,
		       SUM(CASE WHEN amount_outstanding_cents > 0 THEN 1 ELSE 0 END) AS open_ledger_count,
		       SUM(CASE WHEN direction = $1 AND amount_outstanding_cents > 0 THEN 1 ELSE 0 END) AS receivable_open_ledger_count,
		       SUM(CASE WHEN direction = $2 AND amount_outstanding_cents > 0 THEN 1 ELSE 0 END) AS payable_open_ledger_count,
		       COALESCE(SUM(amount_due_cents), 0) AS amount_due_cents,
		       COALESCE(SUM(amount_settled_cents), 0) AS amount_settled_cents,
		       COALESCE(SUM(amount_outstanding_cents), 0) AS amount_outstanding_cents,
		       COALESCE(SUM(CASE WHEN direction = $1 THEN amount_due_cents ELSE 0 END), 0) AS receivable_due_cents,
		       COALESCE(SUM(CASE WHEN direction = $1 THEN amount_settled_cents ELSE 0 END), 0) AS receivable_settled_cents,
		       COALESCE(SUM(CASE WHEN direction = $1 THEN amount_outstanding_cents ELSE 0 END), 0) AS receivable_outstanding_cents,
		       COALESCE(SUM(CASE WHEN direction = $2 THEN amount_due_cents ELSE 0 END), 0) AS payable_due_cents,
		       COALESCE(SUM(CASE WHEN direction = $2 THEN amount_settled_cents ELSE 0 END), 0) AS payable_settled_cents,
		       COALESCE(SUM(CASE WHEN direction = $2 THEN amount_outstanding_cents ELSE 0 END), 0) AS payable_outstanding_cents,
		       COALESCE(SUM(CASE WHEN direction = $1 THEN amount_outstanding_cents ELSE 0 END), 0) -
		       COALESCE(SUM(CASE WHEN direction = $2 THEN amount_outstanding_cents ELSE 0 END), 0) AS net_outstanding_cents
		FROM settlement_ledgers
		WHERE 1 = 1
	`
	if v := strings.TrimSpace(filter.CounterpartyType); v != "" {
		args = append(args, v)
		query += " AND counterparty_type = $" + itoa(len(args))
	}
	if v := strings.TrimSpace(filter.Keyword); v != "" {
		args = append(args, "%"+v+"%")
		query += " AND counterparty_name LIKE $" + itoa(len(args))
	}
	var blocked bool
	query, args, blocked = appendSettlementScopeSQL(query, args, filter.Actor, "settlement_ledgers")
	if blocked {
		return []repositories.SettlementCounterpartySummary{}, nil
	}
	args = append(args, limit)
	query += `
		GROUP BY counterparty_id, counterparty_name
		ORDER BY amount_outstanding_cents DESC, counterparty_name ASC
		LIMIT $` + itoa(len(args))

	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]repositories.SettlementCounterpartySummary, 0)
	for rows.Next() {
		var item repositories.SettlementCounterpartySummary
		if err := rows.Scan(
			&item.CounterpartyID,
			&item.CounterpartyName,
			&item.OpenLedgerCount,
			&item.ReceivableOpenLedgerCount,
			&item.PayableOpenLedgerCount,
			&item.AmountDueCents,
			&item.AmountSettledCents,
			&item.AmountOutstandingCents,
			&item.ReceivableDueCents,
			&item.ReceivableSettledCents,
			&item.ReceivableOutstandingCents,
			&item.PayableDueCents,
			&item.PayableSettledCents,
			&item.PayableOutstandingCents,
			&item.NetOutstandingCents,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Settlement) querier() repositories.Querier {
	if r == nil {
		return nil
	}
	return r.q
}

func settlementLedgerSelectSQL() string {
	return `
		SELECT id, direction, counterparty_type, counterparty_id, counterparty_name,
		       source_doc_type, source_doc_id, source_doc_no, currency, amount_due_cents,
		       amount_settled_cents, amount_outstanding_cents, status, due_at, occurred_at,
		       last_settled_at, created_by, created_at, updated_at
		FROM settlement_ledgers
	`
}

func settlementTransactionSelectSQL() string {
	return `
		SELECT id, ledger_id, direction, idempotency_key, amount_cents, occurred_at,
		       remark, attachments, created_by, created_at
		FROM settlement_transactions
	`
}

func appendSettlementTransactionScopeSQL(query string, args []any, actor *authdomain.ActorScope) (string, []any, bool) {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return query, args, false
	}
	query += ` AND EXISTS (
		SELECT 1
		FROM settlement_ledgers
		WHERE settlement_ledgers.id = settlement_transactions.ledger_id
	`
	var blocked bool
	query, args, blocked = appendSettlementScopeSQL(query, args, actor, "settlement_ledgers")
	query += ")"
	return query, args, blocked
}

func appendSettlementScopeSQL(query string, args []any, actor *authdomain.ActorScope, ledgerRef string) (string, []any, bool) {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return query, args, false
	}
	ids := trimmedStrings(actor.WarehouseIDs)
	if len(ids) == 0 {
		return query, args, true
	}
	ledgerRef = strings.TrimSpace(ledgerRef)
	if ledgerRef == "" {
		ledgerRef = "settlement_ledgers"
	}
	placeholders := make([]string, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
		placeholders = append(placeholders, "$"+itoa(len(args)))
	}
	warehousePredicate := "(" + strings.Join(placeholders, ", ") + ")"
	query += " AND ("
	query += " (" + ledgerRef + ".source_doc_type = 'PurchaseInbound' AND EXISTS (SELECT 1 FROM purchase_inbounds d WHERE d.id = " + ledgerRef + ".source_doc_id AND d.warehouse_id IN " + warehousePredicate + "))"
	query += " OR (" + ledgerRef + ".source_doc_type = 'PurchaseReturn' AND EXISTS (SELECT 1 FROM purchase_returns d WHERE d.id = " + ledgerRef + ".source_doc_id AND d.warehouse_id IN " + warehousePredicate + "))"
	query += " OR (" + ledgerRef + ".source_doc_type = 'SalesOutbound' AND EXISTS (SELECT 1 FROM sales_outbounds d WHERE d.id = " + ledgerRef + ".source_doc_id AND d.warehouse_id IN " + warehousePredicate + "))"
	query += " OR (" + ledgerRef + ".source_doc_type = 'SalesReturn' AND EXISTS (SELECT 1 FROM sales_returns d WHERE d.id = " + ledgerRef + ".source_doc_id AND d.warehouse_id IN " + warehousePredicate + "))"
	query += ")"
	return query, args, false
}

func scanSettlementLedger(row repositories.Row, item *entities.SettlementLedger) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&item.ID,
		&item.Direction,
		&item.CounterpartyType,
		&item.CounterpartyID,
		&item.CounterpartyName,
		&item.SourceDocType,
		&item.SourceDocID,
		&item.SourceDocNo,
		&item.Currency,
		&item.AmountDueCents,
		&item.AmountSettledCents,
		&item.AmountOutstandingCents,
		&item.Status,
		&item.DueAt,
		&item.OccurredAt,
		&item.LastSettledAt,
		&item.CreatedBy,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
}

func scanSettlementTransaction(row repositories.Row, item *entities.SettlementTransaction) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&item.ID,
		&item.LedgerID,
		&item.Direction,
		&item.IdempotencyKey,
		&item.AmountCents,
		&item.OccurredAt,
		&item.Remark,
		&item.Attachments,
		&item.CreatedBy,
		&item.CreatedAt,
	)
}
