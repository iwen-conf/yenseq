package controllers

import (
	"context"
	"strings"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	activationService "cloudpsi-backend/internal/usecase/activation"
	"github.com/gin-gonic/gin"
)

type nexusActivationRequest struct {
	Code         string `json:"code"`
	Organization string `json:"organization"`
	Email        string `json:"email"`
}

func (c *Controllers) GetNexusActivationStatus(ctx *gin.Context) {
	status, err := c.nexusActivationStatus(ctx.Request.Context())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, status)
}

func (c *Controllers) ActivateNexus(ctx *gin.Context) {
	var payload nexusActivationRequest
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	status, err := c.activateNexus(ctx.Request.Context(), activationService.ActivateParams{
		Code:         payload.Code,
		Organization: payload.Organization,
		Email:        payload.Email,
		UpdatedBy:    strings.TrimSpace(currentUserID(ctx)),
	})
	if err != nil {
		responses.BadRequest(ctx, nexusActivationErrorCode(err), nexusActivationErrorMessage(err))
		return
	}
	responses.Success(ctx, status)
}

func (c *Controllers) UpdateNexusActivationSettings(ctx *gin.Context) {
	var payload activationService.ConfigSettings
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	payload.UpdatedBy = strings.TrimSpace(currentUserID(ctx))
	status, err := c.updateNexusActivationSettings(ctx.Request.Context(), payload)
	if err != nil {
		responses.BadRequest(ctx, nexusActivationErrorCode(err), nexusActivationErrorMessage(err))
		return
	}
	responses.Success(ctx, status)
}

func (c *Controllers) CheckNexusActivation(ctx *gin.Context) {
	status, err := c.checkNexusActivation(ctx.Request.Context(), strings.TrimSpace(currentUserID(ctx)))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, status)
}

func (c *Controllers) nexusActivationStatus(ctx context.Context) (*activationService.Status, error) {
	service, err := c.activationServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.Status(ctx)
}

func (c *Controllers) activateNexus(ctx context.Context, params activationService.ActivateParams) (*activationService.Status, error) {
	service, err := c.activationServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.Activate(ctx, params)
}

func (c *Controllers) updateNexusActivationSettings(ctx context.Context, settings activationService.ConfigSettings) (*activationService.Status, error) {
	service, err := c.activationServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.UpdateSettings(ctx, settings)
}

func (c *Controllers) checkNexusActivation(ctx context.Context, updatedBy string) (*activationService.Status, error) {
	service, err := c.activationServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.Check(ctx, updatedBy)
}

func nexusActivationErrorCode(err error) string {
	if err == nil {
		return ""
	}
	switch err.Error() {
	case "NEXUS_DISABLED",
		"NEXUS_CODE_REQUIRED",
		"NEXUS_ORGANIZATION_REQUIRED",
		"NEXUS_SERVER_URL_REQUIRED",
		"NEXUS_PROJECT_SLUG_REQUIRED",
		"NEXUS_COMPONENT_SLUG_REQUIRED":
		return err.Error()
	default:
		return activationService.ErrorCode(err)
	}
}

func nexusActivationErrorMessage(err error) string {
	switch nexusActivationErrorCode(err) {
	case "NEXUS_DISABLED":
		return "Nexus 激活入口未启用"
	case "NEXUS_CODE_REQUIRED":
		return "请输入激活码"
	case "NEXUS_ORGANIZATION_REQUIRED":
		return "请输入组织名称"
	case "NEXUS_SERVER_URL_REQUIRED":
		return "请输入 Nexus 服务地址"
	case "NEXUS_PROJECT_SLUG_REQUIRED":
		return "请输入 Nexus 项目标识"
	case "NEXUS_COMPONENT_SLUG_REQUIRED":
		return "请输入 Nexus 组件标识"
	case "NEXUS_CDK_NOT_FOUND", "CDK_NOT_FOUND":
		return "激活码不存在"
	case "NEXUS_CDK_ALREADY_USED", "CDK_ALREADY_USED":
		return "激活码已被使用"
	case "NEXUS_CDK_REVOKED", "CDK_REVOKED":
		return "激活码已被撤销"
	case "NEXUS_NETWORK_ERROR":
		return "Nexus 服务连接失败"
	case "NEXUS_TLS_PIN_NOT_CONFIGURED":
		return "Nexus TLS pin 未配置"
	case "NEXUS_TLS_PIN_MISMATCH":
		return "Nexus TLS pin 校验失败"
	default:
		return "Nexus 激活失败"
	}
}
