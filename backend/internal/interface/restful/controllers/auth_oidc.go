package controllers

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	authService "cloudpsi-backend/internal/usecase/auth"
	"github.com/gin-gonic/gin"
)

func (c *Controllers) AuthOptions(ctx *gin.Context) {
	responses.Success(ctx, gin.H{
		"oidc_enabled": c.oidcManager != nil && c.oidcManager.Enabled(),
	})
}

func (c *Controllers) OIDCStart(ctx *gin.Context) {
	if c.oidcManager == nil {
		responses.NotFound(ctx, "OIDC_DISABLED", "当前环境未启用懒猫统一登录")
		return
	}

	authURL, err := c.oidcManager.AuthURL(requestBaseURL(ctx), strings.TrimSpace(ctx.Query("redirect")))
	if err != nil {
		c.respondOIDCError(ctx, err)
		return
	}
	ctx.Redirect(http.StatusFound, authURL)
}

func (c *Controllers) OIDCCallback(ctx *gin.Context) {
	if c.oidcManager == nil {
		c.redirectOIDCCallbackError(ctx, errors.New("OIDC_DISABLED"))
		return
	}

	profile, redirectPath, err := c.oidcManager.Exchange(
		ctx.Request.Context(),
		requestBaseURL(ctx),
		ctx.Query("state"),
		ctx.Query("code"),
	)
	if err != nil {
		c.redirectOIDCCallbackError(ctx, err)
		return
	}

	result, err := c.authService.SyncOIDCUser(ctx.Request.Context(), profile)
	if err != nil {
		c.redirectOIDCCallbackError(ctx, err)
		return
	}

	params := url.Values{}
	params.Set("accessToken", result.AccessToken)
	params.Set("refreshToken", result.RefreshToken)
	params.Set("expiresIn", strconv.FormatInt(result.AccessTokenExpires, 10))
	if redirectPath != "" {
		params.Set("next", redirectPath)
	}

	target := strings.TrimRight(c.oidcManager.FrontendBaseURL(requestBaseURL(ctx)), "/") + "/auth/oidc/callback#" + params.Encode()
	ctx.Redirect(http.StatusFound, target)
}

func (c *Controllers) redirectOIDCCallbackError(ctx *gin.Context, err error) {
	baseURL := requestBaseURL(ctx)
	if c.oidcManager != nil {
		baseURL = c.oidcManager.FrontendBaseURL(baseURL)
	}
	params := url.Values{}
	params.Set("errorMessage", oidcErrorMessage(err))
	target := strings.TrimRight(baseURL, "/") + "/auth/oidc/callback#" + params.Encode()
	ctx.Redirect(http.StatusFound, target)
}

func (c *Controllers) respondOIDCError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, authService.ErrOIDCDisabled), err.Error() == "OIDC_DISABLED":
		responses.NotFound(ctx, "OIDC_DISABLED", "当前环境未启用懒猫统一登录")
	case errors.Is(err, authService.ErrOIDCInvalidState):
		responses.BadRequest(ctx, "OIDC_INVALID_STATE", "这次统一登录已失效，请回到登录页再试一次")
	case err.Error() == "INVALID_OIDC_PROFILE":
		responses.BadRequest(ctx, "INVALID_OIDC_PROFILE", "当前统一登录返回的信息不完整，请稍后再试")
	default:
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "暂时无法完成统一登录，请稍后重试")
	}
}

func oidcErrorMessage(err error) string {
	switch {
	case errors.Is(err, authService.ErrOIDCDisabled), err.Error() == "OIDC_DISABLED":
		return "当前环境未启用懒猫统一登录"
	case errors.Is(err, authService.ErrOIDCInvalidState):
		return "这次统一登录已失效，请回到登录页再试一次"
	case err.Error() == "INVALID_OIDC_PROFILE":
		return "当前统一登录返回的信息不完整，请稍后再试"
	default:
		return "暂时无法完成统一登录，请稍后重试"
	}
}

func requestBaseURL(ctx *gin.Context) string {
	scheme := strings.TrimSpace(ctx.GetHeader("X-Forwarded-Proto"))
	host := strings.TrimSpace(ctx.GetHeader("X-Forwarded-Host"))
	if host == "" {
		host = strings.TrimSpace(ctx.Request.Host)
	}
	if scheme == "" {
		if ctx.Request.TLS != nil {
			scheme = "https"
		} else {
			scheme = "http"
		}
	}
	return scheme + "://" + host
}
