package shared

import (
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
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

func CreateLedgerIfAbsent(tx *gorm.DB, p CreateLedgerParams) error {
	if tx == nil {
		return errors.New("nil db")
	}
	if strings.TrimSpace(p.SourceDocID) == "" {
		return errors.New("SOURCE_DOC_REQUIRED")
	}
	if p.AmountDueCents < 0 {
		return errors.New("INVALID_AMOUNT")
	}
	var existed entities.SettlementLedger
	err := tx.First(&existed, "source_doc_id = ? AND direction = ?", p.SourceDocID, p.Direction).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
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
	return tx.Create(&ledger).Error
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

func ApplyTransaction(tx *gorm.DB, p ApplyTransactionParams) (*entities.SettlementLedger, *entities.SettlementTransaction, error) {
	if tx == nil {
		return nil, nil, errors.New("nil db")
	}
	if strings.TrimSpace(p.LedgerID) == "" {
		return nil, nil, errors.New("LEDGER_REQUIRED")
	}
	if p.AmountCents <= 0 {
		return nil, nil, errors.New("INVALID_AMOUNT")
	}
	var ledger entities.SettlementLedger
	if err := tx.First(&ledger, "id = ?", p.LedgerID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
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
	err := tx.Where(
		"ledger_id = ? AND direction = ? AND idempotency_key = ?",
		ledger.ID,
		expectedTxDirection,
		idempotencyKey,
	).First(&existingTx).Error
	if err == nil {
		if existingTx.AmountCents != p.AmountCents ||
			strings.TrimSpace(existingTx.Remark) != strings.TrimSpace(p.Remark) ||
			!attachmentRefsEqual(existingTx.Attachments, p.Attachments) {
			return nil, nil, errors.New("IDEMPOTENCY_KEY_REUSED")
		}
		return &ledger, &existingTx, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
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
	if err := tx.Create(txRecord).Error; err != nil {
		if isUniqueConstraintError(err) {
			var duplicated entities.SettlementTransaction
			if lookupErr := tx.Where(
				"ledger_id = ? AND direction = ? AND idempotency_key = ?",
				ledger.ID,
				expectedTxDirection,
				idempotencyKey,
			).First(&duplicated).Error; lookupErr == nil {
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
	if err := tx.Save(&ledger).Error; err != nil {
		return nil, nil, err
	}
	return &ledger, txRecord, nil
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

func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed") || strings.Contains(msg, "duplicated key")
}
