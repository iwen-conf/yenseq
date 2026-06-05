package middlewares

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

type stubAuthorizationContract struct {
	checks int
	req    *authdomain.CheckRequest
	resp   *authdomain.CheckResponse
}

func (s *stubAuthorizationContract) Check(_ context.Context, req *authdomain.CheckRequest) (*authdomain.CheckResponse, error) {
	s.checks++
	s.req = req
	return s.resp, nil
}

func (s *stubAuthorizationContract) BatchCheck(ctx context.Context, req *authdomain.BatchCheckRequest) (*authdomain.BatchCheckResponse, error) {
	resp := &authdomain.BatchCheckResponse{Results: map[string]*authdomain.CheckResponse{}}
	if req == nil {
		return resp, nil
	}
	for i, item := range req.Requests {
		result, err := s.Check(ctx, item)
		if err != nil {
			return nil, err
		}
		resp.Results[string(rune(i))] = result
	}
	return resp, nil
}

func (s *stubAuthorizationContract) CheckPublicAccess(context.Context, string, string) (bool, error) {
	return false, nil
}

func (s *stubAuthorizationContract) AssignRoleToUser(context.Context, *authdomain.AssignRoleRequest) error {
	return nil
}
func (s *stubAuthorizationContract) RemoveRoleFromUser(context.Context, *authdomain.RemoveRoleRequest) error {
	return nil
}
func (s *stubAuthorizationContract) GrantPermission(context.Context, *authdomain.GrantPermissionRequest) error {
	return nil
}
func (s *stubAuthorizationContract) RevokePermission(context.Context, *authdomain.RevokePermissionRequest) error {
	return nil
}
func (s *stubAuthorizationContract) BatchGrantPermissions(context.Context, *authdomain.BatchGrantPermissionRequest) error {
	return nil
}
func (s *stubAuthorizationContract) BatchRevokePermissions(context.Context, *authdomain.BatchRevokePermissionRequest) error {
	return nil
}
func (s *stubAuthorizationContract) BatchAssignRoles(context.Context, *authdomain.BatchAssignRoleRequest) error {
	return nil
}
func (s *stubAuthorizationContract) BatchRemoveRoles(context.Context, *authdomain.BatchRemoveRoleRequest) error {
	return nil
}
func (s *stubAuthorizationContract) RemoveFilteredPolicies(context.Context, *authdomain.PolicyRule) error {
	return nil
}
func (s *stubAuthorizationContract) RemoveFilteredGroupingPolicies(context.Context, *authdomain.GroupingPolicy) error {
	return nil
}
func (s *stubAuthorizationContract) GetUserRoles(context.Context, string, string) ([]string, error) {
	return nil, nil
}
func (s *stubAuthorizationContract) GetRoleUsers(context.Context, string, string) ([]string, error) {
	return nil, nil
}
func (s *stubAuthorizationContract) GetPermissionsForUser(context.Context, string, string) ([]*authdomain.PolicyRule, error) {
	return nil, nil
}
func (s *stubAuthorizationContract) GetPermissionsForRole(context.Context, string, string) ([]*authdomain.PolicyRule, error) {
	return nil, nil
}

func TestRequireConsolePermissionDelegatesToAuthorizationContext(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	authz := &stubAuthorizationContract{
		resp: &authdomain.CheckResponse{Allowed: true, Reason: authdomain.AuthorizationReasonAllowed},
	}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(ContextUserIDKey, "u_admin")
		c.Next()
	})
	router.Use(LoadCurrentUser(&stubUserRepo{user: &entities.User{ID: "u_admin", Status: "active", Role: "admin"}}))
	router.Use(AuthorizationContext(authz))
	router.Use(RequireConsolePermission(nil, shared.PermissionManageUsers, "owner", "admin"))
	router.GET("/protected", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", recorder.Code)
	}
	if authz.checks != 1 {
		t.Fatalf("expected one authorization check, got %d", authz.checks)
	}
	if authz.req == nil || authz.req.Role != "admin" || authz.req.Capability != shared.PermissionManageUsers {
		t.Fatalf("unexpected authorization request: %#v", authz.req)
	}
}
