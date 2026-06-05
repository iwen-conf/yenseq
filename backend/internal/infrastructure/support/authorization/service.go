package authorization

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/repositories"
	casbinengine "cloudpsi-backend/internal/infrastructure/support/authorization/casbin"
	"cloudpsi-backend/internal/usecase/shared"
)

var ErrDynamicPolicyUnsupported = errors.New("dynamic authorization policies are not supported in static cloudpsi mode")

type Service struct {
	q      repositories.Querier
	engine Engine
}

func NewService(q repositories.Querier) (authdomain.Contract, error) {
	engine, err := casbinengine.NewEngine()
	if err != nil {
		return nil, err
	}
	return NewServiceWithEngine(q, engine), nil
}

func NewServiceWithEngine(q repositories.Querier, engine Engine) authdomain.Contract {
	return &Service{q: q, engine: engine}
}

func SeedDefaultPolicies(ctx context.Context, contract authdomain.Contract) error {
	if contract == nil {
		return nil
	}
	return contract.BatchGrantPermissions(ctx, &authdomain.BatchGrantPermissionRequest{Requests: grantRequests(DefaultStaticPolicyRules())})
}

func (s *Service) Check(ctx context.Context, req *authdomain.CheckRequest) (*authdomain.CheckResponse, error) {
	if req == nil {
		return denied(authdomain.AuthorizationReasonForbidden), nil
	}

	role := firstNonEmpty(req.Role, req.Subject)
	if req.SubjectAttrs != nil {
		role = firstNonEmpty(role, req.SubjectAttrs.Role)
	}
	if role == "" {
		return denied(authdomain.AuthorizationReasonRoleRequired), nil
	}
	if !roleAllowed(role, req.AllowedRoles) {
		return denied(authdomain.AuthorizationReasonForbidden), nil
	}

	capability := strings.TrimSpace(req.Capability)
	resource := strings.TrimSpace(req.Resource)
	action := normalizeAction(req.Action)
	if capability == "" {
		if mapped, ok := CapabilityFor(resource, action); ok {
			capability = mapped
		}
	}
	if resource == "" || action == "" {
		if mappedResource, mappedAction, ok := ResourceActionForCapability(capability); ok {
			resource = mappedResource
			action = mappedAction
		}
	}

	if capability != "" {
		q := repositories.QuerierFromContext(ctx, s.q)
		settings, err := shared.LoadAdminConsoleSettings(ctx, q)
		if err != nil {
			return nil, err
		}
		if !shared.HasAdminConsolePermission(settings, role, capability) {
			return denied(authdomain.AuthorizationReasonForbidden), nil
		}
		return allowed(), nil
	}

	if resource != "" && action != "" && s.engine != nil {
		ok, err := s.engine.Enforce(role, firstNonEmpty(req.OrgNodeID, "*"), resource, string(action))
		if err != nil {
			return nil, err
		}
		if ok {
			return &authdomain.CheckResponse{
				Allowed:     true,
				Reason:      authdomain.AuthorizationReasonAllowed,
				MatchedRule: fmt.Sprintf("%s:%s:%s", role, resource, action),
			}, nil
		}
	}
	return denied(authdomain.AuthorizationReasonForbidden), nil
}

func (s *Service) BatchCheck(ctx context.Context, req *authdomain.BatchCheckRequest) (*authdomain.BatchCheckResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("batch authorization request is required")
	}
	resp := &authdomain.BatchCheckResponse{Results: make(map[string]*authdomain.CheckResponse, len(req.Requests))}
	var mu sync.Mutex
	var firstErr error
	for i, item := range req.Requests {
		result, err := s.Check(ctx, item)
		mu.Lock()
		if err != nil && firstErr == nil {
			firstErr = err
		}
		resp.Results[batchKey(i, item)] = result
		mu.Unlock()
	}
	if firstErr != nil {
		return nil, firstErr
	}
	return resp, nil
}

func (s *Service) CheckPublicAccess(ctx context.Context, resource, action string) (bool, error) {
	resp, err := s.Check(ctx, &authdomain.CheckRequest{
		Role:     "*",
		Resource: resource,
		Action:   authdomain.Action(action),
	})
	if err != nil {
		return false, err
	}
	return resp != nil && resp.Allowed, nil
}

func (s *Service) AssignRoleToUser(context.Context, *authdomain.AssignRoleRequest) error {
	return ErrDynamicPolicyUnsupported
}

func (s *Service) RemoveRoleFromUser(context.Context, *authdomain.RemoveRoleRequest) error {
	return ErrDynamicPolicyUnsupported
}

func (s *Service) GrantPermission(ctx context.Context, req *authdomain.GrantPermissionRequest) error {
	if req == nil {
		return nil
	}
	return s.addPolicy(ctx, &authdomain.PolicyRule{
		Subject:   req.Subject,
		OrgNodeID: req.OrgNodeID,
		Resource:  req.Resource,
		Action:    req.Action,
		Condition: req.Condition,
		Effect:    req.Effect,
	})
}

func (s *Service) RevokePermission(ctx context.Context, req *authdomain.RevokePermissionRequest) error {
	if req == nil {
		return nil
	}
	return s.removePolicy(ctx, &authdomain.PolicyRule{
		Subject:   req.Subject,
		OrgNodeID: req.OrgNodeID,
		Resource:  req.Resource,
		Action:    req.Action,
		Condition: req.Condition,
		Effect:    req.Effect,
	})
}

func (s *Service) BatchGrantPermissions(ctx context.Context, req *authdomain.BatchGrantPermissionRequest) error {
	if req == nil {
		return nil
	}
	for _, item := range req.Requests {
		if err := s.GrantPermission(ctx, item); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) BatchRevokePermissions(ctx context.Context, req *authdomain.BatchRevokePermissionRequest) error {
	if req == nil {
		return nil
	}
	for _, item := range req.Requests {
		if err := s.RevokePermission(ctx, item); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) BatchAssignRoles(context.Context, *authdomain.BatchAssignRoleRequest) error {
	return ErrDynamicPolicyUnsupported
}

func (s *Service) BatchRemoveRoles(context.Context, *authdomain.BatchRemoveRoleRequest) error {
	return ErrDynamicPolicyUnsupported
}

func (s *Service) RemoveFilteredPolicies(context.Context, *authdomain.PolicyRule) error {
	return ErrDynamicPolicyUnsupported
}

func (s *Service) RemoveFilteredGroupingPolicies(context.Context, *authdomain.GroupingPolicy) error {
	return ErrDynamicPolicyUnsupported
}

func (s *Service) GetUserRoles(context.Context, string, string) ([]string, error) {
	return nil, ErrDynamicPolicyUnsupported
}

func (s *Service) GetRoleUsers(context.Context, string, string) ([]string, error) {
	return nil, ErrDynamicPolicyUnsupported
}

func (s *Service) GetPermissionsForUser(context.Context, string, string) ([]*authdomain.PolicyRule, error) {
	return nil, ErrDynamicPolicyUnsupported
}

func (s *Service) GetPermissionsForRole(_ context.Context, roleName, orgNodeID string) ([]*authdomain.PolicyRule, error) {
	if s == nil || s.engine == nil {
		return nil, nil
	}
	raw := s.engine.Policies()
	rules := make([]*authdomain.PolicyRule, 0, len(raw))
	for _, item := range raw {
		rule := policyRuleFromCasbin(item)
		if rule == nil {
			continue
		}
		if policyFieldMatches(roleName, rule.Subject) && policyFieldMatches(orgNodeID, rule.OrgNodeID) {
			rules = append(rules, rule)
		}
	}
	return rules, nil
}

func (s *Service) addPolicy(_ context.Context, rule *authdomain.PolicyRule) error {
	if rule == nil || s.engine == nil {
		return nil
	}
	return s.engine.AddPolicy(rule.Subject, rule.OrgNodeID, rule.Resource, string(rule.Action), string(rule.Effect))
}

func (s *Service) removePolicy(_ context.Context, rule *authdomain.PolicyRule) error {
	if rule == nil || s.engine == nil {
		return nil
	}
	return s.engine.RemovePolicy(rule.Subject, rule.OrgNodeID, rule.Resource, string(rule.Action), string(rule.Effect))
}

func grantRequests(rules []*authdomain.PolicyRule) []*authdomain.GrantPermissionRequest {
	requests := make([]*authdomain.GrantPermissionRequest, 0, len(rules))
	for _, rule := range rules {
		if rule == nil {
			continue
		}
		requests = append(requests, &authdomain.GrantPermissionRequest{
			Subject:   rule.Subject,
			OrgNodeID: rule.OrgNodeID,
			Resource:  rule.Resource,
			Action:    rule.Action,
			Condition: rule.Condition,
			Effect:    rule.Effect,
		})
	}
	return requests
}

func policyRuleFromCasbin(item []string) *authdomain.PolicyRule {
	if len(item) < 5 {
		return nil
	}
	return &authdomain.PolicyRule{
		Subject:   item[0],
		OrgNodeID: item[1],
		Resource:  item[2],
		Action:    authdomain.Action(item[3]),
		Effect:    authdomain.Effect(item[4]),
	}
}

func allowed() *authdomain.CheckResponse {
	return &authdomain.CheckResponse{Allowed: true, Reason: authdomain.AuthorizationReasonAllowed}
}

func denied(reason string) *authdomain.CheckResponse {
	if strings.TrimSpace(reason) == "" {
		reason = authdomain.AuthorizationReasonForbidden
	}
	return &authdomain.CheckResponse{Allowed: false, Reason: reason}
}

func roleAllowed(role string, allowedRoles []string) bool {
	if len(allowedRoles) == 0 {
		return true
	}
	for _, item := range allowedRoles {
		if strings.TrimSpace(item) == role {
			return true
		}
	}
	return false
}

func batchKey(index int, req *authdomain.CheckRequest) string {
	if req == nil {
		return fmt.Sprintf("%d", index)
	}
	return fmt.Sprintf("%d:%s:%s:%s:%s", index, firstNonEmpty(req.Role, req.Subject), req.OrgNodeID, req.Resource, req.Action)
}

func normalizeAction(action authdomain.Action) authdomain.Action {
	return authdomain.Action(strings.TrimSpace(string(action)))
}

func firstNonEmpty(items ...string) string {
	for _, item := range items {
		if v := strings.TrimSpace(item); v != "" {
			return v
		}
	}
	return ""
}

func policyFieldMatches(filter string, value string) bool {
	filter = strings.TrimSpace(filter)
	return filter == "" || filter == strings.TrimSpace(value)
}
