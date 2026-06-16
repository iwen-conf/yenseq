package controllers

import (
	"time"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	authService "cloudpsi-backend/internal/usecase/auth"
	"github.com/gin-gonic/gin"
)

func (c *Controllers) Register(ctx *gin.Context) {
	var p authService.RegisterParams
	if err := ctx.ShouldBindJSON(&p); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	res, err := c.authService.Register(ctx, p)
	if err != nil {
		switch err.Error() {
		case "INVALID_REQUEST_BODY":
			responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "提交内容不完整，请检查后重试")
		case "INVALID_EMAIL":
			responses.BadRequest(ctx, "INVALID_EMAIL", "请输入有效的邮箱地址")
		case "INVALID_PASSWORD":
			responses.BadRequest(ctx, "INVALID_PASSWORD", "密码至少需要 8 位字符")
		case "EMAIL_EXISTS":
			responses.Conflict(ctx, "EMAIL_EXISTS", "这个邮箱已经注册过，可以直接登录")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	responses.Success(ctx, gin.H{
		"access_token":          res.AccessToken,
		"refresh_token":         res.RefreshToken,
		"access_token_expires":  res.AccessTokenExpires,
		"refresh_token_expires": res.RefreshTokenExpires,
		"user":                  res.User,
	})
}

func (c *Controllers) Login(ctx *gin.Context) {
	var p authService.LoginParams
	if err := ctx.ShouldBindJSON(&p); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	res, err := c.authService.Login(ctx, p)
	if err != nil {
		switch err.Error() {
		case "INVALID_REQUEST_BODY":
			responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "提交内容不完整，请检查后重试")
		case "ACCOUNT_INACTIVE":
			responses.Forbidden(ctx, "ACCOUNT_INACTIVE", "当前账号已停用")
		case "INVALID_CREDENTIALS":
			responses.Unauthorized(ctx, "INVALID_CREDENTIALS", "邮箱或密码不对，请重新输入")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	responses.Success(ctx, gin.H{
		"access_token":          res.AccessToken,
		"refresh_token":         res.RefreshToken,
		"access_token_expires":  res.AccessTokenExpires,
		"refresh_token_expires": res.RefreshTokenExpires,
		"user":                  res.User,
	})
}

func (c *Controllers) WechatLogin(ctx *gin.Context) {
	var p authService.WechatLoginParams
	if err := ctx.ShouldBindJSON(&p); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	res, err := c.authService.LoginWithWechatCode(ctx.Request.Context(), p)
	if err != nil {
		switch err.Error() {
		case "INVALID_REQUEST_BODY":
			responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "提交内容不完整，请检查后重试")
		case "WECHAT_LOGIN_DISABLED":
			responses.Unauthorized(ctx, "WECHAT_LOGIN_DISABLED", "当前环境未启用微信登录")
		case "WECHAT_ACCOUNT_UNBOUND":
			responses.Unauthorized(ctx, "WECHAT_ACCOUNT_UNBOUND", "请先使用官方账号登录并绑定微信")
		case "ACCOUNT_INACTIVE":
			responses.Forbidden(ctx, "ACCOUNT_INACTIVE", "当前账号已停用")
		case "INVALID_WECHAT_SESSION":
			responses.Unauthorized(ctx, "INVALID_WECHAT_SESSION", "微信登录信息无效，请重新授权")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "暂时无法完成微信登录，请稍后重试")
		}
		return
	}
	responses.Success(ctx, gin.H{
		"access_token":          res.AccessToken,
		"refresh_token":         res.RefreshToken,
		"access_token_expires":  res.AccessTokenExpires,
		"refresh_token_expires": res.RefreshTokenExpires,
		"user":                  res.User,
	})
}

func (c *Controllers) BindWechat(ctx *gin.Context) {
	var p authService.WechatLoginParams
	if err := ctx.ShouldBindJSON(&p); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	res, err := c.authService.BindWechatCode(ctx.Request.Context(), currentUserID(ctx), p)
	if err != nil {
		switch err.Error() {
		case "INVALID_REQUEST_BODY", "INVALID_USER":
			responses.BadRequest(ctx, err.Error(), "提交内容不完整，请检查后重试")
		case "WECHAT_LOGIN_DISABLED":
			responses.Unauthorized(ctx, "WECHAT_LOGIN_DISABLED", "当前环境未启用微信登录")
		case "ACCOUNT_INACTIVE":
			responses.Forbidden(ctx, "ACCOUNT_INACTIVE", "当前账号已停用")
		case "INVALID_WECHAT_SESSION":
			responses.Unauthorized(ctx, "INVALID_WECHAT_SESSION", "微信登录信息无效，请重新授权")
		case "WECHAT_ALREADY_BOUND":
			responses.Conflict(ctx, "WECHAT_ALREADY_BOUND", "当前微信已绑定其他账号")
		case "WECHAT_ACCOUNT_HAS_BINDING":
			responses.Conflict(ctx, "WECHAT_ACCOUNT_HAS_BINDING", "当前账号已绑定其他微信")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "暂时无法完成微信绑定，请稍后重试")
		}
		return
	}
	responses.Success(ctx, gin.H{
		"access_token":          res.AccessToken,
		"refresh_token":         res.RefreshToken,
		"access_token_expires":  res.AccessTokenExpires,
		"refresh_token_expires": res.RefreshTokenExpires,
		"user":                  res.User,
	})
}

func (c *Controllers) Refresh(ctx *gin.Context) {
	type body struct {
		RefreshToken string `json:"refresh_token"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil || b.RefreshToken == "" {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "提交内容不完整，请检查后重试")
		return
	}
	if c.tokenManager == nil {
		responses.InternalServerError(ctx, "TOKEN_DISABLED", "当前环境暂时不支持续登，请重新登录")
		return
	}
	claims, err := c.tokenManager.ParseRefreshToken(b.RefreshToken)
	if err != nil || claims == nil || claims.Subject == "" {
		responses.Unauthorized(ctx, "INVALID_TOKEN", "登录信息已失效，请重新登录")
		return
	}
	access, err := c.tokenManager.SignAccessToken(claims.Subject)
	if err != nil {
		responses.InternalServerError(ctx, "TOKEN_GENERATION_ERROR", "刷新登录状态失败，请重新登录")
		return
	}
	var exp int64
	if c2, err2 := c.tokenManager.ParseAccessToken(access); err2 == nil && c2 != nil && c2.ExpiresAt != nil {
		d := time.Until(c2.ExpiresAt.Time)
		if d < 0 {
			d = 0
		}
		exp = int64(d.Seconds())
	}
	responses.Success(ctx, gin.H{"access_token": access, "access_token_expires": exp})
}

func (c *Controllers) Logout(ctx *gin.Context) {
	responses.Success(ctx, gin.H{})
}
