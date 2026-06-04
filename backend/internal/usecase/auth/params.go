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

type OIDCProfile struct {
	Subject string
	Email   string
	Name    string
}
