package auth

import (
	"context"
	"strings"
)

const (
	AuthorizationReasonAllowed      = "ALLOWED"
	AuthorizationReasonRoleRequired = "ROLE_REQUIRED"
	AuthorizationReasonForbidden    = "FORBIDDEN"
)

type Action string
type Effect string

const (
	ActionAny    Action = "*"
	ActionCreate Action = "create"
	ActionRead   Action = "read"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
	ActionList   Action = "list"
)

const (
	EffectAllow Effect = "allow"
	EffectDeny  Effect = "deny"
)

type SubjectAttrs struct {
	UserID string
	Role   string
}

type ResourceAttrs struct {
	ResourceID   string
	ResourceType string
	Status       string
	OrgNodeID    string
}

type EnvAttrs struct {
	RequestID string
	Reason    string
}

type CheckRequest struct {
	Subject   string
	Role      string
	OrgNodeID string
	Resource  string
	Action    Action

	Capability   string
	AllowedRoles []string

	SubjectAttrs  *SubjectAttrs
	ResourceAttrs *ResourceAttrs
	EnvAttrs      *EnvAttrs
}

type CheckResponse struct {
	Allowed      bool
	Reason       string
	MatchedRule  string
	RequireAudit bool
	AuditLevel   string
}

type BatchCheckRequest struct {
	Requests []*CheckRequest
}

type BatchCheckResponse struct {
	Results map[string]*CheckResponse
}

type PolicyRule struct {
	Subject   string
	OrgNodeID string
	Resource  string
	Action    Action
	Condition string
	Effect    Effect
}

type GroupingPolicy struct {
	UserID    string
	RoleName  string
	OrgNodeID string
}

type AssignRoleRequest struct {
	UserID    string
	RoleName  string
	OrgNodeID string
}

type RemoveRoleRequest struct {
	UserID    string
	RoleName  string
	OrgNodeID string
}

type GrantPermissionRequest struct {
	Subject   string
	OrgNodeID string
	Resource  string
	Action    Action
	Condition string
	Effect    Effect
}

type RevokePermissionRequest struct {
	Subject   string
	OrgNodeID string
	Resource  string
	Action    Action
	Condition string
	Effect    Effect
}

type BatchAssignRoleRequest struct{ Requests []*AssignRoleRequest }
type BatchRemoveRoleRequest struct{ Requests []*RemoveRoleRequest }
type BatchGrantPermissionRequest struct{ Requests []*GrantPermissionRequest }
type BatchRevokePermissionRequest struct{ Requests []*RevokePermissionRequest }

type Checker interface {
	Check(ctx context.Context, req *CheckRequest) (*CheckResponse, error)
	BatchCheck(ctx context.Context, req *BatchCheckRequest) (*BatchCheckResponse, error)
	CheckPublicAccess(ctx context.Context, resource, action string) (bool, error)
}

type PolicyManager interface {
	AssignRoleToUser(ctx context.Context, req *AssignRoleRequest) error
	RemoveRoleFromUser(ctx context.Context, req *RemoveRoleRequest) error
	GrantPermission(ctx context.Context, req *GrantPermissionRequest) error
	RevokePermission(ctx context.Context, req *RevokePermissionRequest) error
	BatchGrantPermissions(ctx context.Context, req *BatchGrantPermissionRequest) error
	BatchRevokePermissions(ctx context.Context, req *BatchRevokePermissionRequest) error
	BatchAssignRoles(ctx context.Context, req *BatchAssignRoleRequest) error
	BatchRemoveRoles(ctx context.Context, req *BatchRemoveRoleRequest) error
	RemoveFilteredPolicies(ctx context.Context, filter *PolicyRule) error
	RemoveFilteredGroupingPolicies(ctx context.Context, filter *GroupingPolicy) error
}

type Querier interface {
	GetUserRoles(ctx context.Context, userID, orgNodeID string) ([]string, error)
	GetRoleUsers(ctx context.Context, roleName, orgNodeID string) ([]string, error)
	GetPermissionsForUser(ctx context.Context, userID, orgNodeID string) ([]*PolicyRule, error)
	GetPermissionsForRole(ctx context.Context, roleName, orgNodeID string) ([]*PolicyRule, error)
}

type Contract interface {
	Checker
	PolicyManager
	Querier
}

type authorizationContextKey struct{}

func WithAuthorization(ctx context.Context, contract Contract) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if contract == nil {
		return ctx
	}
	return context.WithValue(ctx, authorizationContextKey{}, contract)
}

func AuthorizationFromContext(ctx context.Context) Contract {
	if ctx == nil {
		return nil
	}
	contract, _ := ctx.Value(authorizationContextKey{}).(Contract)
	return contract
}

func ActionFromHTTPMethod(method string) Action {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case "POST":
		return ActionCreate
	case "PUT", "PATCH":
		return ActionUpdate
	case "DELETE":
		return ActionDelete
	default:
		return ActionRead
	}
}
