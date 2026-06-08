package auth

type RegisterParams struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

type LoginParams struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type WechatLoginParams struct {
	Code string `json:"code"`
}

type OIDCProfile struct {
	Subject string
	Email   string
	Name    string
}

type OnePassKeyIdentity struct {
	UserID   string
	UserRole string
	DeviceID string
	Config   OnePassKeyConfig
}

type OnePassKeyConfig struct {
	SubjectPrefix string
	EmailDomain   string
	AdminRole     string
	NormalRole    string
	FirstUserRole string
}
