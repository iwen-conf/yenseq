package asset

import "time"

type CategoryParams struct {
	ParentID string
	Code     string
	Name     string
}

type AssetParams struct {
	Code              string
	Name              string
	CategoryID        string
	StoreID           string
	OrgNodeID         string
	PurchaseDate      *time.Time
	PurchaseCostCents int64
	SupplierID        string
	WarrantyUntil     *time.Time
	SpecJSON          map[string]any
	Remark            string
	PhotoAttachments  []string
}

type AssetUpdateParams struct {
	Name              string
	CategoryID        string
	StoreID           string
	PurchaseDate      *time.Time
	PurchaseCostCents int64
	SupplierID        string
	WarrantyUntil     *time.Time
	SpecJSON          map[string]any
	Remark            string
	PhotoAttachments  []string
}

type ClaimParams struct {
	AssetID             string
	RequesterID         string
	ExpectedReturnDate  *time.Time
	Purpose             string
	EvidenceAttachments []string
}

type RepairParams struct {
	AssetID             string
	RequesterID         string
	Problem             string
	Vendor              string
	EstimatedCostCents  int64
	EvidenceAttachments []string
}

type ScrapParams struct {
	AssetID             string
	RequesterID         string
	Reason              string
	ResidualValueCents  int64
	EvidenceAttachments []string
}
