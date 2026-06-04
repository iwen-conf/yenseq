package stockadjust

import "time"

type CreateDraftParams struct {
	CreatedBy           string
	Reason              string
	Remark              string
	OccurredAt          *time.Time
	EvidenceAttachments []string
	Lines               []LineParam
}

type LineParam struct {
	ProductID   string
	ProductCode string
	ProductName string
	QtyDelta    int64
}
