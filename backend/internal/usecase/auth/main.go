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
	// 1. 返回“auth.New”的业务处理结果
	return &Service{users: users}
}

func (s *Service) WithTokenIssuer(tokens TokenIssuer) *Service {
	// 1. 在“auth.WithTokenIssuer”中计算并保存业务中间结果
	s.tokens = tokens
	// 2. 返回“auth.WithTokenIssuer”的业务处理结果
	return s
}

func (s *Service) WithUserIdentityBindings(identities repositories.UserIdentityBinding) *Service {
	// 1. 在“auth.WithUserIdentityBindings”中计算并保存业务中间结果
	s.identities = identities
	// 2. 返回“auth.WithUserIdentityBindings”的业务处理结果
	return s
}

func (s *Service) WithWechatCodeExchanger(exchanger WechatCodeExchanger) *Service {
	// 1. 在“auth.WithWechatCodeExchanger”中计算并保存业务中间结果
	s.wechatExchange = exchanger
	// 2. 返回“auth.WithWechatCodeExchanger”的业务处理结果
	return s
}

func (s *Service) Register(ctx context.Context, p RegisterParams) (*AuthResult, error) {
	// 1. 调用“normalizeEmail”获取或更新“auth.Register”的业务数据
	email := normalizeEmail(p.Email)
	// 2. 调用“strings.TrimSpace”获取或更新“auth.Register”的业务数据
	nick := strings.TrimSpace(p.Nickname)
	// 3. 调用“errors.New”校验“auth.Register”的业务前置条件或分支条件
	if email == "" || p.Password == "" {
		return nil, errors.New("INVALID_REQUEST_BODY")
	}
	// 4. 在“auth.Register”中校验业务分支条件
	if nick == "" {
		nick = "user"
	}
	// 5. 调用“strings.Contains”校验“auth.Register”的业务前置条件或分支条件
	if !strings.Contains(email, "@") {
		return nil, errors.New("INVALID_EMAIL")
	}
	// 6. 调用“len”校验“auth.Register”的业务前置条件或分支条件
	if len(p.Password) < 8 {
		return nil, errors.New("INVALID_PASSWORD")
	}

	// 7. 调用“s.users.GetByEmail”校验“auth.Register”的业务前置条件或分支条件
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

	// 8. 调用“hashPassword”获取或更新“auth.Register”的业务数据
	hash, err := hashPassword(p.Password)
	// 9. 在“auth.Register”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 10. 调用“s.users.Count”获取或更新“auth.Register”的业务数据
	totalUsers, err := s.users.Count(ctx)
	// 11. 在“auth.Register”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 12. 在“auth.Register”中计算并保存业务中间结果
	role := roleWarehouseClerk
	// 13. 在“auth.Register”中校验业务分支条件
	if totalUsers == 0 {
		role = roleOwner
	}
	// 14. 调用“UTC”获取或更新“auth.Register”的业务数据
	now := time.Now().UTC()
	// 15. 调用“uuid.NewString”获取或更新“auth.Register”的业务数据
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
	// 16. 调用“s.users.Create”校验“auth.Register”的业务前置条件或分支条件
	if err := s.users.Create(ctx, u); err != nil {
		return nil, err
	}

	// 17. 调用“s.issueAuthResult”生成并返回“auth.Register”的业务处理结果
	return s.issueAuthResult(ctx, u)
}

func (s *Service) Login(ctx context.Context, p LoginParams) (*AuthResult, error) {
	// 1. 调用“normalizeEmail”获取或更新“auth.Login”的业务数据
	email := normalizeEmail(p.Email)
	// 2. 调用“errors.New”校验“auth.Login”的业务前置条件或分支条件
	if email == "" || p.Password == "" {
		return nil, errors.New("INVALID_REQUEST_BODY")
	}
	// 3. 调用“s.users.GetByEmail”获取或更新“auth.Login”的业务数据
	u, err := s.users.GetByEmail(ctx, email)
	// 4. 在“auth.Login”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“errors.New”校验“auth.Login”的业务前置条件或分支条件
	if u == nil {
		return nil, errors.New("INVALID_CREDENTIALS")
	}
	// 6. 调用“strings.TrimSpace”校验“auth.Login”的业务前置条件或分支条件
	if strings.TrimSpace(u.Status) != "" && strings.TrimSpace(u.Status) != "active" {
		return nil, errors.New("ACCOUNT_INACTIVE")
	}
	// 7. 调用“strings.TrimSpace”校验“auth.Login”的业务前置条件或分支条件
	if strings.TrimSpace(u.PasswordHash) == "" {
		return nil, errors.New("INVALID_CREDENTIALS")
	}
	// 8. 调用“bcrypt.CompareHashAndPassword”校验“auth.Login”的业务前置条件或分支条件
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(p.Password)); err != nil {
		return nil, errors.New("INVALID_CREDENTIALS")
	}

	// 9. 调用“s.issueAuthResult”生成并返回“auth.Login”的业务处理结果
	return s.issueAuthResult(ctx, u)
}

func (s *Service) LoginWithWechatCode(ctx context.Context, p WechatLoginParams) (*AuthResult, error) {
	// 1. 调用“s.exchangeWechatCode”获取或更新“auth.LoginWithWechatCode”的业务数据
	session, err := s.exchangeWechatCode(ctx, p)
	// 2. 在“auth.LoginWithWechatCode”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“s.loginWithWechatSession”生成并返回“auth.LoginWithWechatCode”的业务处理结果
	return s.loginWithWechatSession(ctx, session)
}

func (s *Service) BindWechatCode(ctx context.Context, userID string, p WechatLoginParams) (*AuthResult, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“auth.BindWechatCode”的业务数据
	userID = strings.TrimSpace(userID)
	// 2. 调用“errors.New”校验“auth.BindWechatCode”的业务前置条件或分支条件
	if userID == "" {
		return nil, errors.New("INVALID_REQUEST_BODY")
	}
	// 3. 调用“s.exchangeWechatCode”获取或更新“auth.BindWechatCode”的业务数据
	session, err := s.exchangeWechatCode(ctx, p)
	// 4. 在“auth.BindWechatCode”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“s.bindWechatSession”生成并返回“auth.BindWechatCode”的业务处理结果
	return s.bindWechatSession(ctx, userID, session)
}

func (s *Service) exchangeWechatCode(ctx context.Context, p WechatLoginParams) (WechatSession, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“auth.exchangeWechatCode”的业务数据
	code := strings.TrimSpace(p.Code)
	// 2. 调用“errors.New”校验“auth.exchangeWechatCode”的业务前置条件或分支条件
	if code == "" {
		return WechatSession{}, errors.New("INVALID_REQUEST_BODY")
	}
	// 3. 调用“s.wechatExchange.Enabled”校验“auth.exchangeWechatCode”的业务前置条件或分支条件
	if s.wechatExchange == nil || !s.wechatExchange.Enabled() {
		return WechatSession{}, errors.New("WECHAT_LOGIN_DISABLED")
	}
	// 4. 调用“s.wechatExchange.ExchangeCode”获取或更新“auth.exchangeWechatCode”的业务数据
	session, err := s.wechatExchange.ExchangeCode(ctx, code)
	// 5. 调用“errors.Is”校验“auth.exchangeWechatCode”的业务前置条件或分支条件
	if err != nil {
		if errors.Is(err, ErrWechatLoginDisabled) {
			return WechatSession{}, errors.New("WECHAT_LOGIN_DISABLED")
		}
		if err.Error() == "INVALID_WECHAT_CODE" {
			return WechatSession{}, errors.New("INVALID_REQUEST_BODY")
		}
		return WechatSession{}, err
	}
	// 6. 调用“strings.TrimSpace”获取或更新“auth.exchangeWechatCode”的业务数据
	openID := strings.TrimSpace(session.OpenID)
	// 7. 调用“errors.New”校验“auth.exchangeWechatCode”的业务前置条件或分支条件
	if openID == "" {
		return WechatSession{}, errors.New("INVALID_WECHAT_SESSION")
	}
	// 8. 在“auth.exchangeWechatCode”中计算并保存业务中间结果
	session.OpenID = openID
	// 9. 调用“strings.TrimSpace”获取或更新“auth.exchangeWechatCode”的业务数据
	session.UnionID = strings.TrimSpace(session.UnionID)
	// 10. 返回“auth.exchangeWechatCode”的业务处理结果
	return session, nil
}

func (s *Service) loginWithWechatSession(ctx context.Context, session WechatSession) (*AuthResult, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“auth.loginWithWechatSession”的业务数据
	openID := strings.TrimSpace(session.OpenID)
	// 2. 调用“errors.New”校验“auth.loginWithWechatSession”的业务前置条件或分支条件
	if openID == "" {
		return nil, errors.New("INVALID_WECHAT_SESSION")
	}
	// 3. 调用“s.getUserByWechatOpenID”获取或更新“auth.loginWithWechatSession”的业务数据
	u, err := s.getUserByWechatOpenID(ctx, openID)
	// 4. 在“auth.loginWithWechatSession”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“s.users.Count”校验“auth.loginWithWechatSession”的业务前置条件或分支条件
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
	// 6. 调用“strings.TrimSpace”校验“auth.loginWithWechatSession”的业务前置条件或分支条件
	if strings.TrimSpace(u.Status) != "" && strings.TrimSpace(u.Status) != "active" {
		return nil, errors.New("ACCOUNT_INACTIVE")
	}
	// 7. 在“auth.loginWithWechatSession”中计算并保存业务中间结果
	u.WechatBound = true
	// 8. 调用“s.issueAuthResult”生成并返回“auth.loginWithWechatSession”的业务处理结果
	return s.issueAuthResult(ctx, u)
}

func (s *Service) bindWechatSession(ctx context.Context, userID string, session WechatSession) (*AuthResult, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“auth.bindWechatSession”的业务数据
	openID := strings.TrimSpace(session.OpenID)
	// 2. 调用“errors.New”校验“auth.bindWechatSession”的业务前置条件或分支条件
	if openID == "" {
		return nil, errors.New("INVALID_WECHAT_SESSION")
	}
	// 3. 调用“s.users.GetByID”获取或更新“auth.bindWechatSession”的业务数据
	current, err := s.users.GetByID(ctx, userID)
	// 4. 在“auth.bindWechatSession”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“errors.New”校验“auth.bindWechatSession”的业务前置条件或分支条件
	if current == nil {
		return nil, errors.New("INVALID_USER")
	}
	// 6. 调用“strings.TrimSpace”校验“auth.bindWechatSession”的业务前置条件或分支条件
	if strings.TrimSpace(current.Status) != "" && strings.TrimSpace(current.Status) != "active" {
		return nil, errors.New("ACCOUNT_INACTIVE")
	}

	// 7. 调用“s.getUserByWechatOpenID”获取或更新“auth.bindWechatSession”的业务数据
	boundUser, err := s.getUserByWechatOpenID(ctx, openID)
	// 8. 在“auth.bindWechatSession”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 9. 调用“errors.New”校验“auth.bindWechatSession”的业务前置条件或分支条件
	if boundUser != nil {
		if boundUser.ID != current.ID {
			return nil, errors.New("WECHAT_ALREADY_BOUND")
		}
		current.WechatBound = true
		return s.issueAuthResult(ctx, current)
	}

	// 10. 调用“s.identities.GetByUserProvider”校验“auth.bindWechatSession”的业务前置条件或分支条件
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

	// 11. 在“auth.bindWechatSession”中计算并保存业务中间结果
	current.WechatBound = true
	// 12. 调用“s.issueAuthResult”生成并返回“auth.bindWechatSession”的业务处理结果
	return s.issueAuthResult(ctx, current)
}

func (s *Service) SyncOIDCUser(ctx context.Context, profile OIDCProfile) (*AuthResult, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“auth.SyncOIDCUser”的业务数据
	subject := strings.TrimSpace(profile.Subject)
	// 2. 调用“errors.New”校验“auth.SyncOIDCUser”的业务前置条件或分支条件
	if subject == "" {
		return nil, errors.New("INVALID_OIDC_PROFILE")
	}

	// 3. 调用“normalizeEmail”获取或更新“auth.SyncOIDCUser”的业务数据
	email := normalizeEmail(profile.Email)
	// 4. 在“auth.SyncOIDCUser”中校验业务分支条件
	if email == "" {
		email = subject + "@oidc.local"
	}
	// 5. 调用“strings.TrimSpace”获取或更新“auth.SyncOIDCUser”的业务数据
	nick := strings.TrimSpace(profile.Name)
	// 6. 调用“localNickname”校验“auth.SyncOIDCUser”的业务前置条件或分支条件
	if nick == "" {
		nick = localNickname(email)
	}

	// 7. 调用“s.syncExternalUser”生成并返回“auth.SyncOIDCUser”的业务处理结果
	return s.syncExternalUser(ctx, externalUserProfile{
		Subject:      subject,
		Email:        email,
		Nickname:     nick,
		AuthProvider: "oidc",
	})
}

func (s *Service) BindOIDCProfile(ctx context.Context, userID string, profile OIDCProfile) (*AuthResult, error) {
	userID = strings.TrimSpace(userID)
	subject := strings.TrimSpace(profile.Subject)
	if userID == "" || subject == "" {
		return nil, errors.New("INVALID_REQUEST_BODY")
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

	boundUser, err := s.users.GetByOIDCSubject(ctx, subject)
	if err != nil {
		return nil, err
	}
	if boundUser != nil && boundUser.ID != current.ID {
		return nil, errors.New("OIDC_ALREADY_BOUND")
	}

	if s.identities != nil {
		binding, err := s.identities.GetByProviderSubject(ctx, "oidc", subject)
		if err != nil {
			return nil, err
		}
		if binding != nil && strings.TrimSpace(binding.UserID) != current.ID {
			return nil, errors.New("OIDC_ALREADY_BOUND")
		}

		existing, err := s.identities.GetByUserProvider(ctx, current.ID, "oidc")
		if err != nil {
			return nil, err
		}
		if existing != nil && strings.TrimSpace(existing.Subject) != subject {
			return nil, errors.New("OIDC_ACCOUNT_HAS_BINDING")
		}
		if existing == nil {
			if err := s.identities.Create(ctx, &entities.UserIdentityBinding{
				ID:        uuid.NewString(),
				UserID:    current.ID,
				Provider:  "oidc",
				Subject:   subject,
				CreatedAt: time.Now().UTC(),
			}); err != nil {
				return nil, err
			}
		}
	} else if strings.TrimSpace(stringValue(current.OIDCSubject)) != "" && strings.TrimSpace(stringValue(current.OIDCSubject)) != subject {
		return nil, errors.New("OIDC_ACCOUNT_HAS_BINDING")
	}

	current.AuthProvider = "oidc"
	current.OIDCSubject = stringPtr(subject)
	if err := s.users.Update(ctx, current); err != nil {
		return nil, err
	}
	return s.issueAuthResult(ctx, current)
}

func (s *Service) SyncOnePassKeyUser(ctx context.Context, identity OnePassKeyIdentity) (*AuthResult, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“auth.SyncOnePassKeyUser”的业务数据
	userID := strings.TrimSpace(identity.UserID)
	// 2. 调用“errors.New”校验“auth.SyncOnePassKeyUser”的业务前置条件或分支条件
	if userID == "" {
		return nil, errors.New("INVALID_ONEPASSKEY_IDENTITY")
	}

	// 3. 调用“normalizeOnePassKeyConfig”获取或更新“auth.SyncOnePassKeyUser”的业务数据
	cfg := normalizeOnePassKeyConfig(identity.Config)
	// 4. 在“auth.SyncOnePassKeyUser”中计算并保存业务中间结果
	roleHint := cfg.NormalRole
	// 5. 调用“isOnePassKeyAdmin”校验“auth.SyncOnePassKeyUser”的业务前置条件或分支条件
	if isOnePassKeyAdmin(identity.UserRole) {
		roleHint = cfg.AdminRole
	}

	// 6. 调用“s.syncExternalUser”生成并返回“auth.SyncOnePassKeyUser”的业务处理结果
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
	// 1. 调用“strings.TrimSpace”获取或更新“auth.syncExternalUser”的业务数据
	subject := strings.TrimSpace(p.Subject)
	// 2. 调用“normalizeEmail”获取或更新“auth.syncExternalUser”的业务数据
	email := normalizeEmail(p.Email)
	// 3. 调用“strings.TrimSpace”获取或更新“auth.syncExternalUser”的业务数据
	nick := strings.TrimSpace(p.Nickname)
	// 4. 调用“localNickname”校验“auth.syncExternalUser”的业务前置条件或分支条件
	if nick == "" {
		nick = localNickname(email)
	}

	var u *entities.User
	if s.identities != nil && strings.TrimSpace(p.AuthProvider) == "oidc" {
		binding, err := s.identities.GetByProviderSubject(ctx, "oidc", subject)
		if err != nil {
			return nil, err
		}
		if binding != nil {
			u, err = s.users.GetByID(ctx, binding.UserID)
			if err != nil {
				return nil, err
			}
		}
	}
	if u == nil {
		var err error
		// 5. 调用“s.users.GetByOIDCSubject”获取或更新“auth.syncExternalUser”的业务数据
		u, err = s.users.GetByOIDCSubject(ctx, subject)
		// 6. 在“auth.syncExternalUser”中校验业务分支条件
		if err != nil {
			return nil, err
		}
	}
	// 7. 调用“s.users.GetByEmail”校验“auth.syncExternalUser”的业务前置条件或分支条件
	if u == nil {
		var err error
		u, err = s.users.GetByEmail(ctx, email)
		if err != nil {
			return nil, err
		}
	}

	// 8. 调用“s.nextExternalRole”校验“auth.syncExternalUser”的业务前置条件或分支条件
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
		if err := s.ensureExternalIdentityBinding(ctx, u.ID, p.AuthProvider, subject); err != nil {
			return nil, err
		}
		return s.issueAuthResult(ctx, u)
	}

	// 9. 调用“strings.TrimSpace”校验“auth.syncExternalUser”的业务前置条件或分支条件
	if strings.TrimSpace(u.Status) != "" && strings.TrimSpace(u.Status) != "active" {
		return nil, errors.New("ACCOUNT_INACTIVE")
	}

	// 10. 调用“strings.TrimSpace”校验“auth.syncExternalUser”的业务前置条件或分支条件
	if strings.TrimSpace(u.Status) == "" {
		u.Status = "active"
	}
	// 11. 在“auth.syncExternalUser”中计算并保存业务中间结果
	u.Email = email
	// 12. 在“auth.syncExternalUser”中计算并保存业务中间结果
	u.Nickname = nick
	// 13. 调用“strings.TrimSpace”获取或更新“auth.syncExternalUser”的业务数据
	u.AuthProvider = strings.TrimSpace(p.AuthProvider)
	// 14. 调用“stringPtr”获取或更新“auth.syncExternalUser”的业务数据
	u.OIDCSubject = stringPtr(subject)
	// 15. 调用“s.users.Update”校验“auth.syncExternalUser”的业务前置条件或分支条件
	if err := s.users.Update(ctx, u); err != nil {
		return nil, err
	}
	if err := s.ensureExternalIdentityBinding(ctx, u.ID, p.AuthProvider, subject); err != nil {
		return nil, err
	}
	// 16. 调用“s.issueAuthResult”生成并返回“auth.syncExternalUser”的业务处理结果
	return s.issueAuthResult(ctx, u)
}

func (s *Service) ensureExternalIdentityBinding(ctx context.Context, userID, provider, subject string) error {
	userID = strings.TrimSpace(userID)
	provider = strings.TrimSpace(provider)
	subject = strings.TrimSpace(subject)
	if s.identities == nil || userID == "" || provider != "oidc" || subject == "" {
		return nil
	}
	binding, err := s.identities.GetByProviderSubject(ctx, provider, subject)
	if err != nil {
		return err
	}
	if binding != nil {
		if strings.TrimSpace(binding.UserID) != userID {
			return errors.New("OIDC_ALREADY_BOUND")
		}
		return nil
	}
	existing, err := s.identities.GetByUserProvider(ctx, userID, provider)
	if err != nil {
		return err
	}
	if existing != nil {
		if strings.TrimSpace(existing.Subject) != subject {
			return errors.New("OIDC_ACCOUNT_HAS_BINDING")
		}
		return nil
	}
	return s.identities.Create(ctx, &entities.UserIdentityBinding{
		ID:        uuid.NewString(),
		UserID:    userID,
		Provider:  provider,
		Subject:   subject,
		CreatedAt: time.Now().UTC(),
	})
}

func (s *Service) getUserByWechatOpenID(ctx context.Context, openID string) (*entities.User, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“auth.getUserByWechatOpenID”的业务数据
	openID = strings.TrimSpace(openID)
	// 2. 在“auth.getUserByWechatOpenID”中校验业务分支条件
	if openID == "" {
		return nil, nil
	}
	// 3. 调用“s.identities.GetByProviderSubject”校验“auth.getUserByWechatOpenID”的业务前置条件或分支条件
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
	// 4. 调用“s.users.GetByOIDCSubject”获取或更新“auth.getUserByWechatOpenID”的业务数据
	user, err := s.users.GetByOIDCSubject(ctx, "wechat:"+openID)
	// 5. 在“auth.getUserByWechatOpenID”中校验业务分支条件
	if err != nil || user == nil {
		return user, err
	}
	// 6. 在“auth.getUserByWechatOpenID”中计算并保存业务中间结果
	user.WechatBound = true
	// 7. 调用“s.identities.Create”校验“auth.getUserByWechatOpenID”的业务前置条件或分支条件
	if s.identities != nil {
		_ = s.identities.Create(ctx, &entities.UserIdentityBinding{
			ID:        uuid.NewString(),
			UserID:    user.ID,
			Provider:  "wechat",
			Subject:   openID,
			CreatedAt: time.Now().UTC(),
		})
	}
	// 8. 返回“auth.getUserByWechatOpenID”的业务处理结果
	return user, nil
}

func (s *Service) createFirstWechatUser(ctx context.Context, session WechatSession) (*entities.User, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“auth.createFirstWechatUser”的业务数据
	openID := strings.TrimSpace(session.OpenID)
	// 2. 在“auth.createFirstWechatUser”中计算并保存业务中间结果
	subject := "wechat:" + openID
	// 3. 调用“UTC”获取或更新“auth.createFirstWechatUser”的业务数据
	now := time.Now().UTC()
	// 4. 调用“uuid.NewString”获取或更新“auth.createFirstWechatUser”的业务数据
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
	// 5. 调用“s.users.Create”校验“auth.createFirstWechatUser”的业务前置条件或分支条件
	if err := s.users.Create(ctx, u); err != nil {
		return nil, err
	}
	// 6. 调用“s.identities.Create”校验“auth.createFirstWechatUser”的业务前置条件或分支条件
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
	// 7. 返回“auth.createFirstWechatUser”的业务处理结果
	return u, nil
}

func (s *Service) nextDefaultRole(ctx context.Context) (string, error) {
	// 1. 调用“s.users.Count”获取或更新“auth.nextDefaultRole”的业务数据
	totalUsers, err := s.users.Count(ctx)
	// 2. 在“auth.nextDefaultRole”中校验业务分支条件
	if err != nil {
		return "", err
	}
	// 3. 在“auth.nextDefaultRole”中计算并保存业务中间结果
	role := roleWarehouseClerk
	// 4. 在“auth.nextDefaultRole”中校验业务分支条件
	if totalUsers == 0 {
		role = roleOwner
	}
	// 5. 返回“auth.nextDefaultRole”的业务处理结果
	return role, nil
}

func (s *Service) nextExternalRole(ctx context.Context, roleHint, firstRole string) (string, error) {
	// 1. 调用“s.users.Count”获取或更新“auth.nextExternalRole”的业务数据
	totalUsers, err := s.users.Count(ctx)
	// 2. 在“auth.nextExternalRole”中校验业务分支条件
	if err != nil {
		return "", err
	}
	// 3. 调用“strings.TrimSpace”校验“auth.nextExternalRole”的业务前置条件或分支条件
	if totalUsers == 0 {
		if role := strings.TrimSpace(firstRole); role != "" {
			return role, nil
		}
		return roleOwner, nil
	}
	// 4. 调用“strings.TrimSpace”校验“auth.nextExternalRole”的业务前置条件或分支条件
	if role := strings.TrimSpace(roleHint); role != "" {
		return role, nil
	}
	// 5. 返回“auth.nextExternalRole”的业务处理结果
	return roleWarehouseClerk, nil
}

func (s *Service) issueAuthResult(ctx context.Context, u *entities.User) (*AuthResult, error) {
	// 1. 调用“s.isWechatBound”校验“auth.issueAuthResult”的业务前置条件或分支条件
	if u != nil && !u.WechatBound {
		u.WechatBound = s.isWechatBound(ctx, u)
	}
	// 2. 调用“buildCurrentUser”获取或更新“auth.issueAuthResult”的业务数据
	res := &AuthResult{User: buildCurrentUser(u)}
	// 3. 在“auth.issueAuthResult”中校验业务分支条件
	if s.tokens == nil {
		return res, nil
	}
	// 4. 调用“issueTokens”获取或更新“auth.issueAuthResult”的业务数据
	access, accessExp, refresh, refreshExp, err := issueTokens(s.tokens, u.ID)
	// 5. 在“auth.issueAuthResult”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 6. 调用“int64”获取或更新“auth.issueAuthResult”的业务数据
	res.AccessToken, res.AccessTokenExpires = access, int64(accessExp.Seconds())
	// 7. 调用“int64”获取或更新“auth.issueAuthResult”的业务数据
	res.RefreshToken, res.RefreshTokenExpires = refresh, int64(refreshExp.Seconds())
	// 8. 返回“auth.issueAuthResult”的业务处理结果
	return res, nil
}

func (s *Service) isWechatBound(ctx context.Context, u *entities.User) bool {
	// 1. 在“auth.isWechatBound”中校验业务分支条件
	if u == nil {
		return false
	}
	// 2. 调用“strings.TrimSpace”校验“auth.isWechatBound”的业务前置条件或分支条件
	if u.WechatBound || strings.TrimSpace(u.AuthProvider) == "wechat" || hasWechatSubject(u.OIDCSubject) {
		return true
	}
	// 3. 调用“strings.TrimSpace”校验“auth.isWechatBound”的业务前置条件或分支条件
	if s.identities == nil || strings.TrimSpace(u.ID) == "" {
		return false
	}
	// 4. 调用“s.identities.GetByUserProvider”获取或更新“auth.isWechatBound”的业务数据
	binding, err := s.identities.GetByUserProvider(ctx, u.ID, "wechat")
	// 5. 返回“auth.isWechatBound”的业务处理结果
	return err == nil && binding != nil
}

func buildCurrentUser(u *entities.User) CurrentUser {
	// 1. 在“auth.buildCurrentUser”中校验业务分支条件
	if u == nil {
		return CurrentUser{}
	}
	// 2. 调用“stringValue”生成并返回“auth.buildCurrentUser”的业务处理结果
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
	// 1. 调用“strings.HasPrefix”生成并返回“auth.hasWechatSubject”的业务处理结果
	return strings.HasPrefix(strings.TrimSpace(stringValue(subject)), "wechat:")
}

func wechatNickname(session WechatSession) string {
	// 1. 调用“strings.TrimSpace”校验“auth.wechatNickname”的业务前置条件或分支条件
	if strings.TrimSpace(session.UnionID) != "" {
		return "微信用户-" + shortExternalID(session.UnionID)
	}
	// 2. 调用“shortExternalID”生成并返回“auth.wechatNickname”的业务处理结果
	return "微信用户-" + shortExternalID(session.OpenID)
}

func normalizeEmail(raw string) string {
	// 1. 调用“strings.TrimSpace”生成并返回“auth.normalizeEmail”的业务处理结果
	return strings.TrimSpace(strings.ToLower(raw))
}

func localNickname(email string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“auth.localNickname”的业务数据
	prefix := strings.TrimSpace(strings.SplitN(email, "@", 2)[0])
	// 2. 在“auth.localNickname”中校验业务分支条件
	if prefix != "" {
		return prefix
	}
	// 3. 返回“auth.localNickname”的业务处理结果
	return "user"
}

func generatedOnePassKeyEmail(userID, domain string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“auth.generatedOnePassKeyEmail”的业务数据
	userID = strings.TrimSpace(userID)
	// 2. 调用“strings.TrimSpace”获取或更新“auth.generatedOnePassKeyEmail”的业务数据
	domain = strings.TrimSpace(domain)
	// 3. 在“auth.generatedOnePassKeyEmail”中校验业务分支条件
	if domain == "" {
		domain = "onepasskey.local"
	}
	// 4. 在“auth.generatedOnePassKeyEmail”中校验业务分支条件
	if userID == "" {
		return "user@" + domain
	}
	// 5. 调用“onePassKeyEmailLocalPart”生成并返回“auth.generatedOnePassKeyEmail”的业务处理结果
	return onePassKeyEmailLocalPart(userID) + "@" + domain
}

func isOnePassKeyAdmin(role string) bool {
	// 1. 调用“strings.EqualFold”生成并返回“auth.isOnePassKeyAdmin”的业务处理结果
	return strings.EqualFold(strings.TrimSpace(role), "ADMIN")
}

func normalizeOnePassKeyConfig(cfg OnePassKeyConfig) OnePassKeyConfig {
	// 1. 调用“strings.TrimSpace”获取或更新“auth.normalizeOnePassKeyConfig”的业务数据
	cfg.SubjectPrefix = strings.TrimSpace(cfg.SubjectPrefix)
	// 2. 调用“strings.ToLower”获取或更新“auth.normalizeOnePassKeyConfig”的业务数据
	cfg.EmailDomain = strings.ToLower(strings.TrimSpace(cfg.EmailDomain))
	// 3. 调用“strings.TrimSpace”获取或更新“auth.normalizeOnePassKeyConfig”的业务数据
	cfg.AdminRole = strings.TrimSpace(cfg.AdminRole)
	// 4. 调用“strings.TrimSpace”获取或更新“auth.normalizeOnePassKeyConfig”的业务数据
	cfg.NormalRole = strings.TrimSpace(cfg.NormalRole)
	// 5. 调用“strings.TrimSpace”获取或更新“auth.normalizeOnePassKeyConfig”的业务数据
	cfg.FirstUserRole = strings.TrimSpace(cfg.FirstUserRole)
	// 6. 在“auth.normalizeOnePassKeyConfig”中校验业务分支条件
	if cfg.SubjectPrefix == "" {
		cfg.SubjectPrefix = "onepasskey:"
	}
	// 7. 在“auth.normalizeOnePassKeyConfig”中校验业务分支条件
	if cfg.EmailDomain == "" {
		cfg.EmailDomain = "onepasskey.local"
	}
	// 8. 在“auth.normalizeOnePassKeyConfig”中校验业务分支条件
	if cfg.AdminRole == "" {
		cfg.AdminRole = "admin"
	}
	// 9. 在“auth.normalizeOnePassKeyConfig”中校验业务分支条件
	if cfg.NormalRole == "" {
		cfg.NormalRole = roleWarehouseClerk
	}
	// 10. 在“auth.normalizeOnePassKeyConfig”中校验业务分支条件
	if cfg.FirstUserRole == "" {
		cfg.FirstUserRole = roleOwner
	}
	// 11. 返回“auth.normalizeOnePassKeyConfig”的业务处理结果
	return cfg
}

func onePassKeyEmailLocalPart(userID string) string {
	// 1. 调用“strings.ToLower”获取或更新“auth.onePassKeyEmailLocalPart”的业务数据
	userID = strings.ToLower(strings.TrimSpace(userID))
	// 2. 在“auth.onePassKeyEmailLocalPart”中声明业务处理所需数据
	var b strings.Builder
	// 3. 调用“b.WriteRune”遍历并处理“auth.onePassKeyEmailLocalPart”的业务数据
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
	// 4. 调用“strings.Trim”获取或更新“auth.onePassKeyEmailLocalPart”的业务数据
	value := strings.Trim(b.String(), ".-_")
	// 5. 在“auth.onePassKeyEmailLocalPart”中校验业务分支条件
	if value == "" {
		return "user"
	}
	// 6. 返回“auth.onePassKeyEmailLocalPart”的业务处理结果
	return value
}

func generatedWechatEmail(openID string) string {
	// 1. 调用“safeExternalLocalPart”获取或更新“auth.generatedWechatEmail”的业务数据
	local := safeExternalLocalPart(openID)
	// 2. 在“auth.generatedWechatEmail”中校验业务分支条件
	if local == "" {
		local = "user"
	}
	// 3. 返回“auth.generatedWechatEmail”的业务处理结果
	return local + "@wechat.local"
}

func shortExternalID(value string) string {
	// 1. 调用“safeExternalLocalPart”获取或更新“auth.shortExternalID”的业务数据
	value = safeExternalLocalPart(value)
	// 2. 调用“len”校验“auth.shortExternalID”的业务前置条件或分支条件
	if len(value) > 8 {
		return value[:8]
	}
	// 3. 返回“auth.shortExternalID”的业务处理结果
	return value
}

func safeExternalLocalPart(value string) string {
	// 1. 调用“strings.ToLower”获取或更新“auth.safeExternalLocalPart”的业务数据
	value = strings.ToLower(strings.TrimSpace(value))
	// 2. 在“auth.safeExternalLocalPart”中声明业务处理所需数据
	var b strings.Builder
	// 3. 调用“b.WriteRune”遍历并处理“auth.safeExternalLocalPart”的业务数据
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
	// 4. 调用“strings.Trim”生成并返回“auth.safeExternalLocalPart”的业务处理结果
	return strings.Trim(b.String(), ".-_")
}

func hasOIDCBinding(u *entities.User) bool {
	// 1. 调用“strings.TrimSpace”生成并返回“auth.hasOIDCBinding”的业务处理结果
	return strings.TrimSpace(stringValue(u.OIDCSubject)) != ""
}

func stringPtr(value string) *string {
	// 1. 调用“strings.TrimSpace”获取或更新“auth.stringPtr”的业务数据
	value = strings.TrimSpace(value)
	// 2. 在“auth.stringPtr”中校验业务分支条件
	if value == "" {
		return nil
	}
	// 3. 返回“auth.stringPtr”的业务处理结果
	return &value
}

func stringValue(value *string) string {
	// 1. 在“auth.stringValue”中校验业务分支条件
	if value == nil {
		return ""
	}
	// 2. 调用“strings.TrimSpace”生成并返回“auth.stringValue”的业务处理结果
	return strings.TrimSpace(*value)
}

func hashPassword(p string) (string, error) {
	// 1. 调用“bcrypt.GenerateFromPassword”获取或更新“auth.hashPassword”的业务数据
	b, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	// 2. 在“auth.hashPassword”中校验业务分支条件
	if err != nil {
		return "", err
	}
	// 3. 调用“string”生成并返回“auth.hashPassword”的业务处理结果
	return string(b), nil
}

func issueTokens(tokens TokenIssuer, userID string) (access string, accessTTL time.Duration, refresh string, refreshTTL time.Duration, err error) {
	// 1. 调用“tokens.AccessTokenTTL”获取或更新“auth.issueTokens”的业务数据
	accessTTL = tokens.AccessTokenTTL()
	// 2. 调用“tokens.RefreshTokenTTL”获取或更新“auth.issueTokens”的业务数据
	refreshTTL = tokens.RefreshTokenTTL()
	// 3. 调用“tokens.SignAccessToken”获取或更新“auth.issueTokens”的业务数据
	access, err = tokens.SignAccessToken(userID)
	// 4. 在“auth.issueTokens”中校验业务分支条件
	if err != nil {
		return
	}
	// 5. 调用“tokens.SignRefreshToken”获取或更新“auth.issueTokens”的业务数据
	refresh, err = tokens.SignRefreshToken(userID)
	// 6. 返回“auth.issueTokens”的业务处理结果
	return
}
