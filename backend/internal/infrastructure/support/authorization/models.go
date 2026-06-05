package authorization

import (
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/usecase/shared"
)

const (
	ResourceDocuments          = "documents"
	ResourcePurchaseDocuments  = "purchase_documents"
	ResourceSalesDocuments     = "sales_documents"
	ResourceInventoryDocuments = "inventory_documents"
	ResourcePurchaseInbound    = "purchase_inbound"
	ResourcePurchaseReturn     = "purchase_return"
	ResourceSalesOutbound      = "sales_outbound"
	ResourceSalesReturn        = "sales_return"
	ResourceStockCount         = "stock_count"
	ResourceStockAdjust        = "stock_adjust"
	ResourcePurchasePrice      = "purchase_price"
	ResourceSalesPrice         = "sales_price"
	ResourceMasterData         = "master_data"
	ResourceReports            = "reports"
	ResourceSettlement         = "settlement"
	ResourceAudit              = "audit"
	ResourceUsers              = "users"
	ResourceAssetCategory      = "asset_category"
	ResourceAsset              = "asset"
	ResourceAssetClaim         = "asset_claim"
	ResourceAssetRepair        = "asset_repair"
	ResourceAssetScrap         = "asset_scrap"
)

const (
	ActionCreate   authdomain.Action = "create"
	ActionSubmit   authdomain.Action = "submit"
	ActionReview   authdomain.Action = "review"
	ActionCancel   authdomain.Action = "cancel"
	ActionEdit     authdomain.Action = "edit"
	ActionManage   authdomain.Action = "manage"
	ActionExport   authdomain.Action = "export"
	ActionView     authdomain.Action = "view"
	ActionResubmit authdomain.Action = "resubmit"
	ActionReturn   authdomain.Action = "return"
	ActionComplete authdomain.Action = "complete"
)

type PermissionMapping struct {
	Capability string
	Resource   string
	Action     authdomain.Action
}

func PermissionMappings() []PermissionMapping {
	return []PermissionMapping{
		{Capability: shared.PermissionReviewDocuments, Resource: ResourceDocuments, Action: ActionReview},
		{Capability: shared.PermissionCreateDocuments, Resource: ResourceDocuments, Action: ActionCreate},
		{Capability: shared.PermissionSubmitDocuments, Resource: ResourceDocuments, Action: ActionSubmit},
		{Capability: shared.PermissionCreatePurchaseDocuments, Resource: ResourcePurchaseDocuments, Action: ActionCreate},
		{Capability: shared.PermissionCreateSalesDocuments, Resource: ResourceSalesDocuments, Action: ActionCreate},
		{Capability: shared.PermissionCreateInventoryDocuments, Resource: ResourceInventoryDocuments, Action: ActionCreate},
		{Capability: shared.PermissionSubmitPurchaseDocuments, Resource: ResourcePurchaseDocuments, Action: ActionSubmit},
		{Capability: shared.PermissionSubmitSalesDocuments, Resource: ResourceSalesDocuments, Action: ActionSubmit},
		{Capability: shared.PermissionSubmitInventoryDocuments, Resource: ResourceInventoryDocuments, Action: ActionSubmit},
		{Capability: shared.PermissionCreatePurchaseInbound, Resource: ResourcePurchaseInbound, Action: ActionCreate},
		{Capability: shared.PermissionSubmitPurchaseInbound, Resource: ResourcePurchaseInbound, Action: ActionSubmit},
		{Capability: shared.PermissionCreatePurchaseReturn, Resource: ResourcePurchaseReturn, Action: ActionCreate},
		{Capability: shared.PermissionSubmitPurchaseReturn, Resource: ResourcePurchaseReturn, Action: ActionSubmit},
		{Capability: shared.PermissionCreateSalesOutbound, Resource: ResourceSalesOutbound, Action: ActionCreate},
		{Capability: shared.PermissionSubmitSalesOutbound, Resource: ResourceSalesOutbound, Action: ActionSubmit},
		{Capability: shared.PermissionCreateSalesReturn, Resource: ResourceSalesReturn, Action: ActionCreate},
		{Capability: shared.PermissionSubmitSalesReturn, Resource: ResourceSalesReturn, Action: ActionSubmit},
		{Capability: shared.PermissionCreateStockCount, Resource: ResourceStockCount, Action: ActionCreate},
		{Capability: shared.PermissionSubmitStockCount, Resource: ResourceStockCount, Action: ActionSubmit},
		{Capability: shared.PermissionCreateStockAdjust, Resource: ResourceStockAdjust, Action: ActionCreate},
		{Capability: shared.PermissionSubmitStockAdjust, Resource: ResourceStockAdjust, Action: ActionSubmit},
		{Capability: shared.PermissionEditPurchasePrice, Resource: ResourcePurchasePrice, Action: ActionEdit},
		{Capability: shared.PermissionEditSalesPrice, Resource: ResourceSalesPrice, Action: ActionEdit},
		{Capability: shared.PermissionReviewPurchaseInbound, Resource: ResourcePurchaseInbound, Action: ActionReview},
		{Capability: shared.PermissionCancelPurchaseInbound, Resource: ResourcePurchaseInbound, Action: ActionCancel},
		{Capability: shared.PermissionReviewPurchaseReturn, Resource: ResourcePurchaseReturn, Action: ActionReview},
		{Capability: shared.PermissionCancelPurchaseReturn, Resource: ResourcePurchaseReturn, Action: ActionCancel},
		{Capability: shared.PermissionReviewSalesOutbound, Resource: ResourceSalesOutbound, Action: ActionReview},
		{Capability: shared.PermissionCancelSalesOutbound, Resource: ResourceSalesOutbound, Action: ActionCancel},
		{Capability: shared.PermissionReviewSalesReturn, Resource: ResourceSalesReturn, Action: ActionReview},
		{Capability: shared.PermissionCancelSalesReturn, Resource: ResourceSalesReturn, Action: ActionCancel},
		{Capability: shared.PermissionReviewStockCount, Resource: ResourceStockCount, Action: ActionReview},
		{Capability: shared.PermissionCancelStockCount, Resource: ResourceStockCount, Action: ActionCancel},
		{Capability: shared.PermissionReviewStockAdjust, Resource: ResourceStockAdjust, Action: ActionReview},
		{Capability: shared.PermissionCancelStockAdjust, Resource: ResourceStockAdjust, Action: ActionCancel},
		{Capability: shared.PermissionManageMasterData, Resource: ResourceMasterData, Action: ActionManage},
		{Capability: shared.PermissionExportReports, Resource: ResourceReports, Action: ActionExport},
		{Capability: shared.PermissionCancelDocuments, Resource: ResourceDocuments, Action: ActionCancel},
		{Capability: shared.PermissionViewSettlement, Resource: ResourceSettlement, Action: ActionView},
		{Capability: shared.PermissionManageSettlement, Resource: ResourceSettlement, Action: ActionManage},
		{Capability: shared.PermissionViewAudit, Resource: ResourceAudit, Action: ActionView},
		{Capability: shared.PermissionManageUsers, Resource: ResourceUsers, Action: ActionManage},
	}
}

func ResourceActionForCapability(capability string) (string, authdomain.Action, bool) {
	capability = strings.TrimSpace(capability)
	for _, mapping := range PermissionMappings() {
		if mapping.Capability == capability {
			return mapping.Resource, mapping.Action, true
		}
	}
	return "", "", false
}

func CapabilityFor(resource string, action authdomain.Action) (string, bool) {
	resource = strings.TrimSpace(resource)
	action = authdomain.Action(strings.TrimSpace(string(action)))
	for _, mapping := range PermissionMappings() {
		if mapping.Resource == resource && mapping.Action == action {
			return mapping.Capability, true
		}
	}
	return "", false
}
