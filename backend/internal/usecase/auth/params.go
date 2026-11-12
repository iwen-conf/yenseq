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
