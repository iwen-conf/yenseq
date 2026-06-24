package mcpsession

import "errors"

var (
	ErrAuthUnavailable        = errors.New("AUTH_UNAVAILABLE")
	ErrEmailAndPasswordNeeded = errors.New("EMAIL_AND_PASSWORD_REQUIRED")
	ErrAuthFailed             = errors.New("AUTH_FAILED")
	ErrTokenUnavailable       = errors.New("TOKEN_UNAVAILABLE")
	ErrSessionStoreMissing    = errors.New("SESSION_STORE_UNAVAILABLE")
	ErrSessionCreateFailed    = errors.New("SESSION_CREATE_FAILED")
	ErrSessionIDRequired      = errors.New("SESSION_ID_REQUIRED")
	ErrSessionNotFound        = errors.New("SESSION_NOT_FOUND")
	ErrSessionExpired         = errors.New("SESSION_EXPIRED")
	ErrTokenManagerMissing    = errors.New("TOKEN_MANAGER_UNAVAILABLE")
	ErrTokenRefreshFailed     = errors.New("TOKEN_REFRESH_FAILED")
)
