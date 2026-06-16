package auth

type AuthResult struct {
	AccessToken         string
	RefreshToken        string
	AccessTokenExpires  int64
	RefreshTokenExpires int64
	User                CurrentUser
}

type CurrentUser struct {
	ID           string `json:"id"`
	Status       string `json:"status"`
	Email        string `json:"email"`
	Nickname     string `json:"nickname"`
	Role         string `json:"role"`
	AuthProvider string `json:"auth_provider,omitempty"`
	OIDCSubject  string `json:"oidc_subject,omitempty"`
	WechatBound  bool   `json:"wechat_bound,omitempty"`
	CreatedAt    string `json:"created_at"`
}
