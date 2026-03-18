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
	email := strings.TrimSpace(strings.ToLower(p.Email))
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
		PasswordHash: hash,
		CreatedAt:    now,
	}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, err
	}

	res := &AuthResult{User: CurrentUser{
		ID: u.ID, Status: u.Status, Email: u.Email, Nickname: u.Nickname, Role: u.Role, CreatedAt: u.CreatedAt.Format(time.RFC3339),
	}}
	if s.tm != nil {
		access, accessExp, refresh, refreshExp, err := issueTokens(s.tm, u.ID)
		if err != nil {
			return nil, err
		}
		res.AccessToken, res.AccessTokenExpires = access, int64(accessExp.Seconds())
		res.RefreshToken, res.RefreshTokenExpires = refresh, int64(refreshExp.Seconds())
	}
	return res, nil
}

func (s *Service) Login(ctx context.Context, p LoginParams) (*AuthResult, error) {
	email := strings.TrimSpace(strings.ToLower(p.Email))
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
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(p.Password)); err != nil {
		return nil, errors.New("INVALID_CREDENTIALS")
	}

	res := &AuthResult{User: CurrentUser{
		ID: u.ID, Status: u.Status, Email: u.Email, Nickname: u.Nickname, Role: u.Role, CreatedAt: u.CreatedAt.Format(time.RFC3339),
	}}
	if s.tm != nil {
		access, accessExp, refresh, refreshExp, err := issueTokens(s.tm, u.ID)
		if err != nil {
			return nil, err
		}
		res.AccessToken, res.AccessTokenExpires = access, int64(accessExp.Seconds())
		res.RefreshToken, res.RefreshTokenExpires = refresh, int64(refreshExp.Seconds())
	}
	return res, nil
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
