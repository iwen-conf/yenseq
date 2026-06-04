package freightnotification

type CreateFreightRecordParams struct {
	BizType       string
	BizID         string
	Carrier       string
	TrackingNo    string
	AmountCents   int64
	Remark        string
	AttachmentURL string
}

type UpdateFreightRecordParams struct {
	Carrier       string
	TrackingNo    string
	AmountCents   int64
	Remark        string
	AttachmentURL string
}
