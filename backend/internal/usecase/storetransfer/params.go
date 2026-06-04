package storetransfer

type CreateParams struct {
	FromStoreID         string
	ToStoreID           string
	Remark              string
	CreatedBy           string
	EvidenceAttachments []string
	Items               []ItemParam
}

type ItemParam struct {
	ProductID      string
	ProductCode    string
	ProductName    string
	Quantity       float64
	UnitPriceCents *int64
	Remark         string
}
