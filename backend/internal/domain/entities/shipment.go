package entities

import "time"

type Shipment struct {
	ID                   string     `gorm:"primaryKey;size:64" json:"id"`
	No                   string     `gorm:"size:64;index" json:"no"`
	BizType              string     `gorm:"size:32;uniqueIndex:uq_shipments_biz,priority:1;index:idx_shipments_biz" json:"biz_type"`
	BizID                string     `gorm:"size:64;uniqueIndex:uq_shipments_biz,priority:2;index:idx_shipments_biz" json:"biz_id"`
	OrgNodeID            string     `gorm:"size:64;index:idx_shipments_org" json:"org_node_id"`
	FromStoreID          *string    `gorm:"size:64" json:"from_store_id,omitempty"`
	ToStoreID            string     `gorm:"size:64;index:idx_shipments_to" json:"to_store_id"`
	Status               string     `gorm:"size:32;index:idx_shipments_status" json:"status"`
	Carrier              string     `gorm:"size:128" json:"carrier"`
	TrackingNo           string     `gorm:"size:128" json:"tracking_no"`
	Remark               string     `gorm:"size:1024" json:"remark"`
	AllocatedBy          string     `gorm:"size:64" json:"allocated_by"`
	AllocatedAt          *time.Time `json:"allocated_at,omitempty"`
	ShippedBy            string     `gorm:"size:64" json:"shipped_by"`
	ShippedAt            *time.Time `json:"shipped_at,omitempty"`
	ReceivedBy           string     `gorm:"size:64" json:"received_by"`
	ReceivedAt           *time.Time `json:"received_at,omitempty"`
	ReceiptAttachments   StringList `gorm:"type:text" json:"receipt_attachments,omitempty"`
	ReceivedPackageCount int64      `json:"received_package_count"`
	ReceiptVariance      string     `gorm:"size:1024" json:"receipt_variance"`
	CreatedBy            string     `gorm:"size:64;index" json:"created_by"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}
