package auth

type ScopeMode string

const (
	ScopeModeGlobal ScopeMode = "global"
	ScopeModeOrg    ScopeMode = "org"

	CtxKeyActorScope = "actor.scope"
)

type ActorScope struct {
	UserID         string
	BaseRole       string
	AvailableRoles []string
	Mode           ScopeMode
	OrgNodeIDs     []string
	StoreIDs       []string
	WarehouseIDs   []string
}
