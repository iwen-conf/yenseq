package authorization

import (
	"context"
	"strings"
	"testing"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"cloudpsi-backend/internal/usecase/shared"
	"gorm.io/gorm"
)

func TestCheckMatchesAdminConsolePermissionMatrix(t *testing.T) {
	ctx := context.Background()
	db := openAuthorizationTestDB(t)
	q := sqlite.NewGormQuerier(db)
	authz, err := NewService(q)
	if err != nil {
		t.Fatalf("new authz: %v", err)
	}
	if err := SeedDefaultPolicies(ctx, authz); err != nil {
		t.Fatalf("seed policies: %v", err)
	}

	roles := []string{"owner", "admin", "buyer", "seller", "warehouse_clerk", "auditor", "supply_chain_lead", "store_manager", "store_clerk", "unknown", ""}
	allowedRoleSets := [][]string{
		nil,
		{"owner", "admin"},
		{"owner", "admin", "buyer", "warehouse_clerk"},
		{"owner", "admin", "auditor"},
		{"owner", "admin", "store_manager", "supply_chain_lead"},
	}
	settingsVariants := []struct {
		name   string
		mutate func(*shared.AdminConsoleSettings)
	}{
		{name: "defaults"},
		{name: "admin_manage_users_disabled", mutate: func(settings *shared.AdminConsoleSettings) {
			settings.Permissions.Admin.ManageUsers = false
		}},
		{name: "auditor_manage_users_enabled_and_buyer_review_enabled", mutate: func(settings *shared.AdminConsoleSettings) {
			settings.Permissions.Auditor.ManageUsers = true
			settings.Permissions.Buyer.ReviewPurchaseInbound = true
			settings.Permissions.Seller.ExportReports = true
		}},
		{name: "owner_document_actions_disabled", mutate: func(settings *shared.AdminConsoleSettings) {
			settings.Permissions.Owner.ReviewDocuments = false
			settings.Permissions.Owner.CreatePurchaseInbound = false
			settings.Permissions.Owner.ManageSettlement = false
		}},
	}

	for _, variant := range settingsVariants {
		settings := shared.DefaultAdminConsoleSettings()
		if variant.mutate != nil {
			variant.mutate(&settings)
		}
		settings.UpdatedAt = time.Now().UTC()
		settings.UpdatedBy = variant.name
		if err := shared.SaveAdminConsoleSettings(ctx, q, settings); err != nil {
			t.Fatalf("save settings %s: %v", variant.name, err)
		}

		for _, role := range roles {
			for _, mapping := range PermissionMappings() {
				for _, allowedRoles := range allowedRoleSets {
					expectedAllowed, expectedReason := legacyAdminConsoleDecision(&settings, role, mapping.Capability, allowedRoles)

					resp, err := authz.Check(ctx, &authdomain.CheckRequest{
						Role:         role,
						Capability:   mapping.Capability,
						AllowedRoles: allowedRoles,
					})
					if err != nil {
						t.Fatalf("%s capability check role=%q capability=%s allowed=%v: %v", variant.name, role, mapping.Capability, allowedRoles, err)
					}
					assertDecision(t, variant.name, "capability", role, mapping.Capability, allowedRoles, expectedAllowed, expectedReason, resp)

					resp, err = authz.Check(ctx, &authdomain.CheckRequest{
						Role:         role,
						Resource:     mapping.Resource,
						Action:       mapping.Action,
						AllowedRoles: allowedRoles,
					})
					if err != nil {
						t.Fatalf("%s resource check role=%q %s/%s allowed=%v: %v", variant.name, role, mapping.Resource, mapping.Action, allowedRoles, err)
					}
					assertDecision(t, variant.name, "resource", role, mapping.Capability, allowedRoles, expectedAllowed, expectedReason, resp)
				}
			}
		}
	}
}

func TestSeedDefaultPoliciesIncludesStaticRules(t *testing.T) {
	ctx := context.Background()
	authz, err := NewService(nil)
	if err != nil {
		t.Fatalf("new authz: %v", err)
	}
	if err := SeedDefaultPolicies(ctx, authz); err != nil {
		t.Fatalf("seed policies: %v", err)
	}

	policies, err := authz.GetPermissionsForRole(ctx, "owner", "*")
	if err != nil {
		t.Fatalf("list owner policies: %v", err)
	}
	if !hasPolicy(policies, "owner", ResourcePurchaseInbound, ActionReview) {
		t.Fatalf("expected owner purchase inbound review policy")
	}

	storeClerkPolicies, err := authz.GetPermissionsForRole(ctx, "store_clerk", "*")
	if err != nil {
		t.Fatalf("list store clerk policies: %v", err)
	}
	if !hasPolicy(storeClerkPolicies, "store_clerk", ResourceAssetClaim, ActionCreate) {
		t.Fatalf("expected asset claim static role policy")
	}

	resp, err := authz.Check(ctx, &authdomain.CheckRequest{Role: "store_clerk", Resource: ResourceAssetClaim, Action: ActionCreate})
	if err != nil {
		t.Fatalf("check asset static policy: %v", err)
	}
	if resp == nil || !resp.Allowed {
		t.Fatalf("expected asset static policy allow, got %#v", resp)
	}
}

func legacyAdminConsoleDecision(settings *shared.AdminConsoleSettings, role, capability string, allowedRoles []string) (bool, string) {
	role = strings.TrimSpace(role)
	if role == "" {
		return false, authdomain.AuthorizationReasonRoleRequired
	}
	if len(allowedRoles) > 0 {
		matched := false
		for _, item := range allowedRoles {
			if strings.TrimSpace(item) == role {
				matched = true
				break
			}
		}
		if !matched {
			return false, authdomain.AuthorizationReasonForbidden
		}
	}
	if !shared.HasAdminConsolePermission(settings, role, capability) {
		return false, authdomain.AuthorizationReasonForbidden
	}
	return true, authdomain.AuthorizationReasonAllowed
}

func assertDecision(t *testing.T, variant, mode, role, capability string, allowedRoles []string, expectedAllowed bool, expectedReason string, resp *authdomain.CheckResponse) {
	t.Helper()
	if resp == nil {
		t.Fatalf("%s %s role=%q capability=%s allowed=%v: nil response", variant, mode, role, capability, allowedRoles)
	}
	if resp.Allowed != expectedAllowed || resp.Reason != expectedReason {
		t.Fatalf("%s %s role=%q capability=%s allowed=%v: expected allowed=%v reason=%s, got allowed=%v reason=%s", variant, mode, role, capability, allowedRoles, expectedAllowed, expectedReason, resp.Allowed, resp.Reason)
	}
}

func hasPolicy(policies []*authdomain.PolicyRule, role, resource string, action authdomain.Action) bool {
	for _, policy := range policies {
		if policy == nil {
			continue
		}
		if policy.Subject == role && policy.Resource == resource && policy.Action == action && policy.Effect == authdomain.EffectAllow {
			return true
		}
	}
	return false
}

func openAuthorizationTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := sqlite.OpenDB("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqlite.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	return db
}
