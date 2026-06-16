package shared

import "testing"

func TestDefaultAdminConsoleSettingsAllowWarehouseClerkReceive(t *testing.T) {
	settings := DefaultAdminConsoleSettings()

	for _, capability := range []string{
		PermissionCreatePurchaseInbound,
		PermissionSubmitPurchaseInbound,
		PermissionCreatePurchaseDocuments,
		PermissionSubmitPurchaseDocuments,
	} {
		if !HasAdminConsolePermission(&settings, "warehouse_clerk", capability) {
			t.Fatalf("expected warehouse_clerk to have %s by default", capability)
		}
	}
}

func TestDefaultAdminConsoleSettingsKeepWarehouseClerkOutOfReview(t *testing.T) {
	settings := DefaultAdminConsoleSettings()

	for _, capability := range []string{
		PermissionReviewPurchaseInbound,
		PermissionCancelPurchaseInbound,
		PermissionManageMasterData,
		PermissionManageUsers,
	} {
		if HasAdminConsolePermission(&settings, "warehouse_clerk", capability) {
			t.Fatalf("expected warehouse_clerk not to have %s by default", capability)
		}
	}
}
