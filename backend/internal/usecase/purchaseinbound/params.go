package purchaseinbound

import "time"

type CreateDraftParams struct {
	CreatedBy           string
	IdempotencyKey      string
	SupplierName        string
	Remark              string
	OccurredAt          *time.Time
	EvidenceAttachments []string
	Lines               []LineParam
}

type LineParam struct {
	ProductID      string
	ProductCode    string
	ProductName    string
	Qty            int64
	UnitPriceCents int64
}
