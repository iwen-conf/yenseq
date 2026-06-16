package activation

import (
	"context"
	"errors"
	"strings"

	sdk "github.com/iwen-conf/BanyanHub-SDK"
)

type SDKClient struct{}

func (SDKClient) Activate(ctx context.Context, req ActivateRequest) (*ActivationResult, error) {
	// 1. 调用“sdk.ActivateWithOptions”获取或更新“activation.Activate”的业务数据
	result, err := sdk.ActivateWithOptions(sdk.ActivationOptions{
		ServerURL:        req.ServerURL,
		Code:             req.Code,
		Organization:     req.Organization,
		Email:            req.Email,
		Context:          ctx,
		Timeout:          req.Timeout,
		AllowSystemTrust: req.AllowSystemTrust,
		PinnedSPKIHashes: append([]string(nil), req.PinnedSPKIHashes...),
		UserAgent:        "CloudPSI/NexusActivation",
	})
	// 2. 在“activation.Activate”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 返回“activation.Activate”的业务处理结果
	return &ActivationResult{
		LicenseKey:  result.LicenseKey,
		ProjectSlug: result.ProjectSlug,
		ExpiresAt:   result.ExpiresAt,
	}, nil
}

func (SDKClient) Verify(ctx context.Context, req VerifyRequest) (string, error) {
	// 1. 调用“sdk.New”获取或更新“activation.Verify”的业务数据
	guard, err := sdk.New(sdk.Config{
		ServerURL:           req.ServerURL,
		LicenseKey:          req.LicenseKey,
		PublicKeyPEM:        []byte(req.PublicKeyPEM),
		ProjectSlug:         req.ProjectSlug,
		ComponentSlug:       req.ComponentSlug,
		HeartbeatInterval:   req.HeartbeatInterval,
		AllowSystemTrust:    req.AllowSystemTrust,
		PinnedSPKIHashes:    append([]string(nil), req.PinnedSPKIHashes...),
		ManagedComponents:   nil,
		LegacyPublicKeysPEM: nil,
	})
	// 2. 在“activation.Verify”中校验业务分支条件
	if err != nil {
		return "", err
	}
	// 3. 调用“guard.Start”校验“activation.Verify”的业务前置条件或分支条件
	if err := guard.Start(ctx); err != nil {
		return guard.State().String(), err
	}
	// 4. 调用“guard.Stop”获取或更新“activation.Verify”的业务数据
	defer guard.Stop()
	// 5. 调用“guard.Check”校验“activation.Verify”的业务前置条件或分支条件
	if err := guard.Check(); err != nil {
		return guard.State().String(), err
	}
	// 6. 调用“String”生成并返回“activation.Verify”的业务处理结果
	return guard.State().String(), nil
}

func ErrorCode(err error) string {
	// 1. 在“activation.ErrorCode”中校验业务分支条件
	if err == nil {
		return ""
	}
	// 2. 在“activation.ErrorCode”中声明业务处理所需数据
	var apiErr *sdk.APIError
	// 3. 调用“errors.As”校验“activation.ErrorCode”的业务前置条件或分支条件
	if errors.As(err, &apiErr) && strings.TrimSpace(apiErr.Code) != "" {
		return strings.ToUpper(strings.ReplaceAll(apiErr.Code, "-", "_"))
	}
	// 4. 调用“errors.Is”获取或更新“activation.ErrorCode”的业务数据
	switch {
	case errors.Is(err, sdk.ErrInvalidRequest):
		return "NEXUS_INVALID_REQUEST"
	case errors.Is(err, sdk.ErrCDKNotFound):
		return "NEXUS_CDK_NOT_FOUND"
	case errors.Is(err, sdk.ErrCDKAlreadyUsed):
		return "NEXUS_CDK_ALREADY_USED"
	case errors.Is(err, sdk.ErrCDKRevoked):
		return "NEXUS_CDK_REVOKED"
	case errors.Is(err, sdk.ErrLicenseCreationFailed):
		return "NEXUS_LICENSE_CREATION_FAILED"
	case errors.Is(err, sdk.ErrLicenseInvalid):
		return "NEXUS_LICENSE_INVALID"
	case errors.Is(err, sdk.ErrLicenseExpired):
		return "NEXUS_LICENSE_EXPIRED"
	case errors.Is(err, sdk.ErrLicenseSuspended):
		return "NEXUS_LICENSE_SUSPENDED"
	case errors.Is(err, sdk.ErrMachineBanned):
		return "NEXUS_MACHINE_BANNED"
	case errors.Is(err, sdk.ErrMaxMachinesExceeded):
		return "NEXUS_MAX_MACHINES_EXCEEDED"
	case errors.Is(err, sdk.ErrProjectNotFound):
		return "NEXUS_PROJECT_NOT_FOUND"
	case errors.Is(err, sdk.ErrProjectNotAuthorized):
		return "NEXUS_PROJECT_NOT_AUTHORIZED"
	case errors.Is(err, sdk.ErrNetworkError):
		return "NEXUS_NETWORK_ERROR"
	case errors.Is(err, sdk.ErrInvalidServerURL):
		return "NEXUS_INVALID_SERVER_URL"
	case errors.Is(err, sdk.ErrInvalidServerResponse):
		return "NEXUS_INVALID_SERVER_RESPONSE"
	case errors.Is(err, sdk.ErrTLSPinNotConfigured):
		return "NEXUS_TLS_PIN_NOT_CONFIGURED"
	case errors.Is(err, sdk.ErrTLSPinMismatch):
		return "NEXUS_TLS_PIN_MISMATCH"
	case errors.Is(err, sdk.ErrLocked):
		return "NEXUS_LOCKED"
	case errors.Is(err, sdk.ErrBanned):
		return "NEXUS_BANNED"
	case errors.Is(err, sdk.ErrNotActivated):
		return "NEXUS_NOT_ACTIVATED"
	default:
		return "NEXUS_ERROR"
	}
}
