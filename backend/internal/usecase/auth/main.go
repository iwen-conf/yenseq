package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

type Service struct {
	users          repositories.User
	identities     repositories.UserIdentityBinding
	tokens         TokenIssuer
	wechatExchange WechatCodeExchanger
}

const (
	roleOwner          = "owner"
	roleWarehouseClerk = "warehouse_clerk"
)

func New(users repositories.User) Contract {
	return &Service{users: users}
}

func (s *Service) WithTokenIssuer(tokens TokenIssuer) *Service {
	s.tokens = tokens
	return s
}

func (s *Service) WithUserIdentityBindings(identities repositories.UserIdentityBinding) *Service {
	s.identities = identities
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
			return s.issueAuthResult(ctx, u)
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

	return s.issueAuthResult(ctx, u)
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

	return s.issueAuthResult(ctx, u)
}

func (s *Service) LoginWithWechatCode(ctx context.Context, p WechatLoginParams) (*AuthResult, error) {
	session, err := s.exchangeWechatCode(ctx, p)
	if err != nil {
		return nil, err
	}
	return s.loginWithWechatSession(ctx, session)
}

func (s *Service) BindWechatCode(ctx context.Context, userID string, p WechatLoginParams) (*AuthResult, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, errors.New("INVALID_REQUEST_BODY")
	}
	session, err := s.exchangeWechatCode(ctx, p)
	if err != nil {
		return nil, err
	}
	return s.bindWechatSession(ctx, userID, session)
}

func (s *Service) exchangeWechatCode(ctx context.Context, p WechatLoginParams) (WechatSession, error) {
	code := strings.TrimSpace(p.Code)
	if code == "" {
		return WechatSession{}, errors.New("INVALID_REQUEST_BODY")
	}
	if s.wechatExchange == nil || !s.wechatExchange.Enabled() {
		return WechatSession{}, errors.New("WECHAT_LOGIN_DISABLED")
	}
	session, err := s.wechatExchange.ExchangeCode(ctx, code)
	if err != nil {
		if errors.Is(err, ErrWechatLoginDisabled) {
			return WechatSession{}, errors.New("WECHAT_LOGIN_DISABLED")
		}
		if err.Error() == "INVALID_WECHAT_CODE" {
			return WechatSession{}, errors.New("INVALID_REQUEST_BODY")
		}
		return WechatSession{}, err
	}
	openID := strings.TrimSpace(session.OpenID)
	if openID == "" {
		return WechatSession{}, errors.New("INVALID_WECHAT_SESSION")
	}
	session.OpenID = openID
	session.UnionID = strings.TrimSpace(session.UnionID)
	return session, nil
}

func (s *Service) loginWithWechatSession(ctx context.Context, session WechatSession) (*AuthResult, error) {
	openID := strings.TrimSpace(session.OpenID)
	if openID == "" {
		return nil, errors.New("INVALID_WECHAT_SESSION")
	}
	u, err := s.getUserByWechatOpenID(ctx, openID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		totalUsers, err := s.users.Count(ctx)
		if err != nil {
			return nil, err
		}
		if totalUsers > 0 {
			return nil, errors.New("WECHAT_ACCOUNT_UNBOUND")
		}
		u, err = s.createFirstWechatUser(ctx, session)
		if err != nil {
			return nil, err
		}
	}
	if strings.TrimSpace(u.Status) != "" && strings.TrimSpace(u.Status) != "active" {
		return nil, errors.New("ACCOUNT_INACTIVE")
	}
	u.WechatBound = true
	return s.issueAuthResult(ctx, u)
}

func (s *Service) bindWechatSession(ctx context.Context, userID string, session WechatSession) (*AuthResult, error) {
	openID := strings.TrimSpace(session.OpenID)
	if openID == "" {
		return nil, errors.New("INVALID_WECHAT_SESSION")
	}
	current, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, errors.New("INVALID_USER")
	}
	if strings.TrimSpace(current.Status) != "" && strings.TrimSpace(current.Status) != "active" {
		return nil, errors.New("ACCOUNT_INACTIVE")
	}

	boundUser, err := s.getUserByWechatOpenID(ctx, openID)
	if err != nil {
		return nil, err
	}
	if boundUser != nil {
		if boundUser.ID != current.ID {
			return nil, errors.New("WECHAT_ALREADY_BOUND")
		}
		current.WechatBound = true
		return s.issueAuthResult(ctx, current)
	}

	if s.identities != nil {
		existing, err := s.identities.GetByUserProvider(ctx, current.ID, "wechat")
		if err != nil {
			return nil, err
		}
		if existing != nil && strings.TrimSpace(existing.Subject) != openID {
			return nil, errors.New("WECHAT_ACCOUNT_HAS_BINDING")
		}
		if existing == nil {
			if err := s.identities.Create(ctx, &entities.UserIdentityBinding{
				ID:        uuid.NewString(),
				UserID:    current.ID,
				Provider:  "wechat",
				Subject:   openID,
				CreatedAt: time.Now().UTC(),
			}); err != nil {
				return nil, err
			}
		}
	} else {
		current.OIDCSubject = stringPtr("wechat:" + openID)
		current.AuthProvider = "wechat"
		if err := s.users.Update(ctx, current); err != nil {
			return nil, err
		}
	}

	current.WechatBound = true
	return s.issueAuthResult(ctx, current)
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
		return s.issueAuthResult(ctx, u)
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
	return s.issueAuthResult(ctx, u)
}

func (s *Service) getUserByWechatOpenID(ctx context.Context, openID string) (*entities.User, error) {
	openID = strings.TrimSpace(openID)
	if openID == "" {
		return nil, nil
	}
	if s.identities != nil {
		binding, err := s.identities.GetByProviderSubject(ctx, "wechat", openID)
		if err != nil {
			return nil, err
		}
		if binding != nil {
			user, err := s.users.GetByID(ctx, binding.UserID)
			if err != nil {
				return nil, err
			}
			if user != nil {
				user.WechatBound = true
			}
			return user, nil
		}
	}
	user, err := s.users.GetByOIDCSubject(ctx, "wechat:"+openID)
	if err != nil || user == nil {
		return user, err
	}
	user.WechatBound = true
	if s.identities != nil {
		_ = s.identities.Create(ctx, &entities.UserIdentityBinding{
			ID:        uuid.NewString(),
			UserID:    user.ID,
			Provider:  "wechat",
			Subject:   openID,
			CreatedAt: time.Now().UTC(),
		})
	}
	return user, nil
}

func (s *Service) createFirstWechatUser(ctx context.Context, session WechatSession) (*entities.User, error) {
	openID := strings.TrimSpace(session.OpenID)
	subject := "wechat:" + openID
	now := time.Now().UTC()
	u := &entities.User{
		ID:           uuid.NewString(),
		Status:       "active",
		Email:        generatedWechatEmail(openID),
		Nickname:     wechatNickname(session),
		Role:         roleOwner,
		AuthProvider: "wechat",
		OIDCSubject:  stringPtr(subject),
		CreatedAt:    now,
		WechatBound:  true,
	}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, err
	}
	if s.identities != nil {
		if err := s.identities.Create(ctx, &entities.UserIdentityBinding{
			ID:        uuid.NewString(),
			UserID:    u.ID,
			Provider:  "wechat",
			Subject:   openID,
			CreatedAt: now,
		}); err != nil {
			return nil, err
		}
	}
	return u, nil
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

func (s *Service) issueAuthResult(ctx context.Context, u *entities.User) (*AuthResult, error) {
	if u != nil && !u.WechatBound {
		u.WechatBound = s.isWechatBound(ctx, u)
	}
	res := &AuthResult{User: buildCurrentUser(u)}
	if s.tokens == nil {
		return res, nil
	}
	access, accessExp, refresh, refreshExp, err := issueTokens(s.tokens, u.ID)
	if err != nil {
		return nil, err
	}
	res.AccessToken, res.AccessTokenExpires = access, int64(accessExp.Seconds())
	res.RefreshToken, res.RefreshTokenExpires = refresh, int64(refreshExp.Seconds())
	return res, nil
}

func (s *Service) isWechatBound(ctx context.Context, u *entities.User) bool {
	if u == nil {
		return false
	}
	if u.WechatBound || strings.TrimSpace(u.AuthProvider) == "wechat" || hasWechatSubject(u.OIDCSubject) {
		return true
	}
	if s.identities == nil || strings.TrimSpace(u.ID) == "" {
		return false
	}
	binding, err := s.identities.GetByUserProvider(ctx, u.ID, "wechat")
	return err == nil && binding != nil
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
		WechatBound:  u.WechatBound || strings.TrimSpace(u.AuthProvider) == "wechat" || hasWechatSubject(u.OIDCSubject),
		CreatedAt:    u.CreatedAt.Format(time.RFC3339),
	}
}

func hasWechatSubject(subject *string) bool {
	return strings.HasPrefix(strings.TrimSpace(stringValue(subject)), "wechat:")
}

func wechatNickname(session WechatSession) string {
	if strings.TrimSpace(session.UnionID) != "" {
		return "微信用户-" + shortExternalID(session.UnionID)
	}
	return "微信用户-" + shortExternalID(session.OpenID)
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

func issueTokens(tokens TokenIssuer, userID string) (access string, accessTTL time.Duration, refresh string, refreshTTL time.Duration, err error) {
	accessTTL = tokens.AccessTokenTTL()
	refreshTTL = tokens.RefreshTokenTTL()
	access, err = tokens.SignAccessToken(userID)
	if err != nil {
		return
	}
	refresh, err = tokens.SignRefreshToken(userID)
	return
}
