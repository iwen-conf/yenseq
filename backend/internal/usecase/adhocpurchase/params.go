package adhocpurchase

type CreateParams struct {
	StoreID             string
	Kind                string
	Reason              string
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
