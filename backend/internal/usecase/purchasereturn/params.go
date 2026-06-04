package purchasereturn

import "time"

type CreateDraftParams struct {
	CreatedBy   string
	SourceDocID string
	Remark      string
	OccurredAt  *time.Time
	Lines       []LineParam
}

type LineParam struct {
	SourceLineID string
	Qty          int64
}
