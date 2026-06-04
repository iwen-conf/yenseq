package controllers

import (
	"time"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	authUC "cloudpsi-backend/internal/usecase/auth"
	"github.com/gin-gonic/gin"
	jwt "github.com/iwen-conf/utils-pkg/jwt"
)

func (c *Controllers) Register(ctx *gin.Context) {
	var p authUC.RegisterParams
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
	var p authUC.LoginParams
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
	claims, err := c.tokenManager.ValidateToken(b.RefreshToken)
	if err != nil || claims == nil || claims.Subject == "" {
		responses.Unauthorized(ctx, "INVALID_TOKEN", "登录信息已失效，请重新登录")
		return
	}
	if claims.TokenType != jwt.RefreshToken {
		responses.Unauthorized(ctx, "INVALID_TOKEN", "登录信息已失效，请重新登录")
		return
	}
	access, err := c.tokenManager.GenerateToken(claims.Subject, nil)
	if err != nil {
		responses.InternalServerError(ctx, "TOKEN_GENERATION_ERROR", "刷新登录状态失败，请重新登录")
		return
	}
	var exp int64
	if c2, err2 := c.tokenManager.ValidateToken(access); err2 == nil && c2 != nil && c2.ExpiresAt != nil {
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
