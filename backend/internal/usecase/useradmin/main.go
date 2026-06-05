package useradmin

import (
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"context"
	"errors"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var allowedRoles = map[string]struct{}{
	"owner":             {},
	"admin":             {},
	"buyer":             {},
	"seller":            {},
	"warehouse_clerk":   {},
	"auditor":           {},
	"product_lead":      {},
	"operations_lead":   {},
	"supply_chain_lead": {},
	"store_manager":     {},
	"store_clerk":       {},
}

var allowedStatuses = map[string]struct{}{
	"active":   {},
	"inactive": {},
}

type Service struct {
	users  repositories.User
	stores repositories.Store
	db     *gorm.DB
}

func NewService(users repositories.User) Contract {
	return &Service{users: users}
}

func (s *Service) WithDB(db *gorm.DB) *Service {
	s.db = db
	return s
}

func (s *Service) WithStores(stores repositories.Store) *Service {
	s.stores = stores
	return s
}

func (s *Service) GetCurrentUser(ctx context.Context, userID string) (*entities.User, error) {
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	return s.users.GetByID(ctx, strings.TrimSpace(userID))
}

func (s *Service) GetCurrentUserScope(ctx context.Context, scope *authdomain.ActorScope) (*CurrentUserScope, error) {
	if scope == nil {
		return &CurrentUserScope{
			Mode:       string(authdomain.ScopeModeOrg),
			StoreIDs:   []string{},
			OrgNodeIDs: []string{},
			Stores:     []CurrentUserScopeStoreItem{},
		}, nil
	}
	if s.stores == nil {
		return nil, errors.New("nil stores repo")
	}

	var (
		stores []entities.Store
		err    error
	)
	switch scope.Mode {
	case authdomain.ScopeModeGlobal:
		stores, err = s.stores.List(ctx)
	default:
		stores, err = s.stores.ListByIDs(ctx, scope.StoreIDs)
	}
	if err != nil {
		return nil, err
	}

	return &CurrentUserScope{
		Mode:       string(scope.Mode),
		BaseRole:   strings.TrimSpace(scope.BaseRole),
		StoreIDs:   append([]string(nil), scope.StoreIDs...),
		OrgNodeIDs: append([]string(nil), scope.OrgNodeIDs...),
		Stores:     buildCurrentUserScopeStores(stores),
	}, nil
}

func (s *Service) ListUsers(ctx context.Context, actorRole string, limit int, keyword string) ([]entities.User, error) {
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	if s.db != nil {
		if err := shared.EnsureAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), actorRole, shared.PermissionManageUsers, "owner", "admin"); err != nil {
			return nil, err
		}
	}
	return s.users.List(ctx, limit, keyword)
}

func (s *Service) CreateUser(ctx context.Context, actorID, actorRole string, p CreateUserParams) (*entities.User, error) {
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	if s.db != nil {
		if err := shared.EnsureAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), actorRole, shared.PermissionManageUsers, "owner", "admin"); err != nil {
			return nil, err
		}
	}
	email := normalizeUserEmail(p.Email)
	nickname := strings.TrimSpace(p.Nickname)
	password := strings.TrimSpace(p.Password)
	role := strings.TrimSpace(p.Role)
	if email == "" {
		return nil, errors.New("EMAIL_REQUIRED")
	}
	if !strings.Contains(email, "@") {
		return nil, errors.New("INVALID_EMAIL")
	}
	if password == "" {
		return nil, errors.New("PASSWORD_REQUIRED")
	}
	if len(password) < 8 {
		return nil, errors.New("INVALID_PASSWORD")
	}
	if role == "" {
		return nil, errors.New("ROLE_REQUIRED")
	}
	if _, ok := allowedRoles[role]; !ok {
		return nil, errors.New("INVALID_ROLE")
	}
	if role == "owner" && strings.TrimSpace(actorRole) != "owner" {
		return nil, errors.New("OWNER_ASSIGNMENT_FORBIDDEN")
	}
	if nickname == "" {
		nickname = defaultUserNickname(email)
	}
	existing, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("EMAIL_EXISTS")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	user := &entities.User{
		ID:           uuid.NewString(),
		Status:       "active",
		Email:        email,
		Nickname:     nickname,
		Role:         role,
		AuthProvider: "local",
		PasswordHash: string(hash),
		CreatedAt:    now,
	}
	if s.db != nil {
		err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Create(user).Error; err != nil {
				return err
			}
			return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), "user.created", "User", user.ID, user.Email, actorID, map[string]any{
				"email":    user.Email,
				"nickname": user.Nickname,
				"role":     user.Role,
				"status":   user.Status,
			})
		})
		if err != nil {
			return nil, err
		}
		return user, nil
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Service) UpdateUserRole(ctx context.Context, actorID, actorRole, targetID, nextRole string) (*entities.User, error) {
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	if s.db != nil {
		if err := shared.EnsureAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), actorRole, shared.PermissionManageUsers, "owner", "admin"); err != nil {
			return nil, err
		}
	}
	actorID = strings.TrimSpace(actorID)
	actorRole = strings.TrimSpace(actorRole)
	targetID = strings.TrimSpace(targetID)
	nextRole = strings.TrimSpace(nextRole)
	if targetID == "" {
		return nil, errors.New("TARGET_REQUIRED")
	}
	if nextRole == "" {
		return nil, errors.New("ROLE_REQUIRED")
	}
	if _, ok := allowedRoles[nextRole]; !ok {
		return nil, errors.New("INVALID_ROLE")
	}

	target, err := s.users.GetByID(ctx, targetID)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if actorID == target.ID && target.Role != nextRole {
		return nil, errors.New("SELF_ROLE_CHANGE_FORBIDDEN")
	}
	if nextRole == "owner" && actorRole != "owner" {
		return nil, errors.New("OWNER_ASSIGNMENT_FORBIDDEN")
	}
	if target.Role == "owner" && nextRole != "owner" {
		users, err := s.users.List(ctx, 1000, "")
		if err != nil {
			return nil, err
		}
		ownerCount := 0
		for _, user := range users {
			if strings.TrimSpace(user.Role) == "owner" {
				ownerCount++
			}
		}
		if ownerCount <= 1 {
			return nil, errors.New("LAST_OWNER")
		}
	}
	if target.Role == nextRole {
		return target, nil
	}
	if s.db != nil {
		prevRole := target.Role
		err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Model(&entities.User{}).Where("id = ?", target.ID).Update("role", nextRole).Error; err != nil {
				return err
			}
			return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), "user.role_updated", "User", target.ID, target.Email, actorID, map[string]any{
				"from_role": prevRole,
				"to_role":   nextRole,
			})
		})
		if err != nil {
			return nil, err
		}
		target.Role = nextRole
		return target, nil
	}
	if err := s.users.UpdateRole(ctx, target.ID, nextRole); err != nil {
		return nil, err
	}
	target.Role = nextRole
	return target, nil
}

func (s *Service) UpdateUserStatus(ctx context.Context, actorID, actorRole, targetID, nextStatus string) (*entities.User, error) {
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	if s.db != nil {
		if err := shared.EnsureAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), actorRole, shared.PermissionManageUsers, "owner", "admin"); err != nil {
			return nil, err
		}
	}
	actorID = strings.TrimSpace(actorID)
	actorRole = strings.TrimSpace(actorRole)
	targetID = strings.TrimSpace(targetID)
	nextStatus = strings.TrimSpace(nextStatus)
	if targetID == "" {
		return nil, errors.New("TARGET_REQUIRED")
	}
	if nextStatus == "" {
		return nil, errors.New("STATUS_REQUIRED")
	}
	if _, ok := allowedStatuses[nextStatus]; !ok {
		return nil, errors.New("INVALID_STATUS")
	}

	target, err := s.users.GetByID(ctx, targetID)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if actorID == target.ID && strings.TrimSpace(target.Status) != nextStatus {
		return nil, errors.New("SELF_STATUS_CHANGE_FORBIDDEN")
	}
	if strings.TrimSpace(target.Role) == "owner" && actorRole != "owner" && strings.TrimSpace(target.Status) != nextStatus {
		return nil, errors.New("OWNER_STATUS_CHANGE_FORBIDDEN")
	}
	if currentStatus(target.Status) == nextStatus {
		target.Status = nextStatus
		return target, nil
	}
	if strings.TrimSpace(target.Role) == "owner" && nextStatus != "active" {
		users, err := s.users.List(ctx, 1000, "")
		if err != nil {
			return nil, err
		}
		activeOwnerCount := 0
		for _, user := range users {
			if strings.TrimSpace(user.Role) == "owner" && currentStatus(user.Status) == "active" {
				activeOwnerCount++
			}
		}
		if activeOwnerCount <= 1 {
			return nil, errors.New("LAST_ACTIVE_OWNER")
		}
	}
	if s.db != nil {
		prevStatus := currentStatus(target.Status)
		err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Model(&entities.User{}).Where("id = ?", target.ID).Update("status", nextStatus).Error; err != nil {
				return err
			}
			return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), "user.status_updated", "User", target.ID, target.Email, actorID, map[string]any{
				"from_status": prevStatus,
				"to_status":   nextStatus,
			})
		})
		if err != nil {
			return nil, err
		}
		target.Status = nextStatus
		return target, nil
	}
	if err := s.users.UpdateStatus(ctx, target.ID, nextStatus); err != nil {
		return nil, err
	}
	target.Status = nextStatus
	return target, nil
}

func (s *Service) ResetUserPassword(ctx context.Context, actorID, actorRole, targetID, nextPassword string) (*entities.User, error) {
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	if s.db != nil {
		if err := shared.EnsureAdminConsolePermission(ctx, sqlitepersist.NewGormQuerier(s.db), actorRole, shared.PermissionManageUsers, "owner", "admin"); err != nil {
			return nil, err
		}
	}
	targetID = strings.TrimSpace(targetID)
	actorRole = strings.TrimSpace(actorRole)
	nextPassword = strings.TrimSpace(nextPassword)
	if targetID == "" {
		return nil, errors.New("TARGET_REQUIRED")
	}
	if nextPassword == "" {
		return nil, errors.New("PASSWORD_REQUIRED")
	}
	if len(nextPassword) < 8 {
		return nil, errors.New("INVALID_PASSWORD")
	}

	target, err := s.users.GetByID(ctx, targetID)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, errors.New("NOT_FOUND")
	}
	if strings.TrimSpace(target.Role) == "owner" && actorRole != "owner" {
		return nil, errors.New("OWNER_PASSWORD_RESET_FORBIDDEN")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(nextPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	if s.db != nil {
		err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Model(&entities.User{}).Where("id = ?", target.ID).Update("password_hash", string(hash)).Error; err != nil {
				return err
			}
			return shared.WriteAuditLog(ctx, sqlitepersist.NewGormTxQuerier(tx), "user.password_reset", "User", target.ID, target.Email, actorID, map[string]any{
				"status": target.Status,
				"role":   target.Role,
			})
		})
		if err != nil {
			return nil, err
		}
		target.PasswordHash = string(hash)
		return target, nil
	}
	if err := s.users.UpdatePassword(ctx, target.ID, string(hash)); err != nil {
		return nil, err
	}
	target.PasswordHash = string(hash)
	return target, nil
}

func currentStatus(status string) string {
	if strings.TrimSpace(status) == "" {
		return "active"
	}
	return strings.TrimSpace(status)
}

func normalizeUserEmail(raw string) string {
	return strings.TrimSpace(strings.ToLower(raw))
}

func defaultUserNickname(email string) string {
	prefix := strings.TrimSpace(strings.SplitN(email, "@", 2)[0])
	if prefix == "" {
		return "user"
	}
	return prefix
}

func buildCurrentUserScopeStores(items []entities.Store) []CurrentUserScopeStoreItem {
	stores := make([]CurrentUserScopeStoreItem, 0, len(items))
	for _, item := range items {
		name := strings.TrimSpace(item.Contact)
		if name == "" {
			name = item.ID
		}
		stores = append(stores, CurrentUserScopeStoreItem{
			ID:   item.ID,
			Name: name,
		})
	}
	return stores
}
