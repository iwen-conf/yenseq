package shared

import (
	"context"
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/google/uuid"
)

const (
	SettlementDirectionReceivable = "RECEIVABLE"
	SettlementDirectionPayable    = "PAYABLE"

	SettlementCounterpartyCustomer = "CUSTOMER"
	SettlementCounterpartySupplier = "SUPPLIER"

	SettlementStatusOpen    = "OPEN"
	SettlementStatusPartial = "PARTIAL"
	SettlementStatusSettled = "SETTLED"

	SettlementTxDirectionReceipt = "RECEIPT"
	SettlementTxDirectionPayment = "PAYMENT"
)

type CreateLedgerParams struct {
	Direction        string
	CounterpartyType string
	CounterpartyID   string
	CounterpartyName string
	SourceDocType    string
	SourceDocID      string
	SourceDocNo      string
	AmountDueCents   int64
	DueAt            time.Time
	OccurredAt       time.Time
	CreatedBy        string
}

func CreateLedgerIfAbsent(ctx context.Context, q repositories.Querier, p CreateLedgerParams) error {
	if q == nil {
		return errors.New("nil db")
	}
	if strings.TrimSpace(p.SourceDocID) == "" {
		return errors.New("SOURCE_DOC_REQUIRED")
	}
	if p.AmountDueCents < 0 {
		return errors.New("INVALID_AMOUNT")
	}
	var existed entities.SettlementLedger
	err := scanLedger(q.QueryRow(ctx, `
		SELECT id, direction, counterparty_type, counterparty_id, counterparty_name,
		       source_doc_type, source_doc_id, source_doc_no, currency, amount_due_cents,
		       amount_settled_cents, amount_outstanding_cents, status, due_at, occurred_at,
		       last_settled_at, created_by, created_at, updated_at
		FROM settlement_ledgers
		WHERE source_doc_id = $1 AND direction = $2
	`, p.SourceDocID, p.Direction), &existed)
	if err == nil {
		return nil
	}
	if !isNoRows(err) {
		return err
	}

	now := time.Now().UTC()
	status := SettlementStatusOpen
	outstanding := p.AmountDueCents
	if outstanding <= 0 {
		outstanding = 0
		status = SettlementStatusSettled
	}
	ledger := entities.SettlementLedger{
		ID:                     uuid.NewString(),
		Direction:              strings.TrimSpace(p.Direction),
		CounterpartyType:       strings.TrimSpace(p.CounterpartyType),
		CounterpartyID:         strings.TrimSpace(p.CounterpartyID),
		CounterpartyName:       strings.TrimSpace(p.CounterpartyName),
		SourceDocType:          strings.TrimSpace(p.SourceDocType),
		SourceDocID:            strings.TrimSpace(p.SourceDocID),
		SourceDocNo:            strings.TrimSpace(p.SourceDocNo),
		Currency:               "CNY",
		AmountDueCents:         p.AmountDueCents,
		AmountSettledCents:     0,
		AmountOutstandingCents: outstanding,
		Status:                 status,
		DueAt:                  p.DueAt.UTC(),
		OccurredAt:             p.OccurredAt.UTC(),
		CreatedBy:              strings.TrimSpace(p.CreatedBy),
		CreatedAt:              now,
		UpdatedAt:              now,
	}
	if ledger.DueAt.IsZero() {
		ledger.DueAt = ledger.OccurredAt
	}
	if ledger.OccurredAt.IsZero() {
		ledger.OccurredAt = now
	}
	return q.Exec(ctx, `
		INSERT INTO settlement_ledgers (
			id, direction, counterparty_type, counterparty_id, counterparty_name,
			source_doc_type, source_doc_id, source_doc_no, currency, amount_due_cents,
			amount_settled_cents, amount_outstanding_cents, status, due_at, occurred_at,
			last_settled_at, created_by, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
	`, ledger.ID, ledger.Direction, ledger.CounterpartyType, ledger.CounterpartyID, ledger.CounterpartyName, ledger.SourceDocType, ledger.SourceDocID, ledger.SourceDocNo, ledger.Currency, ledger.AmountDueCents, ledger.AmountSettledCents, ledger.AmountOutstandingCents, ledger.Status, ledger.DueAt, ledger.OccurredAt, ledger.LastSettledAt, ledger.CreatedBy, ledger.CreatedAt, ledger.UpdatedAt)
}

type ApplyTransactionParams struct {
	LedgerID       string
	Direction      string
	AmountCents    int64
	OccurredAt     *time.Time
	Remark         string
	Attachments    []string
	CreatedBy      string
	IdempotencyKey string
}

func ApplyTransaction(ctx context.Context, q repositories.Querier, p ApplyTransactionParams) (*entities.SettlementLedger, *entities.SettlementTransaction, error) {
	if q == nil {
		return nil, nil, errors.New("nil db")
	}
	if strings.TrimSpace(p.LedgerID) == "" {
		return nil, nil, errors.New("LEDGER_REQUIRED")
	}
	if p.AmountCents <= 0 {
		return nil, nil, errors.New("INVALID_AMOUNT")
	}
	var ledger entities.SettlementLedger
	if err := scanLedger(q.QueryRow(ctx, `
		SELECT id, direction, counterparty_type, counterparty_id, counterparty_name,
		       source_doc_type, source_doc_id, source_doc_no, currency, amount_due_cents,
		       amount_settled_cents, amount_outstanding_cents, status, due_at, occurred_at,
		       last_settled_at, created_by, created_at, updated_at
		FROM settlement_ledgers
		WHERE id = $1
	`, p.LedgerID), &ledger); err != nil {
		if isNoRows(err) {
			return nil, nil, errors.New("NOT_FOUND")
		}
		return nil, nil, err
	}

	expectedTxDirection := SettlementTxDirectionPayment
	if ledger.Direction == SettlementDirectionReceivable {
		expectedTxDirection = SettlementTxDirectionReceipt
	} else if ledger.Direction != SettlementDirectionPayable {
		return nil, nil, errors.New("INVALID_LEDGER_DIRECTION")
	}
	idempotencyKey := strings.TrimSpace(p.IdempotencyKey)
	if strings.TrimSpace(p.Direction) != expectedTxDirection {
		return nil, nil, errors.New("INVALID_DIRECTION")
	}
	if idempotencyKey == "" {
		return nil, nil, errors.New("IDEMPOTENCY_KEY_REQUIRED")
	}

	var existingTx entities.SettlementTransaction
	var existingAttachments any
	err := q.QueryRow(ctx, `
		SELECT id, ledger_id, direction, idempotency_key, amount_cents, occurred_at, remark, attachments, created_by, created_at
		FROM settlement_transactions
		WHERE ledger_id = $1 AND direction = $2 AND idempotency_key = $3
	`, ledger.ID, expectedTxDirection, idempotencyKey).Scan(
		&existingTx.ID,
		&existingTx.LedgerID,
		&existingTx.Direction,
		&existingTx.IdempotencyKey,
		&existingTx.AmountCents,
		&existingTx.OccurredAt,
		&existingTx.Remark,
		&existingAttachments,
		&existingTx.CreatedBy,
		&existingTx.CreatedAt,
	)
	if err == nil {
		existingTx.Attachments, _ = decodeStringList(existingAttachments)
		if existingTx.AmountCents != p.AmountCents ||
			strings.TrimSpace(existingTx.Remark) != strings.TrimSpace(p.Remark) ||
			!attachmentRefsEqual(existingTx.Attachments, p.Attachments) {
			return nil, nil, errors.New("IDEMPOTENCY_KEY_REUSED")
		}
		return &ledger, &existingTx, nil
	}
	if err != nil && !isNoRows(err) {
		return nil, nil, err
	}
	if ledger.Status == SettlementStatusSettled || ledger.AmountOutstandingCents <= 0 {
		return nil, nil, errors.New("ALREADY_SETTLED")
	}
	if p.AmountCents > ledger.AmountOutstandingCents {
		return nil, nil, errors.New("OVER_SETTLEMENT")
	}

	occurredAt := time.Now().UTC()
	if p.OccurredAt != nil && !p.OccurredAt.IsZero() {
		occurredAt = p.OccurredAt.UTC()
	}
	attachments := NormalizeAttachmentRefs(p.Attachments)
	attachmentsJSON, err := attachments.Value()
	if err != nil {
		return nil, nil, err
	}
	txRecord := &entities.SettlementTransaction{
		ID:             uuid.NewString(),
		LedgerID:       ledger.ID,
		Direction:      expectedTxDirection,
		IdempotencyKey: stringPtr(idempotencyKey),
		AmountCents:    p.AmountCents,
		OccurredAt:     occurredAt,
		Remark:         strings.TrimSpace(p.Remark),
		Attachments:    attachments,
		CreatedBy:      strings.TrimSpace(p.CreatedBy),
		CreatedAt:      time.Now().UTC(),
	}
	if err := q.Exec(ctx, `
		INSERT INTO settlement_transactions (
			id, ledger_id, direction, idempotency_key, amount_cents, occurred_at, remark, attachments, created_by, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, txRecord.ID, txRecord.LedgerID, txRecord.Direction, txRecord.IdempotencyKey, txRecord.AmountCents, txRecord.OccurredAt, txRecord.Remark, attachmentsJSON, txRecord.CreatedBy, txRecord.CreatedAt); err != nil {
		if isUniqueConstraintError(err) {
			var duplicated entities.SettlementTransaction
			var duplicatedAttachments any
			if lookupErr := q.QueryRow(ctx, `
				SELECT id, ledger_id, direction, idempotency_key, amount_cents, occurred_at, remark, attachments, created_by, created_at
				FROM settlement_transactions
				WHERE ledger_id = $1 AND direction = $2 AND idempotency_key = $3
			`, ledger.ID, expectedTxDirection, idempotencyKey).Scan(
				&duplicated.ID,
				&duplicated.LedgerID,
				&duplicated.Direction,
				&duplicated.IdempotencyKey,
				&duplicated.AmountCents,
				&duplicated.OccurredAt,
				&duplicated.Remark,
				&duplicatedAttachments,
				&duplicated.CreatedBy,
				&duplicated.CreatedAt,
			); lookupErr == nil {
				duplicated.Attachments, _ = decodeStringList(duplicatedAttachments)
				if duplicated.AmountCents != p.AmountCents ||
					strings.TrimSpace(duplicated.Remark) != strings.TrimSpace(p.Remark) ||
					!attachmentRefsEqual(duplicated.Attachments, p.Attachments) {
					return nil, nil, errors.New("IDEMPOTENCY_KEY_REUSED")
				}
				return &ledger, &duplicated, nil
			}
		}
		return nil, nil, err
	}

	ledger.AmountSettledCents += p.AmountCents
	ledger.AmountOutstandingCents = ledger.AmountDueCents - ledger.AmountSettledCents
	switch {
	case ledger.AmountOutstandingCents <= 0:
		ledger.AmountOutstandingCents = 0
		ledger.Status = SettlementStatusSettled
	case ledger.AmountSettledCents > 0:
		ledger.Status = SettlementStatusPartial
	default:
		ledger.Status = SettlementStatusOpen
	}
	ledger.LastSettledAt = occurredAt
	ledger.UpdatedAt = time.Now().UTC()
	if err := q.Exec(ctx, `
		UPDATE settlement_ledgers
		SET amount_settled_cents = $2,
		    amount_outstanding_cents = $3,
		    status = $4,
		    last_settled_at = $5,
		    updated_at = $6
		WHERE id = $1
	`, ledger.ID, ledger.AmountSettledCents, ledger.AmountOutstandingCents, ledger.Status, ledger.LastSettledAt, ledger.UpdatedAt); err != nil {
		return nil, nil, err
	}
	return &ledger, txRecord, nil
}

func scanLedger(row repositories.Row, ledger *entities.SettlementLedger) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&ledger.ID,
		&ledger.Direction,
		&ledger.CounterpartyType,
		&ledger.CounterpartyID,
		&ledger.CounterpartyName,
		&ledger.SourceDocType,
		&ledger.SourceDocID,
		&ledger.SourceDocNo,
		&ledger.Currency,
		&ledger.AmountDueCents,
		&ledger.AmountSettledCents,
		&ledger.AmountOutstandingCents,
		&ledger.Status,
		&ledger.DueAt,
		&ledger.OccurredAt,
		&ledger.LastSettledAt,
		&ledger.CreatedBy,
		&ledger.CreatedAt,
		&ledger.UpdatedAt,
	)
}

func stringPtr(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	v := value
	return &v
}

func NormalizeAttachmentRefs(items []string) entities.StringList {
	if len(items) == 0 {
		return nil
	}
	result := make(entities.StringList, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		result = append(result, trimmed)
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func normalizeAttachmentRefs(items []string) entities.StringList {
	return NormalizeAttachmentRefs(items)
}

func attachmentRefsEqual(current entities.StringList, incoming []string) bool {
	left := normalizeAttachmentRefs([]string(current))
	right := normalizeAttachmentRefs(incoming)
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}
