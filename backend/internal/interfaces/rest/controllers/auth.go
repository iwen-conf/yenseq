package controllers

import (
	"time"

	"cloudpsi-backend/internal/interfaces/rest/dto/responses"
	authUC "cloudpsi-backend/internal/usecase/auth"
	"github.com/gin-gonic/gin"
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
			responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		case "INVALID_EMAIL":
			responses.BadRequest(ctx, "INVALID_EMAIL", "邮箱格式不正确")
		case "INVALID_PASSWORD":
			responses.BadRequest(ctx, "INVALID_PASSWORD", "密码格式不正确，至少8位")
		case "EMAIL_EXISTS":
			responses.Conflict(ctx, "EMAIL_EXISTS", "该邮箱已被注册")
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
			responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		case "INVALID_CREDENTIALS":
			responses.Unauthorized(ctx, "INVALID_CREDENTIALS", "邮箱或密码错误")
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
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	if c.tokenManager == nil {
		responses.InternalServerError(ctx, "TOKEN_DISABLED", "服务未启用Token管理")
		return
	}
	claims, err := c.tokenManager.ValidateToken(b.RefreshToken)
	if err != nil || claims == nil || claims.Subject == "" {
		responses.Unauthorized(ctx, "INVALID_TOKEN", "Refresh Token 无效")
		return
	}
	access, err := c.tokenManager.GenerateToken(claims.Subject, nil)
	if err != nil {
		responses.InternalServerError(ctx, "TOKEN_GENERATION_ERROR", "生成Access Token失败")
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
