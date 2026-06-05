package security

import (
	"errors"
	"strings"
	"time"

	"github.com/iwen-conf/utils-pkg/jwt"
)

type Claims = jwt.StandardClaims

const (
	AccessToken  = jwt.AccessToken
	RefreshToken = jwt.RefreshToken
)

type JWTService struct {
	manager *jwt.TokenManager
}

func NewJWTService(secret string, accessTTL, refreshTTL time.Duration) (*JWTService, error) {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return nil, errors.New("JWT 密钥不能为空")
	}
	if accessTTL <= 0 {
		return nil, errors.New("JWT 访问令牌有效期必须为正数")
	}
	if refreshTTL <= 0 {
		return nil, errors.New("JWT 刷新令牌有效期必须为正数")
	}

	opts := jwt.DefaultJWTOptions()
	opts.AccessTokenExpiry = accessTTL
	opts.RefreshTokenExpiry = refreshTTL

	manager, err := jwt.NewTokenManager(secret, opts)
	if err != nil {
		return nil, err
	}
	return &JWTService{manager: manager}, nil
}

func (s *JWTService) SignAccessToken(userID string) (string, error) {
	return s.signToken(userID, jwt.AccessToken)
}

func (s *JWTService) SignRefreshToken(userID string) (string, error) {
	return s.signToken(userID, jwt.RefreshToken)
}

func (s *JWTService) ParseAccessToken(token string) (*Claims, error) {
	claims, err := s.ValidateToken(token)
	if err != nil {
		return nil, err
	}
	if claims.TokenType != jwt.AccessToken {
		return nil, errors.New("令牌不是访问令牌")
	}
	return claims, nil
}

func (s *JWTService) ParseRefreshToken(token string) (*Claims, error) {
	claims, err := s.ValidateToken(token)
	if err != nil {
		return nil, err
	}
	if claims.TokenType != jwt.RefreshToken {
		return nil, errors.New("令牌不是刷新令牌")
	}
	return claims, nil
}

func (s *JWTService) ValidateToken(token string) (*Claims, error) {
	if s == nil || s.manager == nil {
		return nil, ErrTokenServiceMissing
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, errors.New("令牌不能为空")
	}

	claims, err := s.manager.ValidateToken(token)
	if err != nil {
		return nil, err
	}
	if claims == nil || strings.TrimSpace(claims.Subject) == "" {
		return nil, errors.New("令牌声明无效")
	}
	return claims, nil
}

func (s *JWTService) AccessTokenTTL() time.Duration {
	if s == nil || s.manager == nil {
		return 0
	}
	return s.manager.GetAccessTokenExpiry()
}

func (s *JWTService) RefreshTokenTTL() time.Duration {
	if s == nil || s.manager == nil {
		return 0
	}
	return s.manager.GetRefreshTokenExpiry()
}

func (s *JWTService) Shutdown() {
	if s != nil && s.manager != nil {
		s.manager.Shutdown()
	}
}

func (s *JWTService) signToken(userID string, tokenType jwt.TokenType) (string, error) {
	if s == nil || s.manager == nil {
		return "", ErrTokenServiceMissing
	}
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return "", errors.New("用户 ID 不能为空")
	}
	return s.manager.GenerateToken(userID, &jwt.TokenOptions{TokenType: tokenType})
}

var ErrTokenServiceMissing = errors.New("JWT 令牌服务未配置")
