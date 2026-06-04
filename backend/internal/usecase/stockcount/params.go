package stockcount

import "time"

type CreateDraftParams struct {
	CreatedBy           string
	Remark              string
	OccurredAt          *time.Time
	EvidenceAttachments []string
	Lines               []LineParam
}

type LineParam struct {
	ProductID   string
	ProductCode string
	ProductName string
	CountQty    int64
}
