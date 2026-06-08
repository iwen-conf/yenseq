package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/infrastructure/support/security"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

type Service struct {
	users          repositories.User
	jwt            *security.JWTService
	wechatExchange WechatCodeExchanger
}

const (
	roleOwner          = "owner"
	roleWarehouseClerk = "warehouse_clerk"
)

func New(users repositories.User) Contract {
	return &Service{users: users}
}

func (s *Service) WithJWTService(jwtService *security.JWTService) *Service {
	s.jwt = jwtService
	return s
}

func (s *Service) WithWechatCodeExchanger(exchanger WechatCodeExchanger) *Service {
	s.wechatExchange = exchanger
	return s
}

func (s *Service) Register(ctx context.Context, p RegisterParams) (*AuthResult, error) {
	email := normalizeEmail(p.Email)
	nick := strings.TrimSpace(p.Nickname)
	if email == "" || p.Password == "" {
		return nil, errors.New("INVALID_REQUEST_BODY")
	}
	if nick == "" {
		nick = "user"
	}
	if !strings.Contains(email, "@") {
		return nil, errors.New("INVALID_EMAIL")
	}
	if len(p.Password) < 8 {
		return nil, errors.New("INVALID_PASSWORD")
	}

	if u, err := s.users.GetByEmail(ctx, email); err != nil {
		return nil, err
	} else if u != nil {
		if hasOIDCBinding(u) && strings.TrimSpace(u.PasswordHash) == "" {
			hash, err := hashPassword(p.Password)
			if err != nil {
				return nil, err
			}
			u.PasswordHash = hash
			u.Nickname = nick
			if strings.TrimSpace(u.AuthProvider) == "" {
				u.AuthProvider = "oidc"
			}
			if err := s.users.Update(ctx, u); err != nil {
				return nil, err
			}
			return s.issueAuthResult(u)
		}
		return nil, errors.New("EMAIL_EXISTS")
	}

	hash, err := hashPassword(p.Password)
	if err != nil {
		return nil, err
	}
	totalUsers, err := s.users.Count(ctx)
	if err != nil {
		return nil, err
	}
	role := roleWarehouseClerk
	if totalUsers == 0 {
		role = roleOwner
	}
	now := time.Now().UTC()
	u := &entities.User{
		ID:           uuid.NewString(),
		Status:       "active",
		Email:        email,
		Nickname:     nick,
		Role:         role,
		AuthProvider: "local",
		PasswordHash: hash,
		CreatedAt:    now,
	}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, err
	}

	return s.issueAuthResult(u)
}

func (s *Service) Login(ctx context.Context, p LoginParams) (*AuthResult, error) {
	email := normalizeEmail(p.Email)
	if email == "" || p.Password == "" {
		return nil, errors.New("INVALID_REQUEST_BODY")
	}
	u, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, errors.New("INVALID_CREDENTIALS")
	}
	if strings.TrimSpace(u.Status) != "" && strings.TrimSpace(u.Status) != "active" {
		return nil, errors.New("ACCOUNT_INACTIVE")
	}
	if strings.TrimSpace(u.PasswordHash) == "" {
		return nil, errors.New("INVALID_CREDENTIALS")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(p.Password)); err != nil {
		return nil, errors.New("INVALID_CREDENTIALS")
	}

	return s.issueAuthResult(u)
}

func (s *Service) LoginWithWechatCode(ctx context.Context, p WechatLoginParams) (*AuthResult, error) {
	code := strings.TrimSpace(p.Code)
	if code == "" {
		return nil, errors.New("INVALID_REQUEST_BODY")
	}
	if s.wechatExchange == nil || !s.wechatExchange.Enabled() {
		return nil, errors.New("WECHAT_LOGIN_DISABLED")
	}
	session, err := s.wechatExchange.ExchangeCode(ctx, code)
	if err != nil {
		if errors.Is(err, ErrWechatLoginDisabled) {
			return nil, errors.New("WECHAT_LOGIN_DISABLED")
		}
		if err.Error() == "INVALID_WECHAT_CODE" {
			return nil, errors.New("INVALID_REQUEST_BODY")
		}
		return nil, err
	}
	openID := strings.TrimSpace(session.OpenID)
	if openID == "" {
		return nil, errors.New("INVALID_WECHAT_SESSION")
	}
	subject := "wechat:" + openID
	email := generatedWechatEmail(openID)
	nickname := "微信用户"
	if strings.TrimSpace(session.UnionID) != "" {
		nickname = "微信用户-" + shortExternalID(session.UnionID)
	} else {
		nickname = "微信用户-" + shortExternalID(openID)
	}
	return s.syncExternalUser(ctx, externalUserProfile{
		Subject:      subject,
		Email:        email,
		Nickname:     nickname,
		AuthProvider: "wechat",
		RoleHint:     roleWarehouseClerk,
		FirstRole:    roleOwner,
	})
}

func (s *Service) SyncOIDCUser(ctx context.Context, profile OIDCProfile) (*AuthResult, error) {
	subject := strings.TrimSpace(profile.Subject)
	if subject == "" {
		return nil, errors.New("INVALID_OIDC_PROFILE")
	}

	email := normalizeEmail(profile.Email)
	if email == "" {
		email = subject + "@oidc.local"
	}
	nick := strings.TrimSpace(profile.Name)
	if nick == "" {
		nick = localNickname(email)
	}

	return s.syncExternalUser(ctx, externalUserProfile{
		Subject:      subject,
		Email:        email,
		Nickname:     nick,
		AuthProvider: "oidc",
	})
}

func (s *Service) SyncOnePassKeyUser(ctx context.Context, identity OnePassKeyIdentity) (*AuthResult, error) {
	userID := strings.TrimSpace(identity.UserID)
	if userID == "" {
		return nil, errors.New("INVALID_ONEPASSKEY_IDENTITY")
	}

	cfg := normalizeOnePassKeyConfig(identity.Config)
	roleHint := cfg.NormalRole
	if isOnePassKeyAdmin(identity.UserRole) {
		roleHint = cfg.AdminRole
	}

	return s.syncExternalUser(ctx, externalUserProfile{
		Subject:      cfg.SubjectPrefix + userID,
		Email:        generatedOnePassKeyEmail(userID, cfg.EmailDomain),
		Nickname:     userID,
		AuthProvider: "onepasskey",
		RoleHint:     roleHint,
		FirstRole:    cfg.FirstUserRole,
	})
}

type externalUserProfile struct {
	Subject      string
	Email        string
	Nickname     string
	AuthProvider string
	RoleHint     string
	FirstRole    string
}

func (s *Service) syncExternalUser(ctx context.Context, p externalUserProfile) (*AuthResult, error) {
	subject := strings.TrimSpace(p.Subject)
	email := normalizeEmail(p.Email)
	nick := strings.TrimSpace(p.Nickname)
	if nick == "" {
		nick = localNickname(email)
	}

	u, err := s.users.GetByOIDCSubject(ctx, subject)
	if err != nil {
		return nil, err
	}
	if u == nil {
		u, err = s.users.GetByEmail(ctx, email)
		if err != nil {
			return nil, err
		}
	}

	if u == nil {
		role, err := s.nextExternalRole(ctx, p.RoleHint, p.FirstRole)
		if err != nil {
			return nil, err
		}
		now := time.Now().UTC()
		u = &entities.User{
			ID:           uuid.NewString(),
			Status:       "active",
			Email:        email,
			Nickname:     nick,
			Role:         role,
			AuthProvider: strings.TrimSpace(p.AuthProvider),
			OIDCSubject:  stringPtr(subject),
			CreatedAt:    now,
		}
		if err := s.users.Create(ctx, u); err != nil {
			return nil, err
		}
		return s.issueAuthResult(u)
	}

	if strings.TrimSpace(u.Status) != "" && strings.TrimSpace(u.Status) != "active" {
		return nil, errors.New("ACCOUNT_INACTIVE")
	}

	if strings.TrimSpace(u.Status) == "" {
		u.Status = "active"
	}
	u.Email = email
	u.Nickname = nick
	u.AuthProvider = strings.TrimSpace(p.AuthProvider)
	u.OIDCSubject = stringPtr(subject)
	if err := s.users.Update(ctx, u); err != nil {
		return nil, err
	}
	return s.issueAuthResult(u)
}

func (s *Service) nextDefaultRole(ctx context.Context) (string, error) {
	totalUsers, err := s.users.Count(ctx)
	if err != nil {
		return "", err
	}
	role := roleWarehouseClerk
	if totalUsers == 0 {
		role = roleOwner
	}
	return role, nil
}

func (s *Service) nextExternalRole(ctx context.Context, roleHint, firstRole string) (string, error) {
	totalUsers, err := s.users.Count(ctx)
	if err != nil {
		return "", err
	}
	if totalUsers == 0 {
		if role := strings.TrimSpace(firstRole); role != "" {
			return role, nil
		}
		return roleOwner, nil
	}
	if role := strings.TrimSpace(roleHint); role != "" {
		return role, nil
	}
	return roleWarehouseClerk, nil
}

func (s *Service) issueAuthResult(u *entities.User) (*AuthResult, error) {
	res := &AuthResult{User: buildCurrentUser(u)}
	if s.jwt == nil {
		return res, nil
	}
	access, accessExp, refresh, refreshExp, err := issueTokens(s.jwt, u.ID)
	if err != nil {
		return nil, err
	}
	res.AccessToken, res.AccessTokenExpires = access, int64(accessExp.Seconds())
	res.RefreshToken, res.RefreshTokenExpires = refresh, int64(refreshExp.Seconds())
	return res, nil
}

func buildCurrentUser(u *entities.User) CurrentUser {
	if u == nil {
		return CurrentUser{}
	}
	return CurrentUser{
		ID:           u.ID,
		Status:       u.Status,
		Email:        u.Email,
		Nickname:     u.Nickname,
		Role:         u.Role,
		AuthProvider: u.AuthProvider,
		OIDCSubject:  stringValue(u.OIDCSubject),
		CreatedAt:    u.CreatedAt.Format(time.RFC3339),
	}
}

func normalizeEmail(raw string) string {
	return strings.TrimSpace(strings.ToLower(raw))
}

func localNickname(email string) string {
	prefix := strings.TrimSpace(strings.SplitN(email, "@", 2)[0])
	if prefix != "" {
		return prefix
	}
	return "user"
}

func generatedOnePassKeyEmail(userID, domain string) string {
	userID = strings.TrimSpace(userID)
	domain = strings.TrimSpace(domain)
	if domain == "" {
		domain = "onepasskey.local"
	}
	if userID == "" {
		return "user@" + domain
	}
	return onePassKeyEmailLocalPart(userID) + "@" + domain
}

func isOnePassKeyAdmin(role string) bool {
	return strings.EqualFold(strings.TrimSpace(role), "ADMIN")
}

func normalizeOnePassKeyConfig(cfg OnePassKeyConfig) OnePassKeyConfig {
	cfg.SubjectPrefix = strings.TrimSpace(cfg.SubjectPrefix)
	cfg.EmailDomain = strings.ToLower(strings.TrimSpace(cfg.EmailDomain))
	cfg.AdminRole = strings.TrimSpace(cfg.AdminRole)
	cfg.NormalRole = strings.TrimSpace(cfg.NormalRole)
	cfg.FirstUserRole = strings.TrimSpace(cfg.FirstUserRole)
	if cfg.SubjectPrefix == "" {
		cfg.SubjectPrefix = "onepasskey:"
	}
	if cfg.EmailDomain == "" {
		cfg.EmailDomain = "onepasskey.local"
	}
	if cfg.AdminRole == "" {
		cfg.AdminRole = "admin"
	}
	if cfg.NormalRole == "" {
		cfg.NormalRole = roleWarehouseClerk
	}
	if cfg.FirstUserRole == "" {
		cfg.FirstUserRole = roleOwner
	}
	return cfg
}

func onePassKeyEmailLocalPart(userID string) string {
	userID = strings.ToLower(strings.TrimSpace(userID))
	var b strings.Builder
	for _, r := range userID {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '.', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	value := strings.Trim(b.String(), ".-_")
	if value == "" {
		return "user"
	}
	return value
}

func generatedWechatEmail(openID string) string {
	local := safeExternalLocalPart(openID)
	if local == "" {
		local = "user"
	}
	return local + "@wechat.local"
}

func shortExternalID(value string) string {
	value = safeExternalLocalPart(value)
	if len(value) > 8 {
		return value[:8]
	}
	return value
}

func safeExternalLocalPart(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '.', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), ".-_")
}

func hasOIDCBinding(u *entities.User) bool {
	return strings.TrimSpace(stringValue(u.OIDCSubject)) != ""
}

func stringPtr(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func hashPassword(p string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func issueTokens(jwtService *security.JWTService, userID string) (access string, accessTTL time.Duration, refresh string, refreshTTL time.Duration, err error) {
	accessTTL = jwtService.AccessTokenTTL()
	refreshTTL = jwtService.RefreshTokenTTL()
	access, err = jwtService.SignAccessToken(userID)
	if err != nil {
		return
	}
	refresh, err = jwtService.SignRefreshToken(userID)
	return
}
