package authorization

import (
	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/usecase/shared"
)

func StaticPolicyRules() []*authdomain.PolicyRule {
	defaults := shared.DefaultAdminConsoleSettings()
	roles := []string{"owner", "admin", "buyer", "seller", "warehouse_clerk", "auditor", "supply_chain_lead", "store_manager", "store_clerk"}
	mappings := PermissionMappings()
	rules := make([]*authdomain.PolicyRule, 0, len(roles)*len(mappings))
	for _, role := range roles {
		for _, mapping := range mappings {
			if !shared.HasAdminConsolePermission(&defaults, role, mapping.Capability) {
				continue
			}
			rules = append(rules, &authdomain.PolicyRule{
				Subject:   role,
				OrgNodeID: "*",
				Resource:  mapping.Resource,
				Action:    mapping.Action,
				Effect:    authdomain.EffectAllow,
			})
		}
	}
	return rules
}

func AssetStaticPolicyRules() []*authdomain.PolicyRule {
	return []*authdomain.PolicyRule{
		{Subject: "owner", OrgNodeID: "*", Resource: ResourceAssetCategory, Action: ActionManage, Effect: authdomain.EffectAllow},
		{Subject: "admin", OrgNodeID: "*", Resource: ResourceAssetCategory, Action: ActionManage, Effect: authdomain.EffectAllow},
		{Subject: "supply_chain_lead", OrgNodeID: "*", Resource: ResourceAssetCategory, Action: ActionManage, Effect: authdomain.EffectAllow},
		{Subject: "owner", OrgNodeID: "*", Resource: ResourceAsset, Action: ActionManage, Effect: authdomain.EffectAllow},
		{Subject: "admin", OrgNodeID: "*", Resource: ResourceAsset, Action: ActionManage, Effect: authdomain.EffectAllow},
		{Subject: "supply_chain_lead", OrgNodeID: "*", Resource: ResourceAsset, Action: ActionManage, Effect: authdomain.EffectAllow},
		{Subject: "owner", OrgNodeID: "*", Resource: ResourceAssetClaim, Action: ActionCreate, Effect: authdomain.EffectAllow},
		{Subject: "admin", OrgNodeID: "*", Resource: ResourceAssetClaim, Action: ActionCreate, Effect: authdomain.EffectAllow},
		{Subject: "supply_chain_lead", OrgNodeID: "*", Resource: ResourceAssetClaim, Action: ActionCreate, Effect: authdomain.EffectAllow},
		{Subject: "store_manager", OrgNodeID: "*", Resource: ResourceAssetClaim, Action: ActionCreate, Effect: authdomain.EffectAllow},
		{Subject: "store_clerk", OrgNodeID: "*", Resource: ResourceAssetClaim, Action: ActionCreate, Effect: authdomain.EffectAllow},
		{Subject: "owner", OrgNodeID: "*", Resource: ResourceAssetRepair, Action: ActionCreate, Effect: authdomain.EffectAllow},
		{Subject: "admin", OrgNodeID: "*", Resource: ResourceAssetRepair, Action: ActionCreate, Effect: authdomain.EffectAllow},
		{Subject: "supply_chain_lead", OrgNodeID: "*", Resource: ResourceAssetRepair, Action: ActionCreate, Effect: authdomain.EffectAllow},
		{Subject: "store_manager", OrgNodeID: "*", Resource: ResourceAssetRepair, Action: ActionCreate, Effect: authdomain.EffectAllow},
		{Subject: "store_clerk", OrgNodeID: "*", Resource: ResourceAssetRepair, Action: ActionCreate, Effect: authdomain.EffectAllow},
		{Subject: "owner", OrgNodeID: "*", Resource: ResourceAssetScrap, Action: ActionCreate, Effect: authdomain.EffectAllow},
		{Subject: "admin", OrgNodeID: "*", Resource: ResourceAssetScrap, Action: ActionCreate, Effect: authdomain.EffectAllow},
		{Subject: "supply_chain_lead", OrgNodeID: "*", Resource: ResourceAssetScrap, Action: ActionCreate, Effect: authdomain.EffectAllow},
		{Subject: "store_manager", OrgNodeID: "*", Resource: ResourceAssetScrap, Action: ActionCreate, Effect: authdomain.EffectAllow},
	}
}

func DefaultStaticPolicyRules() []*authdomain.PolicyRule {
	rules := StaticPolicyRules()
	rules = append(rules, AssetStaticPolicyRules()...)
	return rules
}
