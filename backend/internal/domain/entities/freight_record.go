package entities

import "time"

type FreightRecord struct {
	ID            string     `gorm:"primaryKey;size:64" json:"id"`
	No            string     `gorm:"size:64;uniqueIndex" json:"no"`
	BizType       string     `gorm:"size:32;index:idx_freight_biz,priority:1" json:"biz_type"`
	BizID         string     `gorm:"size:64;index:idx_freight_biz,priority:2" json:"biz_id"`
	OrgNodeID     string     `gorm:"size:64;index" json:"org_node_id"`
	Carrier       string     `gorm:"size:128" json:"carrier"`
	TrackingNo    string     `gorm:"size:128" json:"tracking_no"`
	AmountCents   int64      `json:"amount_cents"`
	PaymentStatus string     `gorm:"size:32;index" json:"payment_status"`
	PaidAt        *time.Time `json:"paid_at,omitempty"`
	PayerUserID   *string    `gorm:"size:36;index" json:"payer_user_id,omitempty"`
	Remark        string     `gorm:"size:1024" json:"remark"`
	AttachmentURL string     `gorm:"size:512" json:"attachment_url"`
	CreatedBy     string     `gorm:"size:36;index" json:"created_by"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	DeletedAt     *time.Time `gorm:"index" json:"deleted_at,omitempty"`
}

type FreightSummary struct {
	Count       int64 `gorm:"-" json:"count"`
	TotalCents  int64 `gorm:"-" json:"total_cents"`
	UnpaidCents int64 `gorm:"-" json:"unpaid_cents"`
}
