package shared

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

const (
	AdminConsoleSettingKey = "admin_console"

	PermissionReviewDocuments          = "review_documents"
	PermissionCreateDocuments          = "create_documents"
	PermissionSubmitDocuments          = "submit_documents"
	PermissionCreatePurchaseDocuments  = "create_purchase_documents"
	PermissionCreateSalesDocuments     = "create_sales_documents"
	PermissionCreateInventoryDocuments = "create_inventory_documents"
	PermissionSubmitPurchaseDocuments  = "submit_purchase_documents"
	PermissionSubmitSalesDocuments     = "submit_sales_documents"
	PermissionSubmitInventoryDocuments = "submit_inventory_documents"
	PermissionCreatePurchaseInbound    = "create_purchase_inbound"
	PermissionSubmitPurchaseInbound    = "submit_purchase_inbound"
	PermissionCreatePurchaseReturn     = "create_purchase_return"
	PermissionSubmitPurchaseReturn     = "submit_purchase_return"
	PermissionCreateSalesOutbound      = "create_sales_outbound"
	PermissionSubmitSalesOutbound      = "submit_sales_outbound"
	PermissionCreateSalesReturn        = "create_sales_return"
	PermissionSubmitSalesReturn        = "submit_sales_return"
	PermissionCreateStockCount         = "create_stock_count"
	PermissionSubmitStockCount         = "submit_stock_count"
	PermissionCreateStockAdjust        = "create_stock_adjust"
	PermissionSubmitStockAdjust        = "submit_stock_adjust"
	PermissionEditPurchasePrice        = "edit_purchase_price"
	PermissionEditSalesPrice           = "edit_sales_price"
	PermissionReviewPurchaseInbound    = "review_purchase_inbound"
	PermissionCancelPurchaseInbound    = "cancel_purchase_inbound"
	PermissionReviewPurchaseReturn     = "review_purchase_return"
	PermissionCancelPurchaseReturn     = "cancel_purchase_return"
	PermissionReviewSalesOutbound      = "review_sales_outbound"
	PermissionCancelSalesOutbound      = "cancel_sales_outbound"
	PermissionReviewSalesReturn        = "review_sales_return"
	PermissionCancelSalesReturn        = "cancel_sales_return"
	PermissionReviewStockCount         = "review_stock_count"
	PermissionCancelStockCount         = "cancel_stock_count"
	PermissionReviewStockAdjust        = "review_stock_adjust"
	PermissionCancelStockAdjust        = "cancel_stock_adjust"
	PermissionManageMasterData         = "manage_master_data"
	PermissionExportReports            = "export_reports"
	PermissionCancelDocuments          = "cancel_documents"
	PermissionViewSettlement           = "view_settlement"
	PermissionManageSettlement         = "manage_settlement"
	PermissionViewAudit                = "view_audit"
	PermissionManageUsers              = "manage_users"
)

type AdminConsolePermissionProfile struct {
	ReviewDocuments          bool `json:"review_documents"`
	CreateDocuments          bool `json:"create_documents"`
	SubmitDocuments          bool `json:"submit_documents"`
	CreatePurchaseDocuments  bool `json:"create_purchase_documents"`
	CreateSalesDocuments     bool `json:"create_sales_documents"`
	CreateInventoryDocuments bool `json:"create_inventory_documents"`
	SubmitPurchaseDocuments  bool `json:"submit_purchase_documents"`
	SubmitSalesDocuments     bool `json:"submit_sales_documents"`
	SubmitInventoryDocuments bool `json:"submit_inventory_documents"`
	CreatePurchaseInbound    bool `json:"create_purchase_inbound"`
	SubmitPurchaseInbound    bool `json:"submit_purchase_inbound"`
	CreatePurchaseReturn     bool `json:"create_purchase_return"`
	SubmitPurchaseReturn     bool `json:"submit_purchase_return"`
	CreateSalesOutbound      bool `json:"create_sales_outbound"`
	SubmitSalesOutbound      bool `json:"submit_sales_outbound"`
	CreateSalesReturn        bool `json:"create_sales_return"`
	SubmitSalesReturn        bool `json:"submit_sales_return"`
	CreateStockCount         bool `json:"create_stock_count"`
	SubmitStockCount         bool `json:"submit_stock_count"`
	CreateStockAdjust        bool `json:"create_stock_adjust"`
	SubmitStockAdjust        bool `json:"submit_stock_adjust"`
	EditPurchasePrice        bool `json:"edit_purchase_price"`
	EditSalesPrice           bool `json:"edit_sales_price"`
	ReviewPurchaseInbound    bool `json:"review_purchase_inbound"`
	CancelPurchaseInbound    bool `json:"cancel_purchase_inbound"`
	ReviewPurchaseReturn     bool `json:"review_purchase_return"`
	CancelPurchaseReturn     bool `json:"cancel_purchase_return"`
	ReviewSalesOutbound      bool `json:"review_sales_outbound"`
	CancelSalesOutbound      bool `json:"cancel_sales_outbound"`
	ReviewSalesReturn        bool `json:"review_sales_return"`
	CancelSalesReturn        bool `json:"cancel_sales_return"`
	ReviewStockCount         bool `json:"review_stock_count"`
	CancelStockCount         bool `json:"cancel_stock_count"`
	ReviewStockAdjust        bool `json:"review_stock_adjust"`
	CancelStockAdjust        bool `json:"cancel_stock_adjust"`
	ManageMasterData         bool `json:"manage_master_data"`
	ExportReports            bool `json:"export_reports"`
	CancelDocuments          bool `json:"cancel_documents"`
	ViewSettlement           bool `json:"view_settlement"`
	ManageSettlement         bool `json:"manage_settlement"`
	ViewAudit                bool `json:"view_audit"`
	ManageUsers              bool `json:"manage_users"`
}

type AdminConsolePermissionMatrix struct {
	Owner           AdminConsolePermissionProfile `json:"owner"`
	Admin           AdminConsolePermissionProfile `json:"admin"`
	Buyer           AdminConsolePermissionProfile `json:"buyer"`
	Seller          AdminConsolePermissionProfile `json:"seller"`
	WarehouseClerk  AdminConsolePermissionProfile `json:"warehouse_clerk"`
	Auditor         AdminConsolePermissionProfile `json:"auditor"`
	ProductLead     AdminConsolePermissionProfile `json:"product_lead"`
	OperationsLead  AdminConsolePermissionProfile `json:"operations_lead"`
	SupplyChainLead AdminConsolePermissionProfile `json:"supply_chain_lead"`
	StoreManager    AdminConsolePermissionProfile `json:"store_manager"`
	StoreClerk      AdminConsolePermissionProfile `json:"store_clerk"`
}

type AdminConsoleAlertPolicy struct {
	LowStockEnabled            bool `json:"low_stock_enabled"`
	PendingReviewEnabled       bool `json:"pending_review_enabled"`
	SettlementOverdueEnabled   bool `json:"settlement_overdue_enabled"`
	SettlementOverdueGraceDays int  `json:"settlement_overdue_grace_days"`
}

type AdminConsoleSettings struct {
	Permissions   AdminConsolePermissionMatrix `json:"permissions"`
	Alerts        AdminConsoleAlertPolicy      `json:"alerts"`
	UpdatedBy     string                       `json:"updated_by"`
	UpdatedByName string                       `json:"updated_by_name,omitempty"`
	UpdatedAt     time.Time                    `json:"updated_at"`
}

func DefaultAdminConsoleSettings() AdminConsoleSettings {
	return AdminConsoleSettings{
		Permissions: AdminConsolePermissionMatrix{
			Owner: AdminConsolePermissionProfile{
				ReviewDocuments:          true,
				CreateDocuments:          true,
				SubmitDocuments:          true,
				CreatePurchaseDocuments:  true,
				CreateSalesDocuments:     true,
				CreateInventoryDocuments: true,
				SubmitPurchaseDocuments:  true,
				SubmitSalesDocuments:     true,
				SubmitInventoryDocuments: true,
				CreatePurchaseInbound:    true,
				SubmitPurchaseInbound:    true,
				CreatePurchaseReturn:     true,
				SubmitPurchaseReturn:     true,
				CreateSalesOutbound:      true,
				SubmitSalesOutbound:      true,
				CreateSalesReturn:        true,
				SubmitSalesReturn:        true,
				CreateStockCount:         true,
				SubmitStockCount:         true,
				CreateStockAdjust:        true,
				SubmitStockAdjust:        true,
				EditPurchasePrice:        true,
				EditSalesPrice:           true,
				ReviewPurchaseInbound:    true,
				CancelPurchaseInbound:    true,
				ReviewPurchaseReturn:     true,
				CancelPurchaseReturn:     true,
				ReviewSalesOutbound:      true,
				CancelSalesOutbound:      true,
				ReviewSalesReturn:        true,
				CancelSalesReturn:        true,
				ReviewStockCount:         true,
				CancelStockCount:         true,
				ReviewStockAdjust:        true,
				CancelStockAdjust:        true,
				ManageMasterData:         true,
				ExportReports:            true,
				CancelDocuments:          true,
				ViewSettlement:           true,
				ManageSettlement:         true,
				ViewAudit:                true,
				ManageUsers:              true,
			},
			Admin: AdminConsolePermissionProfile{
				ReviewDocuments:          true,
				CreateDocuments:          true,
				SubmitDocuments:          true,
				CreatePurchaseDocuments:  true,
				CreateSalesDocuments:     true,
				CreateInventoryDocuments: true,
				SubmitPurchaseDocuments:  true,
				SubmitSalesDocuments:     true,
				SubmitInventoryDocuments: true,
				CreatePurchaseInbound:    true,
				SubmitPurchaseInbound:    true,
				CreatePurchaseReturn:     true,
				SubmitPurchaseReturn:     true,
				CreateSalesOutbound:      true,
				SubmitSalesOutbound:      true,
				CreateSalesReturn:        true,
				SubmitSalesReturn:        true,
				CreateStockCount:         true,
				SubmitStockCount:         true,
				CreateStockAdjust:        true,
				SubmitStockAdjust:        true,
				EditPurchasePrice:        true,
				EditSalesPrice:           true,
				ReviewPurchaseInbound:    true,
				CancelPurchaseInbound:    true,
				ReviewPurchaseReturn:     true,
				CancelPurchaseReturn:     true,
				ReviewSalesOutbound:      true,
				CancelSalesOutbound:      true,
				ReviewSalesReturn:        true,
				CancelSalesReturn:        true,
				ReviewStockCount:         true,
				CancelStockCount:         true,
				ReviewStockAdjust:        true,
				CancelStockAdjust:        true,
				ManageMasterData:         true,
				ExportReports:            true,
				CancelDocuments:          true,
				ViewSettlement:           true,
				ManageSettlement:         true,
				ViewAudit:                true,
				ManageUsers:              true,
			},
			Buyer: AdminConsolePermissionProfile{
				CreateDocuments:         true,
				SubmitDocuments:         true,
				CreatePurchaseDocuments: true,
				SubmitPurchaseDocuments: true,
				CreatePurchaseInbound:   true,
				SubmitPurchaseInbound:   true,
				CreatePurchaseReturn:    true,
				SubmitPurchaseReturn:    true,
				EditPurchasePrice:       true,
				ManageMasterData:        true,
			},
			Seller: AdminConsolePermissionProfile{
				CreateDocuments:      true,
				SubmitDocuments:      true,
				CreateSalesDocuments: true,
				SubmitSalesDocuments: true,
				CreateSalesOutbound:  true,
				SubmitSalesOutbound:  true,
				CreateSalesReturn:    true,
				SubmitSalesReturn:    true,
				EditSalesPrice:       true,
				ManageMasterData:     true,
			},
			WarehouseClerk: AdminConsolePermissionProfile{
				CreateDocuments:          true,
				SubmitDocuments:          true,
				CreatePurchaseDocuments:  true,
				SubmitPurchaseDocuments:  true,
				CreateInventoryDocuments: true,
				SubmitInventoryDocuments: true,
				CreatePurchaseInbound:    true,
				SubmitPurchaseInbound:    true,
				CreateStockCount:         true,
				SubmitStockCount:         true,
				CreateStockAdjust:        true,
				SubmitStockAdjust:        true,
			},
			Auditor: AdminConsolePermissionProfile{
				ExportReports:  true,
				ViewSettlement: true,
				ViewAudit:      true,
			},
			ProductLead: AdminConsolePermissionProfile{
				ReviewDocuments: true,
				ExportReports:   true,
			},
			OperationsLead: AdminConsolePermissionProfile{
				ReviewDocuments: true,
				ExportReports:   true,
			},
			SupplyChainLead: AdminConsolePermissionProfile{
				ReviewDocuments:          true,
				CreateDocuments:          true,
				SubmitDocuments:          true,
				CreatePurchaseDocuments:  true,
				SubmitPurchaseDocuments:  true,
				CreateInventoryDocuments: true,
				SubmitInventoryDocuments: true,
				CreatePurchaseInbound:    true,
				SubmitPurchaseInbound:    true,
				CreatePurchaseReturn:     true,
				SubmitPurchaseReturn:     true,
				CreateStockCount:         true,
				SubmitStockCount:         true,
				CreateStockAdjust:        true,
				SubmitStockAdjust:        true,
				EditPurchasePrice:        true,
				ReviewPurchaseInbound:    true,
				CancelPurchaseInbound:    true,
				ReviewPurchaseReturn:     true,
				CancelPurchaseReturn:     true,
				ReviewStockCount:         true,
				CancelStockCount:         true,
				ReviewStockAdjust:        true,
				CancelStockAdjust:        true,
				ManageMasterData:         true,
				ExportReports:            true,
				ViewSettlement:           true,
				ManageSettlement:         true,
			},
			StoreManager: AdminConsolePermissionProfile{
				CreateDocuments:          true,
				SubmitDocuments:          true,
				CreateInventoryDocuments: true,
				SubmitInventoryDocuments: true,
				CreateStockCount:         true,
				SubmitStockCount:         true,
				CreateStockAdjust:        true,
				SubmitStockAdjust:        true,
				ReviewStockCount:         true,
				CancelStockCount:         true,
				ReviewStockAdjust:        true,
				CancelStockAdjust:        true,
				ExportReports:            true,
				ViewSettlement:           true,
			},
			StoreClerk: AdminConsolePermissionProfile{
				CreateDocuments:          true,
				SubmitDocuments:          true,
				CreateInventoryDocuments: true,
				SubmitInventoryDocuments: true,
				CreateStockCount:         true,
				SubmitStockCount:         true,
				CreateStockAdjust:        true,
				SubmitStockAdjust:        true,
			},
		},
		Alerts: AdminConsoleAlertPolicy{
			LowStockEnabled:            true,
			PendingReviewEnabled:       true,
			SettlementOverdueEnabled:   true,
			SettlementOverdueGraceDays: 0,
		},
	}
}

func LoadAdminConsoleSettings(ctx context.Context, q repositories.Querier) (*AdminConsoleSettings, error) {
	defaults := DefaultAdminConsoleSettings()
	if q == nil {
		return &defaults, nil
	}
	var item entities.SystemSetting
	if err := q.QueryRow(ctx, `
		SELECT key, value_json, updated_by, updated_at
		FROM system_settings
		WHERE key = $1
	`, AdminConsoleSettingKey).Scan(&item.Key, &item.ValueJSON, &item.UpdatedBy, &item.UpdatedAt); err != nil {
		if isNoRows(err) {
			return &defaults, nil
		}
		return nil, err
	}
	rawBytes := []byte(item.ValueJSON)
	var settings AdminConsoleSettings
	if err := json.Unmarshal(rawBytes, &settings); err != nil {
		return &defaults, nil
	}
	var rawMap map[string]any
	_ = json.Unmarshal(rawBytes, &rawMap)
	settings = mergeAdminConsoleSettings(defaults, settings, rawMap)
	settings.UpdatedByName = resolveUserDisplayName(ctx, q, settings.UpdatedBy)
	return &settings, nil
}

func SaveAdminConsoleSettings(ctx context.Context, q repositories.Querier, settings AdminConsoleSettings) error {
	if q == nil {
		return errors.New("nil db")
	}
	settings.UpdatedByName = ""
	value, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	return q.Exec(ctx, `
		INSERT INTO system_settings (key, value_json, updated_by, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (key) DO UPDATE
		SET value_json = EXCLUDED.value_json,
		    updated_by = EXCLUDED.updated_by,
		    updated_at = EXCLUDED.updated_at
	`, AdminConsoleSettingKey, string(value), settings.UpdatedBy, settings.UpdatedAt)
}

func resolveUserDisplayName(ctx context.Context, q repositories.Querier, userID string) string {
	userID = strings.TrimSpace(userID)
	if userID == "" || q == nil {
		return ""
	}
	var name string
	if err := q.QueryRow(ctx, `
		SELECT COALESCE(NULLIF(nickname, ''), email, '')
		FROM users
		WHERE id = $1
	`, userID).Scan(&name); err != nil {
		return ""
	}
	return strings.TrimSpace(name)
}

func ValidateAdminConsoleSettings(settings AdminConsoleSettings) error {
	if settings.Alerts.SettlementOverdueGraceDays < 0 || settings.Alerts.SettlementOverdueGraceDays > 60 {
		return errors.New("INVALID_SETTLEMENT_OVERDUE_GRACE_DAYS")
	}
	return nil
}

func HasAdminConsolePermission(settings *AdminConsoleSettings, role, capability string) bool {
	role = strings.TrimSpace(role)
	if role == "" {
		return false
	}
	current := DefaultAdminConsoleSettings()
	if settings != nil {
		current = *settings
	}
	profile := profileByRole(current.Permissions, role)
	switch capability {
	case PermissionReviewDocuments:
		return profile.ReviewDocuments
	case PermissionCreateDocuments:
		return profile.CreateDocuments
	case PermissionSubmitDocuments:
		return profile.SubmitDocuments
	case PermissionCreatePurchaseDocuments:
		return profile.CreatePurchaseDocuments
	case PermissionCreateSalesDocuments:
		return profile.CreateSalesDocuments
	case PermissionCreateInventoryDocuments:
		return profile.CreateInventoryDocuments
	case PermissionSubmitPurchaseDocuments:
		return profile.SubmitPurchaseDocuments
	case PermissionSubmitSalesDocuments:
		return profile.SubmitSalesDocuments
	case PermissionSubmitInventoryDocuments:
		return profile.SubmitInventoryDocuments
	case PermissionCreatePurchaseInbound:
		return profile.CreatePurchaseInbound
	case PermissionSubmitPurchaseInbound:
		return profile.SubmitPurchaseInbound
	case PermissionCreatePurchaseReturn:
		return profile.CreatePurchaseReturn
	case PermissionSubmitPurchaseReturn:
		return profile.SubmitPurchaseReturn
	case PermissionCreateSalesOutbound:
		return profile.CreateSalesOutbound
	case PermissionSubmitSalesOutbound:
		return profile.SubmitSalesOutbound
	case PermissionCreateSalesReturn:
		return profile.CreateSalesReturn
	case PermissionSubmitSalesReturn:
		return profile.SubmitSalesReturn
	case PermissionCreateStockCount:
		return profile.CreateStockCount
	case PermissionSubmitStockCount:
		return profile.SubmitStockCount
	case PermissionCreateStockAdjust:
		return profile.CreateStockAdjust
	case PermissionSubmitStockAdjust:
		return profile.SubmitStockAdjust
	case PermissionEditPurchasePrice:
		return profile.EditPurchasePrice
	case PermissionEditSalesPrice:
		return profile.EditSalesPrice
	case PermissionReviewPurchaseInbound:
		return profile.ReviewPurchaseInbound
	case PermissionCancelPurchaseInbound:
		return profile.CancelPurchaseInbound
	case PermissionReviewPurchaseReturn:
		return profile.ReviewPurchaseReturn
	case PermissionCancelPurchaseReturn:
		return profile.CancelPurchaseReturn
	case PermissionReviewSalesOutbound:
		return profile.ReviewSalesOutbound
	case PermissionCancelSalesOutbound:
		return profile.CancelSalesOutbound
	case PermissionReviewSalesReturn:
		return profile.ReviewSalesReturn
	case PermissionCancelSalesReturn:
		return profile.CancelSalesReturn
	case PermissionReviewStockCount:
		return profile.ReviewStockCount
	case PermissionCancelStockCount:
		return profile.CancelStockCount
	case PermissionReviewStockAdjust:
		return profile.ReviewStockAdjust
	case PermissionCancelStockAdjust:
		return profile.CancelStockAdjust
	case PermissionManageMasterData:
		return profile.ManageMasterData
	case PermissionExportReports:
		return profile.ExportReports
	case PermissionCancelDocuments:
		return profile.CancelDocuments
	case PermissionViewSettlement:
		return profile.ViewSettlement
	case PermissionManageSettlement:
		return profile.ManageSettlement
	case PermissionViewAudit:
		return profile.ViewAudit
	case PermissionManageUsers:
		return profile.ManageUsers
	default:
		return false
	}
}

func EnsureAdminConsolePermission(ctx context.Context, q repositories.Querier, role, capability string, allowedRoles ...string) error {
	if authz := authdomain.AuthorizationFromContext(ctx); authz != nil {
		checkCtx := repositories.WithQuerier(ctx, q)
		resp, err := authz.Check(checkCtx, &authdomain.CheckRequest{
			Role:         role,
			Capability:   capability,
			AllowedRoles: append([]string(nil), allowedRoles...),
		})
		if err != nil {
			return err
		}
		if resp != nil && resp.Allowed {
			return nil
		}
		reason := authdomain.AuthorizationReasonForbidden
		if resp != nil && strings.TrimSpace(resp.Reason) != "" {
			reason = resp.Reason
		}
		return errors.New(reason)
	}

	role = strings.TrimSpace(role)
	if role == "" {
		return errors.New("ROLE_REQUIRED")
	}
	if len(allowedRoles) > 0 {
		allowed := make(map[string]struct{}, len(allowedRoles))
		for _, item := range allowedRoles {
			if v := strings.TrimSpace(item); v != "" {
				allowed[v] = struct{}{}
			}
		}
		if _, ok := allowed[role]; !ok {
			return errors.New("FORBIDDEN")
		}
	}
	settings, err := LoadAdminConsoleSettings(ctx, q)
	if err != nil {
		return err
	}
	if !HasAdminConsolePermission(settings, role, capability) {
		return errors.New("FORBIDDEN")
	}
	return nil
}

func profileByRole(matrix AdminConsolePermissionMatrix, role string) AdminConsolePermissionProfile {
	switch strings.TrimSpace(role) {
	case "owner":
		return matrix.Owner
	case "admin":
		return matrix.Admin
	case "buyer":
		return matrix.Buyer
	case "seller":
		return matrix.Seller
	case "warehouse_clerk":
		return matrix.WarehouseClerk
	case "auditor":
		return matrix.Auditor
	case "product_lead":
		return matrix.ProductLead
	case "operations_lead":
		return matrix.OperationsLead
	case "supply_chain_lead":
		return matrix.SupplyChainLead
	case "store_manager":
		return matrix.StoreManager
	case "store_clerk":
		return matrix.StoreClerk
	default:
		return AdminConsolePermissionProfile{}
	}
}

func mergeAdminConsoleSettings(defaults, current AdminConsoleSettings, raw map[string]any) AdminConsoleSettings {
	if !hasNestedKey(raw, "updated_at") || current.UpdatedAt.IsZero() {
		current.UpdatedAt = defaults.UpdatedAt
	}
	if !hasNestedKey(raw, "updated_by") || strings.TrimSpace(current.UpdatedBy) == "" {
		current.UpdatedBy = defaults.UpdatedBy
	}
	mergeProfile := func(roleKey string, currentProfile *AdminConsolePermissionProfile, defaultProfile AdminConsolePermissionProfile) {
		if !hasNestedKey(raw, "permissions", roleKey, "review_documents") {
			currentProfile.ReviewDocuments = defaultProfile.ReviewDocuments
		}
		if !hasNestedKey(raw, "permissions", roleKey, "create_documents") {
			currentProfile.CreateDocuments = defaultProfile.CreateDocuments
		}
		if !hasNestedKey(raw, "permissions", roleKey, "submit_documents") {
			currentProfile.SubmitDocuments = defaultProfile.SubmitDocuments
		}
		if !hasNestedKey(raw, "permissions", roleKey, "create_purchase_documents") {
			if hasNestedKey(raw, "permissions", roleKey, "create_documents") {
				currentProfile.CreatePurchaseDocuments = currentProfile.CreateDocuments
			} else {
				currentProfile.CreatePurchaseDocuments = defaultProfile.CreatePurchaseDocuments
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "create_sales_documents") {
			if hasNestedKey(raw, "permissions", roleKey, "create_documents") {
				currentProfile.CreateSalesDocuments = currentProfile.CreateDocuments
			} else {
				currentProfile.CreateSalesDocuments = defaultProfile.CreateSalesDocuments
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "create_inventory_documents") {
			if hasNestedKey(raw, "permissions", roleKey, "create_documents") {
				currentProfile.CreateInventoryDocuments = currentProfile.CreateDocuments
			} else {
				currentProfile.CreateInventoryDocuments = defaultProfile.CreateInventoryDocuments
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "submit_purchase_documents") {
			if hasNestedKey(raw, "permissions", roleKey, "submit_documents") {
				currentProfile.SubmitPurchaseDocuments = currentProfile.SubmitDocuments
			} else {
				currentProfile.SubmitPurchaseDocuments = defaultProfile.SubmitPurchaseDocuments
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "submit_sales_documents") {
			if hasNestedKey(raw, "permissions", roleKey, "submit_documents") {
				currentProfile.SubmitSalesDocuments = currentProfile.SubmitDocuments
			} else {
				currentProfile.SubmitSalesDocuments = defaultProfile.SubmitSalesDocuments
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "submit_inventory_documents") {
			if hasNestedKey(raw, "permissions", roleKey, "submit_documents") {
				currentProfile.SubmitInventoryDocuments = currentProfile.SubmitDocuments
			} else {
				currentProfile.SubmitInventoryDocuments = defaultProfile.SubmitInventoryDocuments
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "create_purchase_inbound") {
			if hasNestedKey(raw, "permissions", roleKey, "create_purchase_documents") {
				currentProfile.CreatePurchaseInbound = currentProfile.CreatePurchaseDocuments
			} else {
				currentProfile.CreatePurchaseInbound = defaultProfile.CreatePurchaseInbound
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "submit_purchase_inbound") {
			if hasNestedKey(raw, "permissions", roleKey, "submit_purchase_documents") {
				currentProfile.SubmitPurchaseInbound = currentProfile.SubmitPurchaseDocuments
			} else {
				currentProfile.SubmitPurchaseInbound = defaultProfile.SubmitPurchaseInbound
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "create_purchase_return") {
			if hasNestedKey(raw, "permissions", roleKey, "create_purchase_documents") {
				currentProfile.CreatePurchaseReturn = currentProfile.CreatePurchaseDocuments
			} else {
				currentProfile.CreatePurchaseReturn = defaultProfile.CreatePurchaseReturn
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "submit_purchase_return") {
			if hasNestedKey(raw, "permissions", roleKey, "submit_purchase_documents") {
				currentProfile.SubmitPurchaseReturn = currentProfile.SubmitPurchaseDocuments
			} else {
				currentProfile.SubmitPurchaseReturn = defaultProfile.SubmitPurchaseReturn
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "create_sales_outbound") {
			if hasNestedKey(raw, "permissions", roleKey, "create_sales_documents") {
				currentProfile.CreateSalesOutbound = currentProfile.CreateSalesDocuments
			} else {
				currentProfile.CreateSalesOutbound = defaultProfile.CreateSalesOutbound
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "submit_sales_outbound") {
			if hasNestedKey(raw, "permissions", roleKey, "submit_sales_documents") {
				currentProfile.SubmitSalesOutbound = currentProfile.SubmitSalesDocuments
			} else {
				currentProfile.SubmitSalesOutbound = defaultProfile.SubmitSalesOutbound
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "create_sales_return") {
			if hasNestedKey(raw, "permissions", roleKey, "create_sales_documents") {
				currentProfile.CreateSalesReturn = currentProfile.CreateSalesDocuments
			} else {
				currentProfile.CreateSalesReturn = defaultProfile.CreateSalesReturn
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "submit_sales_return") {
			if hasNestedKey(raw, "permissions", roleKey, "submit_sales_documents") {
				currentProfile.SubmitSalesReturn = currentProfile.SubmitSalesDocuments
			} else {
				currentProfile.SubmitSalesReturn = defaultProfile.SubmitSalesReturn
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "create_stock_count") {
			if hasNestedKey(raw, "permissions", roleKey, "create_inventory_documents") {
				currentProfile.CreateStockCount = currentProfile.CreateInventoryDocuments
			} else {
				currentProfile.CreateStockCount = defaultProfile.CreateStockCount
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "submit_stock_count") {
			if hasNestedKey(raw, "permissions", roleKey, "submit_inventory_documents") {
				currentProfile.SubmitStockCount = currentProfile.SubmitInventoryDocuments
			} else {
				currentProfile.SubmitStockCount = defaultProfile.SubmitStockCount
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "create_stock_adjust") {
			if hasNestedKey(raw, "permissions", roleKey, "create_inventory_documents") {
				currentProfile.CreateStockAdjust = currentProfile.CreateInventoryDocuments
			} else {
				currentProfile.CreateStockAdjust = defaultProfile.CreateStockAdjust
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "submit_stock_adjust") {
			if hasNestedKey(raw, "permissions", roleKey, "submit_inventory_documents") {
				currentProfile.SubmitStockAdjust = currentProfile.SubmitInventoryDocuments
			} else {
				currentProfile.SubmitStockAdjust = defaultProfile.SubmitStockAdjust
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "edit_purchase_price") {
			currentProfile.EditPurchasePrice = defaultProfile.EditPurchasePrice
		}
		if !hasNestedKey(raw, "permissions", roleKey, "edit_sales_price") {
			currentProfile.EditSalesPrice = defaultProfile.EditSalesPrice
		}
		if !hasNestedKey(raw, "permissions", roleKey, "review_purchase_inbound") {
			if hasNestedKey(raw, "permissions", roleKey, "review_documents") {
				currentProfile.ReviewPurchaseInbound = currentProfile.ReviewDocuments
			} else {
				currentProfile.ReviewPurchaseInbound = defaultProfile.ReviewPurchaseInbound
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "cancel_purchase_inbound") {
			if hasNestedKey(raw, "permissions", roleKey, "cancel_documents") {
				currentProfile.CancelPurchaseInbound = currentProfile.CancelDocuments
			} else {
				currentProfile.CancelPurchaseInbound = defaultProfile.CancelPurchaseInbound
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "review_purchase_return") {
			if hasNestedKey(raw, "permissions", roleKey, "review_documents") {
				currentProfile.ReviewPurchaseReturn = currentProfile.ReviewDocuments
			} else {
				currentProfile.ReviewPurchaseReturn = defaultProfile.ReviewPurchaseReturn
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "cancel_purchase_return") {
			if hasNestedKey(raw, "permissions", roleKey, "cancel_documents") {
				currentProfile.CancelPurchaseReturn = currentProfile.CancelDocuments
			} else {
				currentProfile.CancelPurchaseReturn = defaultProfile.CancelPurchaseReturn
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "review_sales_outbound") {
			if hasNestedKey(raw, "permissions", roleKey, "review_documents") {
				currentProfile.ReviewSalesOutbound = currentProfile.ReviewDocuments
			} else {
				currentProfile.ReviewSalesOutbound = defaultProfile.ReviewSalesOutbound
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "cancel_sales_outbound") {
			if hasNestedKey(raw, "permissions", roleKey, "cancel_documents") {
				currentProfile.CancelSalesOutbound = currentProfile.CancelDocuments
			} else {
				currentProfile.CancelSalesOutbound = defaultProfile.CancelSalesOutbound
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "review_sales_return") {
			if hasNestedKey(raw, "permissions", roleKey, "review_documents") {
				currentProfile.ReviewSalesReturn = currentProfile.ReviewDocuments
			} else {
				currentProfile.ReviewSalesReturn = defaultProfile.ReviewSalesReturn
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "cancel_sales_return") {
			if hasNestedKey(raw, "permissions", roleKey, "cancel_documents") {
				currentProfile.CancelSalesReturn = currentProfile.CancelDocuments
			} else {
				currentProfile.CancelSalesReturn = defaultProfile.CancelSalesReturn
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "review_stock_count") {
			if hasNestedKey(raw, "permissions", roleKey, "review_documents") {
				currentProfile.ReviewStockCount = currentProfile.ReviewDocuments
			} else {
				currentProfile.ReviewStockCount = defaultProfile.ReviewStockCount
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "cancel_stock_count") {
			if hasNestedKey(raw, "permissions", roleKey, "cancel_documents") {
				currentProfile.CancelStockCount = currentProfile.CancelDocuments
			} else {
				currentProfile.CancelStockCount = defaultProfile.CancelStockCount
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "review_stock_adjust") {
			if hasNestedKey(raw, "permissions", roleKey, "review_documents") {
				currentProfile.ReviewStockAdjust = currentProfile.ReviewDocuments
			} else {
				currentProfile.ReviewStockAdjust = defaultProfile.ReviewStockAdjust
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "cancel_stock_adjust") {
			if hasNestedKey(raw, "permissions", roleKey, "cancel_documents") {
				currentProfile.CancelStockAdjust = currentProfile.CancelDocuments
			} else {
				currentProfile.CancelStockAdjust = defaultProfile.CancelStockAdjust
			}
		}
		if !hasNestedKey(raw, "permissions", roleKey, "manage_master_data") {
			currentProfile.ManageMasterData = defaultProfile.ManageMasterData
		}
		if !hasNestedKey(raw, "permissions", roleKey, "export_reports") {
			currentProfile.ExportReports = defaultProfile.ExportReports
		}
		if !hasNestedKey(raw, "permissions", roleKey, "cancel_documents") {
			currentProfile.CancelDocuments = defaultProfile.CancelDocuments
		}
		if !hasNestedKey(raw, "permissions", roleKey, "view_settlement") {
			currentProfile.ViewSettlement = defaultProfile.ViewSettlement
		}
		if !hasNestedKey(raw, "permissions", roleKey, "manage_settlement") {
			currentProfile.ManageSettlement = defaultProfile.ManageSettlement
		}
		if !hasNestedKey(raw, "permissions", roleKey, "view_audit") {
			currentProfile.ViewAudit = defaultProfile.ViewAudit
		}
		if !hasNestedKey(raw, "permissions", roleKey, "manage_users") {
			currentProfile.ManageUsers = defaultProfile.ManageUsers
		}
	}
	mergeProfile("owner", &current.Permissions.Owner, defaults.Permissions.Owner)
	mergeProfile("admin", &current.Permissions.Admin, defaults.Permissions.Admin)
	mergeProfile("buyer", &current.Permissions.Buyer, defaults.Permissions.Buyer)
	mergeProfile("seller", &current.Permissions.Seller, defaults.Permissions.Seller)
	mergeProfile("warehouse_clerk", &current.Permissions.WarehouseClerk, defaults.Permissions.WarehouseClerk)
	mergeProfile("auditor", &current.Permissions.Auditor, defaults.Permissions.Auditor)
	mergeProfile("product_lead", &current.Permissions.ProductLead, defaults.Permissions.ProductLead)
	mergeProfile("operations_lead", &current.Permissions.OperationsLead, defaults.Permissions.OperationsLead)
	mergeProfile("supply_chain_lead", &current.Permissions.SupplyChainLead, defaults.Permissions.SupplyChainLead)
	mergeProfile("store_manager", &current.Permissions.StoreManager, defaults.Permissions.StoreManager)
	mergeProfile("store_clerk", &current.Permissions.StoreClerk, defaults.Permissions.StoreClerk)
	if !hasNestedKey(raw, "alerts", "low_stock_enabled") {
		current.Alerts.LowStockEnabled = defaults.Alerts.LowStockEnabled
	}
	if !hasNestedKey(raw, "alerts", "pending_review_enabled") {
		current.Alerts.PendingReviewEnabled = defaults.Alerts.PendingReviewEnabled
	}
	if !hasNestedKey(raw, "alerts", "settlement_overdue_enabled") {
		current.Alerts.SettlementOverdueEnabled = defaults.Alerts.SettlementOverdueEnabled
	}
	if !hasNestedKey(raw, "alerts", "settlement_overdue_grace_days") {
		current.Alerts.SettlementOverdueGraceDays = defaults.Alerts.SettlementOverdueGraceDays
	}
	return current
}

type actorRoleContextKey struct{}

func WithActorRole(ctx context.Context, role string) context.Context {
	return context.WithValue(ctx, actorRoleContextKey{}, strings.TrimSpace(role))
}

func ActorRoleFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	role, _ := ctx.Value(actorRoleContextKey{}).(string)
	return strings.TrimSpace(role)
}

func EnsureContextAdminConsolePermission(ctx context.Context, q repositories.Querier, capability string, allowedRoles ...string) error {
	role := ActorRoleFromContext(ctx)
	if role == "" {
		return nil
	}
	return EnsureAdminConsolePermission(ctx, q, role, capability, allowedRoles...)
}

func hasNestedKey(raw map[string]any, path ...string) bool {
	if len(path) == 0 {
		return true
	}
	current := any(raw)
	for _, key := range path {
		nextMap, ok := current.(map[string]any)
		if !ok {
			return false
		}
		next, ok := nextMap[key]
		if !ok {
			return false
		}
		current = next
	}
	return true
}
