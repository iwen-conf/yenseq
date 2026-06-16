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
	// 1. 调用“errors.New”校验“shared.CreateLedgerIfAbsent”的业务前置条件或分支条件
	if q == nil {
		return errors.New("nil db")
	}
	// 2. 调用“strings.TrimSpace”校验“shared.CreateLedgerIfAbsent”的业务前置条件或分支条件
	if strings.TrimSpace(p.SourceDocID) == "" {
		return errors.New("SOURCE_DOC_REQUIRED")
	}
	// 3. 调用“errors.New”校验“shared.CreateLedgerIfAbsent”的业务前置条件或分支条件
	if p.AmountDueCents < 0 {
		return errors.New("INVALID_AMOUNT")
	}
	// 4. 在“shared.CreateLedgerIfAbsent”中声明业务处理所需数据
	var existed entities.SettlementLedger
	// 5. 调用“scanLedger”获取或更新“shared.CreateLedgerIfAbsent”的业务数据
	err := scanLedger(q.QueryRow(ctx, `
		SELECT id, direction, counterparty_type, counterparty_id, counterparty_name,
		       source_doc_type, source_doc_id, source_doc_no, currency, amount_due_cents,
		       amount_settled_cents, amount_outstanding_cents, status, due_at, occurred_at,
		       last_settled_at, created_by, created_at, updated_at
		FROM settlement_ledgers
		WHERE source_doc_id = $1 AND direction = $2
	`, p.SourceDocID, p.Direction), &existed)
	// 6. 在“shared.CreateLedgerIfAbsent”中校验业务分支条件
	if err == nil {
		return nil
	}
	// 7. 调用“isNoRows”校验“shared.CreateLedgerIfAbsent”的业务前置条件或分支条件
	if !isNoRows(err) {
		return err
	}

	// 8. 调用“UTC”获取或更新“shared.CreateLedgerIfAbsent”的业务数据
	now := time.Now().UTC()
	// 9. 在“shared.CreateLedgerIfAbsent”中计算并保存业务中间结果
	status := SettlementStatusOpen
	// 10. 在“shared.CreateLedgerIfAbsent”中计算并保存业务中间结果
	outstanding := p.AmountDueCents
	// 11. 在“shared.CreateLedgerIfAbsent”中校验业务分支条件
	if outstanding <= 0 {
		outstanding = 0
		status = SettlementStatusSettled
	}
	// 12. 调用“uuid.NewString”获取或更新“shared.CreateLedgerIfAbsent”的业务数据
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
	// 13. 调用“ledger.DueAt.IsZero”校验“shared.CreateLedgerIfAbsent”的业务前置条件或分支条件
	if ledger.DueAt.IsZero() {
		ledger.DueAt = ledger.OccurredAt
	}
	// 14. 调用“ledger.OccurredAt.IsZero”校验“shared.CreateLedgerIfAbsent”的业务前置条件或分支条件
	if ledger.OccurredAt.IsZero() {
		ledger.OccurredAt = now
	}
	// 15. 调用“q.Exec”生成并返回“shared.CreateLedgerIfAbsent”的业务处理结果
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
	// 1. 调用“errors.New”校验“shared.ApplyTransaction”的业务前置条件或分支条件
	if q == nil {
		return nil, nil, errors.New("nil db")
	}
	// 2. 调用“strings.TrimSpace”校验“shared.ApplyTransaction”的业务前置条件或分支条件
	if strings.TrimSpace(p.LedgerID) == "" {
		return nil, nil, errors.New("LEDGER_REQUIRED")
	}
	// 3. 调用“errors.New”校验“shared.ApplyTransaction”的业务前置条件或分支条件
	if p.AmountCents <= 0 {
		return nil, nil, errors.New("INVALID_AMOUNT")
	}
	// 4. 在“shared.ApplyTransaction”中声明业务处理所需数据
	var ledger entities.SettlementLedger
	// 5. 调用“scanLedger”校验“shared.ApplyTransaction”的业务前置条件或分支条件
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

	// 6. 在“shared.ApplyTransaction”中计算并保存业务中间结果
	expectedTxDirection := SettlementTxDirectionPayment
	// 7. 调用“errors.New”校验“shared.ApplyTransaction”的业务前置条件或分支条件
	if ledger.Direction == SettlementDirectionReceivable {
		expectedTxDirection = SettlementTxDirectionReceipt
	} else if ledger.Direction != SettlementDirectionPayable {
		return nil, nil, errors.New("INVALID_LEDGER_DIRECTION")
	}
	// 8. 调用“strings.TrimSpace”获取或更新“shared.ApplyTransaction”的业务数据
	idempotencyKey := strings.TrimSpace(p.IdempotencyKey)
	// 9. 调用“strings.TrimSpace”校验“shared.ApplyTransaction”的业务前置条件或分支条件
	if strings.TrimSpace(p.Direction) != expectedTxDirection {
		return nil, nil, errors.New("INVALID_DIRECTION")
	}
	// 10. 调用“errors.New”校验“shared.ApplyTransaction”的业务前置条件或分支条件
	if idempotencyKey == "" {
		return nil, nil, errors.New("IDEMPOTENCY_KEY_REQUIRED")
	}

	// 11. 在“shared.ApplyTransaction”中声明业务处理所需数据
	var existingTx entities.SettlementTransaction
	// 12. 在“shared.ApplyTransaction”中声明业务处理所需数据
	var existingAttachments any
	// 13. 调用“Scan”获取或更新“shared.ApplyTransaction”的业务数据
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
	// 14. 调用“decodeStringList”校验“shared.ApplyTransaction”的业务前置条件或分支条件
	if err == nil {
		existingTx.Attachments, _ = decodeStringList(existingAttachments)
		if existingTx.AmountCents != p.AmountCents ||
			strings.TrimSpace(existingTx.Remark) != strings.TrimSpace(p.Remark) ||
			!attachmentRefsEqual(existingTx.Attachments, p.Attachments) {
			return nil, nil, errors.New("IDEMPOTENCY_KEY_REUSED")
		}
		return &ledger, &existingTx, nil
	}
	// 15. 调用“isNoRows”校验“shared.ApplyTransaction”的业务前置条件或分支条件
	if err != nil && !isNoRows(err) {
		return nil, nil, err
	}
	// 16. 调用“errors.New”校验“shared.ApplyTransaction”的业务前置条件或分支条件
	if ledger.Status == SettlementStatusSettled || ledger.AmountOutstandingCents <= 0 {
		return nil, nil, errors.New("ALREADY_SETTLED")
	}
	// 17. 调用“errors.New”校验“shared.ApplyTransaction”的业务前置条件或分支条件
	if p.AmountCents > ledger.AmountOutstandingCents {
		return nil, nil, errors.New("OVER_SETTLEMENT")
	}

	// 18. 调用“UTC”获取或更新“shared.ApplyTransaction”的业务数据
	occurredAt := time.Now().UTC()
	// 19. 调用“p.OccurredAt.IsZero”校验“shared.ApplyTransaction”的业务前置条件或分支条件
	if p.OccurredAt != nil && !p.OccurredAt.IsZero() {
		occurredAt = p.OccurredAt.UTC()
	}
	// 20. 调用“NormalizeAttachmentRefs”获取或更新“shared.ApplyTransaction”的业务数据
	attachments := NormalizeAttachmentRefs(p.Attachments)
	// 21. 调用“attachments.Value”获取或更新“shared.ApplyTransaction”的业务数据
	attachmentsJSON, err := attachments.Value()
	// 22. 在“shared.ApplyTransaction”中校验业务分支条件
	if err != nil {
		return nil, nil, err
	}
	// 23. 调用“uuid.NewString”获取或更新“shared.ApplyTransaction”的业务数据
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
	// 24. 调用“q.Exec”校验“shared.ApplyTransaction”的业务前置条件或分支条件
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

	// 25. 在“shared.ApplyTransaction”中计算并保存业务中间结果
	ledger.AmountSettledCents += p.AmountCents
	// 26. 在“shared.ApplyTransaction”中计算并保存业务中间结果
	ledger.AmountOutstandingCents = ledger.AmountDueCents - ledger.AmountSettledCents
	// 27. 在“shared.ApplyTransaction”中按业务条件选择处理分支
	switch {
	case ledger.AmountOutstandingCents <= 0:
		ledger.AmountOutstandingCents = 0
		ledger.Status = SettlementStatusSettled
	case ledger.AmountSettledCents > 0:
		ledger.Status = SettlementStatusPartial
	default:
		ledger.Status = SettlementStatusOpen
	}
	// 28. 在“shared.ApplyTransaction”中计算并保存业务中间结果
	ledger.LastSettledAt = occurredAt
	// 29. 调用“UTC”获取或更新“shared.ApplyTransaction”的业务数据
	ledger.UpdatedAt = time.Now().UTC()
	// 30. 调用“q.Exec”校验“shared.ApplyTransaction”的业务前置条件或分支条件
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
	// 31. 返回“shared.ApplyTransaction”的业务处理结果
	return &ledger, txRecord, nil
}

func scanLedger(row repositories.Row, ledger *entities.SettlementLedger) error {
	// 1. 调用“errors.New”校验“shared.scanLedger”的业务前置条件或分支条件
	if row == nil {
		return errors.New("nil row")
	}
	// 2. 调用“row.Scan”生成并返回“shared.scanLedger”的业务处理结果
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
	// 1. 调用“strings.TrimSpace”校验“shared.stringPtr”的业务前置条件或分支条件
	if strings.TrimSpace(value) == "" {
		return nil
	}
	// 2. 在“shared.stringPtr”中计算并保存业务中间结果
	v := value
	// 3. 返回“shared.stringPtr”的业务处理结果
	return &v
}

func NormalizeAttachmentRefs(items []string) entities.StringList {
	// 1. 调用“len”校验“shared.NormalizeAttachmentRefs”的业务前置条件或分支条件
	if len(items) == 0 {
		return nil
	}
	// 2. 调用“make”获取或更新“shared.NormalizeAttachmentRefs”的业务数据
	result := make(entities.StringList, 0, len(items))
	// 3. 调用“make”获取或更新“shared.NormalizeAttachmentRefs”的业务数据
	seen := make(map[string]struct{}, len(items))
	// 4. 调用“strings.TrimSpace”遍历并处理“shared.NormalizeAttachmentRefs”的业务数据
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
	// 5. 调用“len”校验“shared.NormalizeAttachmentRefs”的业务前置条件或分支条件
	if len(result) == 0 {
		return nil
	}
	// 6. 返回“shared.NormalizeAttachmentRefs”的业务处理结果
	return result
}

func normalizeAttachmentRefs(items []string) entities.StringList {
	// 1. 调用“NormalizeAttachmentRefs”生成并返回“shared.normalizeAttachmentRefs”的业务处理结果
	return NormalizeAttachmentRefs(items)
}

func attachmentRefsEqual(current entities.StringList, incoming []string) bool {
	// 1. 调用“normalizeAttachmentRefs”获取或更新“shared.attachmentRefsEqual”的业务数据
	left := normalizeAttachmentRefs([]string(current))
	// 2. 调用“normalizeAttachmentRefs”获取或更新“shared.attachmentRefsEqual”的业务数据
	right := normalizeAttachmentRefs(incoming)
	// 3. 调用“len”校验“shared.attachmentRefsEqual”的业务前置条件或分支条件
	if len(left) != len(right) {
		return false
	}
	// 4. 在“shared.attachmentRefsEqual”中遍历业务数据并逐项处理
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	// 5. 返回“shared.attachmentRefsEqual”的业务处理结果
	return true
}
