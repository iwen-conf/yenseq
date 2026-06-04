package salesoutbound

import "time"

type CreateDraftParams struct {
	CreatedBy    string
	CustomerName string
	Remark       string
	OccurredAt   *time.Time
	Lines        []LineParam
}

type LineParam struct {
	ProductName    string
	Qty            int64
	UnitPriceCents int64
}
