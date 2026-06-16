package auth

import "context"

type Contract interface {
	Register(ctx context.Context, p RegisterParams) (*AuthResult, error)
	Login(ctx context.Context, p LoginParams) (*AuthResult, error)
	LoginWithWechatCode(ctx context.Context, p WechatLoginParams) (*AuthResult, error)
	BindWechatCode(ctx context.Context, userID string, p WechatLoginParams) (*AuthResult, error)
	SyncOIDCUser(ctx context.Context, profile OIDCProfile) (*AuthResult, error)
	BindOIDCProfile(ctx context.Context, userID string, profile OIDCProfile) (*AuthResult, error)
	SyncOnePassKeyUser(ctx context.Context, identity OnePassKeyIdentity) (*AuthResult, error)
}
