package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	jwt "github.com/iwen-conf/utils-pkg/jwt"
	"golang.org/x/crypto/bcrypt"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

type Service struct {
	users repositories.UserRepository
	tm    *jwt.TokenManager
}

const (
	roleOwner          = "owner"
	roleWarehouseClerk = "warehouse_clerk"
)

func NewService(users repositories.UserRepository) Contract {
	return &Service{users: users}
}

func (s *Service) WithTokenManager(tm *jwt.TokenManager) *Service { s.tm = tm; return s }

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
		role, err := s.nextDefaultRole(ctx)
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
			AuthProvider: "oidc",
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

	if nick == "" {
		nick = strings.TrimSpace(u.Nickname)
	}
	if nick == "" {
		nick = localNickname(email)
	}
	if strings.TrimSpace(u.Status) == "" {
		u.Status = "active"
	}
	u.Email = email
	u.Nickname = nick
	u.AuthProvider = "oidc"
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

func (s *Service) issueAuthResult(u *entities.User) (*AuthResult, error) {
	res := &AuthResult{User: buildCurrentUser(u)}
	if s.tm == nil {
		return res, nil
	}
	access, accessExp, refresh, refreshExp, err := issueTokens(s.tm, u.ID)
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

func issueTokens(tm *jwt.TokenManager, userID string) (access string, accessTTL time.Duration, refresh string, refreshTTL time.Duration, err error) {
	accessTTL = 1 * time.Hour
	refreshTTL = 30 * 24 * time.Hour
	access, err = tm.GenerateToken(userID, &jwt.TokenOptions{TokenType: jwt.AccessToken})
	if err != nil {
		return
	}
	refresh, err = tm.GenerateToken(userID, &jwt.TokenOptions{TokenType: jwt.RefreshToken})
	return
}
