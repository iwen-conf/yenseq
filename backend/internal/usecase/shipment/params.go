package shipment

type UpdateParams struct {
	Carrier    string
	TrackingNo string
	Remark     string
}

type ReceiveParams struct {
	ReceiptAttachments   []string
	ReceivedPackageCount int64
	ReceiptVariance      string
}
