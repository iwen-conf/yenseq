package controllers

import (
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	useradminUC "cloudpsi-backend/internal/usecase/useradmin"
	"github.com/gin-gonic/gin"
)

type currentUserScopeStoreItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (c *Controllers) GetCurrentUser(ctx *gin.Context) {
	userID := strings.TrimSpace(ctx.GetString("user_id"))
	if userID == "" {
		responses.Unauthorized(ctx, "MISSING_TOKEN", "未提供访问令牌")
		return
	}
	user, err := c.repos.Users.GetByID(ctx, userID)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if user == nil {
		responses.NotFound(ctx, "NOT_FOUND", "用户不存在")
		return
	}
	responses.Success(ctx, user)
}

func (c *Controllers) GetCurrentUserScope(ctx *gin.Context) {
	type payload struct {
		Mode       string                      `json:"mode"`
		BaseRole   string                      `json:"base_role"`
		StoreIDs   []string                    `json:"store_ids"`
		OrgNodeIDs []string                    `json:"org_node_ids"`
		Stores     []currentUserScopeStoreItem `json:"stores"`
	}

	scope := actorScopeFromGin(ctx)
	if scope == nil {
		responses.Success(ctx, payload{
			Mode:       string(authdomain.ScopeModeOrg),
			StoreIDs:   []string{},
			OrgNodeIDs: []string{},
			Stores:     []currentUserScopeStoreItem{},
		})
		return
	}
	if c.repos.Stores == nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}

	var (
		stores []currentUserScopeStoreItem
		err    error
	)
	switch scope.Mode {
	case authdomain.ScopeModeGlobal:
		stores, err = c.listAllStores(ctx)
	default:
		stores, err = c.listScopedStores(ctx, scope.StoreIDs)
	}
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}

	responses.Success(ctx, payload{
		Mode:       string(scope.Mode),
		BaseRole:   strings.TrimSpace(scope.BaseRole),
		StoreIDs:   append([]string(nil), scope.StoreIDs...),
		OrgNodeIDs: append([]string(nil), scope.OrgNodeIDs...),
		Stores:     stores,
	})
}

func (c *Controllers) listAllStores(ctx *gin.Context) ([]currentUserScopeStoreItem, error) {
	items, err := c.repos.Stores.List(ctx)
	if err != nil {
		return nil, err
	}
	return buildCurrentUserScopeStores(items), nil
}

func (c *Controllers) listScopedStores(ctx *gin.Context, ids []string) ([]currentUserScopeStoreItem, error) {
	items, err := c.repos.Stores.ListByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	return buildCurrentUserScopeStores(items), nil
}

func buildCurrentUserScopeStores(items []entities.Store) []currentUserScopeStoreItem {
	stores := make([]currentUserScopeStoreItem, 0, len(items))
	for _, item := range items {
		name := strings.TrimSpace(item.Contact)
		if name == "" {
			name = item.ID
		}
		stores = append(stores, currentUserScopeStoreItem{
			ID:   item.ID,
			Name: name,
		})
	}
	return stores
}

func (c *Controllers) ListUsers(ctx *gin.Context) {
	items, err := c.userAdminService.ListUsers(ctx, ctx.GetString("user_role"), parsePositiveInt(ctx.Query("limit"), 100, 500), strings.TrimSpace(ctx.Query("keyword")))
	if err != nil {
		switch err.Error() {
		case "FORBIDDEN", "ROLE_REQUIRED":
			responses.Forbidden(ctx, err.Error(), "当前账号没有执行该操作的权限")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) CreateUser(ctx *gin.Context) {
	type body struct {
		Email    string `json:"email"`
		Nickname string `json:"nickname"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	user, err := c.userAdminService.CreateUser(ctx, ctx.GetString("user_id"), ctx.GetString("user_role"), useradminUC.CreateUserParams{
		Email:    b.Email,
		Nickname: b.Nickname,
		Password: b.Password,
		Role:     b.Role,
	})
	if err != nil {
		switch err.Error() {
		case "EMAIL_REQUIRED", "PASSWORD_REQUIRED", "ROLE_REQUIRED", "INVALID_EMAIL", "INVALID_PASSWORD", "INVALID_ROLE":
			responses.BadRequest(ctx, err.Error(), "成员参数不合法")
		case "EMAIL_EXISTS":
			responses.Conflict(ctx, "EMAIL_EXISTS", "这个邮箱已经存在，不能重复创建")
		case "OWNER_ASSIGNMENT_FORBIDDEN", "FORBIDDEN":
			responses.Forbidden(ctx, err.Error(), "当前账号没有创建 owner 的权限")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	c.publishLiveSync(scopeTeam, scopeAudit)
	responses.SuccessCreated(ctx, user)
}

func (c *Controllers) UpdateUserRole(ctx *gin.Context) {
	type body struct {
		Role string `json:"role"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	user, err := c.userAdminService.UpdateUserRole(
		ctx,
		ctx.GetString("user_id"),
		ctx.GetString("user_role"),
		ctx.Param("id"),
		b.Role,
	)
	if err != nil {
		switch err.Error() {
		case "TARGET_REQUIRED", "ROLE_REQUIRED", "INVALID_ROLE":
			responses.BadRequest(ctx, err.Error(), "角色参数不合法")
		case "NOT_FOUND":
			responses.NotFound(ctx, "NOT_FOUND", "用户不存在")
		case "SELF_ROLE_CHANGE_FORBIDDEN", "OWNER_ASSIGNMENT_FORBIDDEN", "FORBIDDEN":
			responses.Forbidden(ctx, err.Error(), "当前账号没有执行该角色变更的权限")
		case "LAST_OWNER":
			responses.Conflict(ctx, "LAST_OWNER", "系统至少需要保留一个 owner 账号")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	c.publishLiveSync(scopeTeam, scopeAudit)
	responses.Success(ctx, user)
}

func (c *Controllers) UpdateUserStatus(ctx *gin.Context) {
	type body struct {
		Status string `json:"status"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	user, err := c.userAdminService.UpdateUserStatus(
		ctx,
		ctx.GetString("user_id"),
		ctx.GetString("user_role"),
		ctx.Param("id"),
		b.Status,
	)
	if err != nil {
		switch err.Error() {
		case "TARGET_REQUIRED", "STATUS_REQUIRED", "INVALID_STATUS":
			responses.BadRequest(ctx, err.Error(), "状态参数不合法")
		case "NOT_FOUND":
			responses.NotFound(ctx, "NOT_FOUND", "用户不存在")
		case "SELF_STATUS_CHANGE_FORBIDDEN", "OWNER_STATUS_CHANGE_FORBIDDEN", "FORBIDDEN":
			responses.Forbidden(ctx, err.Error(), "当前账号没有执行该状态变更的权限")
		case "LAST_ACTIVE_OWNER":
			responses.Conflict(ctx, "LAST_ACTIVE_OWNER", "系统至少需要保留一个启用中的 owner 账号")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	c.publishLiveSync(scopeTeam, scopeAudit)
	responses.Success(ctx, user)
}

func (c *Controllers) ResetUserPassword(ctx *gin.Context) {
	type body struct {
		Password string `json:"password"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	user, err := c.userAdminService.ResetUserPassword(
		ctx,
		ctx.GetString("user_id"),
		ctx.GetString("user_role"),
		ctx.Param("id"),
		b.Password,
	)
	if err != nil {
		switch err.Error() {
		case "TARGET_REQUIRED", "PASSWORD_REQUIRED", "INVALID_PASSWORD":
			responses.BadRequest(ctx, err.Error(), "密码参数不合法")
		case "NOT_FOUND":
			responses.NotFound(ctx, "NOT_FOUND", "用户不存在")
		case "OWNER_PASSWORD_RESET_FORBIDDEN", "FORBIDDEN":
			responses.Forbidden(ctx, err.Error(), "当前账号没有重置 owner 密码的权限")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	c.publishLiveSync(scopeTeam, scopeAudit)
	responses.Success(ctx, user)
}
