package activation

import (
	"context"
	"errors"
	"strings"

	sdk "github.com/iwen-conf/BanyanHub-SDK"
)

type SDKClient struct{}

func (SDKClient) Activate(ctx context.Context, req ActivateRequest) (*ActivationResult, error) {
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
	if err != nil {
		return nil, err
	}
	return &ActivationResult{
		LicenseKey:  result.LicenseKey,
		ProjectSlug: result.ProjectSlug,
		ExpiresAt:   result.ExpiresAt,
	}, nil
}

func (SDKClient) Verify(ctx context.Context, req VerifyRequest) (string, error) {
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
	if err != nil {
		return "", err
	}
	if err := guard.Start(ctx); err != nil {
		return guard.State().String(), err
	}
	defer guard.Stop()
	if err := guard.Check(); err != nil {
		return guard.State().String(), err
	}
	return guard.State().String(), nil
}

func ErrorCode(err error) string {
	if err == nil {
		return ""
	}
	var apiErr *sdk.APIError
	if errors.As(err, &apiErr) && strings.TrimSpace(apiErr.Code) != "" {
		return strings.ToUpper(strings.ReplaceAll(apiErr.Code, "-", "_"))
	}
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
