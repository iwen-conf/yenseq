package controllers

import (
	"strings"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	useradminService "cloudpsi-backend/internal/usecase/useradmin"
	"github.com/gin-gonic/gin"
)

func (c *Controllers) GetCurrentUser(ctx *gin.Context) {
	userID := strings.TrimSpace(currentUserID(ctx))
	if userID == "" {
		responses.Unauthorized(ctx, "MISSING_TOKEN", "未提供访问令牌")
		return
	}
	service, err := c.userAdminServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	user, err := service.GetCurrentUser(ctx.Request.Context(), userID)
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
	service, err := c.userAdminServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	scope, err := service.GetCurrentUserScope(ctx.Request.Context(), actorScopeFromGin(ctx))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, scope)
}

func (c *Controllers) ListUsers(ctx *gin.Context) {
	service, err := c.userAdminServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	items, err := service.ListUsers(ctx, currentUserRole(ctx), parsePositiveInt(ctx.Query("limit"), 100, 500), strings.TrimSpace(ctx.Query("keyword")))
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
	service, err := c.userAdminServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	user, err := service.CreateUser(ctx, currentUserID(ctx), currentUserRole(ctx), useradminService.CreateUserParams{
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
	service, err := c.userAdminServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	user, err := service.UpdateUserRole(
		ctx,
		currentUserID(ctx),
		currentUserRole(ctx),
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
	service, err := c.userAdminServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	user, err := service.UpdateUserStatus(
		ctx,
		currentUserID(ctx),
		currentUserRole(ctx),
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
	service, err := c.userAdminServiceOrError()
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	user, err := service.ResetUserPassword(
		ctx,
		currentUserID(ctx),
		currentUserRole(ctx),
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
