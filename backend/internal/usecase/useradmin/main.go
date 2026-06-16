package useradmin

import (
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

var globalScopeRoles = map[string]struct{}{
	"owner":             {},
	"admin":             {},
	"product_lead":      {},
	"operations_lead":   {},
	"supply_chain_lead": {},
}

var storeDefaultRoles = map[string]struct{}{
	"store_manager":   {},
	"store_clerk":     {},
	"warehouse_clerk": {},
}

type Service struct {
	users      repositories.User
	identities repositories.UserIdentityBinding
	stores     repositories.Store
	q          repositories.Querier
	txManager  repositories.TxManager
}

func New(users repositories.User) Contract {
	return &Service{users: users}
}

func (s *Service) WithQuerier(q repositories.Querier) *Service {
	s.q = q
	return s
}

func (s *Service) WithTxManager(txManager repositories.TxManager) *Service {
	s.txManager = txManager
	return s
}

func (s *Service) WithUserIdentityBindings(identities repositories.UserIdentityBinding) *Service {
	s.identities = identities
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
	user, err := s.users.GetByID(ctx, strings.TrimSpace(userID))
	if err != nil || user == nil {
		return user, err
	}
	user.WechatBound = s.isWechatBound(ctx, user)
	return user, nil
}

func (s *Service) isWechatBound(ctx context.Context, user *entities.User) bool {
	if user == nil {
		return false
	}
	if strings.TrimSpace(user.AuthProvider) == "wechat" {
		return true
	}
	if user.OIDCSubject != nil && strings.HasPrefix(strings.TrimSpace(*user.OIDCSubject), "wechat:") {
		return true
	}
	if s.identities == nil {
		return false
	}
	binding, err := s.identities.GetByUserProvider(ctx, user.ID, "wechat")
	return err == nil && binding != nil
}

func (s *Service) GetCurrentUserScope(ctx context.Context, scope *authdomain.ActorScope) (*CurrentUserScope, error) {
	if scope == nil {
		return &CurrentUserScope{
			Mode:           string(authdomain.ScopeModeOrg),
			AvailableRoles: []string{},
			StoreIDs:       []string{},
			OrgNodeIDs:     []string{},
			Stores:         []CurrentUserScopeStoreItem{},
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
		Mode:           string(scope.Mode),
		BaseRole:       strings.TrimSpace(scope.BaseRole),
		AvailableRoles: append([]string(nil), scope.AvailableRoles...),
		StoreIDs:       append([]string(nil), scope.StoreIDs...),
		OrgNodeIDs:     append([]string(nil), scope.OrgNodeIDs...),
		Stores:         buildCurrentUserScopeStores(stores),
	}, nil
}

func (s *Service) ListUsers(ctx context.Context, actorRole string, limit int, keyword string) ([]entities.User, error) {
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	if err := s.ensureManageUsers(ctx, actorRole); err != nil {
		return nil, err
	}
	return s.users.List(ctx, limit, keyword)
}

func (s *Service) CreateUser(ctx context.Context, actorID, actorRole string, p CreateUserParams) (*entities.User, error) {
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	if err := s.ensureManageUsers(ctx, actorRole); err != nil {
		return nil, err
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
	if s.txManager != nil {
		err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
			if _, err := tx.Exec(txCtx, `
				INSERT INTO users (id, status, email, nickname, role, auth_provider, oidc_subject, password_hash, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			`, user.ID, user.Status, user.Email, user.Nickname, user.Role, user.AuthProvider, user.OIDCSubject, user.PasswordHash, user.CreatedAt); err != nil {
				return err
			}
			q := shared.NewTxQuerier(tx)
			if err := createDefaultMembership(txCtx, q, user.ID, user.Role, now); err != nil {
				return err
			}
			return shared.WriteAuditLog(txCtx, q, "user.created", "User", user.ID, user.Email, actorID, map[string]any{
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
	if err := createDefaultMembership(ctx, s.q, user.ID, user.Role, now); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Service) UpdateUserRole(ctx context.Context, actorID, actorRole, targetID, nextRole string) (*entities.User, error) {
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	if err := s.ensureManageUsers(ctx, actorRole); err != nil {
		return nil, err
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
	if s.txManager != nil {
		prevRole := target.Role
		err := s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
			tag, err := tx.Exec(txCtx, `UPDATE users SET role = $2 WHERE id = $1`, target.ID, nextRole)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return errors.New("NOT_FOUND")
			}
			q := shared.NewTxQuerier(tx)
			if _, err := tx.Exec(txCtx, `UPDATE user_store_memberships SET role = $2 WHERE user_id = $1`, target.ID, nextRole); err != nil {
				return err
			}
			if err := ensureDefaultMembership(txCtx, q, target.ID, nextRole, time.Now().UTC()); err != nil {
				return err
			}
			return shared.WriteAuditLog(txCtx, q, "user.role_updated", "User", target.ID, target.Email, actorID, map[string]any{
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
	if s.q != nil {
		if err := s.q.Exec(ctx, `UPDATE user_store_memberships SET role = $2 WHERE user_id = $1`, target.ID, nextRole); err != nil {
			return nil, err
		}
		if err := ensureDefaultMembership(ctx, s.q, target.ID, nextRole, time.Now().UTC()); err != nil {
			return nil, err
		}
	}
	return target, nil
}

func (s *Service) UpdateUserStatus(ctx context.Context, actorID, actorRole, targetID, nextStatus string) (*entities.User, error) {
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	if err := s.ensureManageUsers(ctx, actorRole); err != nil {
		return nil, err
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
	if s.txManager != nil {
		prevStatus := currentStatus(target.Status)
		err := s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
			tag, err := tx.Exec(txCtx, `UPDATE users SET status = $2 WHERE id = $1`, target.ID, nextStatus)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return errors.New("NOT_FOUND")
			}
			return shared.WriteAuditLog(txCtx, shared.NewTxQuerier(tx), "user.status_updated", "User", target.ID, target.Email, actorID, map[string]any{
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
	if err := s.ensureManageUsers(ctx, actorRole); err != nil {
		return nil, err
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
	if s.txManager != nil {
		err = s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
			tag, err := tx.Exec(txCtx, `UPDATE users SET password_hash = $2 WHERE id = $1`, target.ID, string(hash))
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return errors.New("NOT_FOUND")
			}
			return shared.WriteAuditLog(txCtx, shared.NewTxQuerier(tx), "user.password_reset", "User", target.ID, target.Email, actorID, map[string]any{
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

func (s *Service) ensureManageUsers(ctx context.Context, actorRole string) error {
	if s.q == nil {
		return nil
	}
	return shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionManageUsers, "owner", "admin")
}

func currentStatus(status string) string {
	if strings.TrimSpace(status) == "" {
		return "active"
	}
	return strings.TrimSpace(status)
}

func createDefaultMembership(ctx context.Context, q repositories.Querier, userID, role string, now time.Time) error {
	userID = strings.TrimSpace(userID)
	role = strings.TrimSpace(role)
	if q == nil || userID == "" || role == "" || isGlobalScopeRole(role) {
		return nil
	}
	orgNodeID, err := defaultMembershipOrgNodeID(ctx, q, role)
	if err != nil {
		return err
	}
	if orgNodeID == "" {
		return nil
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	return q.Exec(ctx, `
		INSERT INTO user_store_memberships (id, user_id, org_node_id, role, is_primary, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, uuid.NewString(), userID, orgNodeID, role, true, now)
}

func ensureDefaultMembership(ctx context.Context, q repositories.Querier, userID, role string, now time.Time) error {
	userID = strings.TrimSpace(userID)
	role = strings.TrimSpace(role)
	if q == nil || userID == "" || role == "" || isGlobalScopeRole(role) {
		return nil
	}
	count, err := membershipCount(ctx, q, userID)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return createDefaultMembership(ctx, q, userID, role, now)
}

func membershipCount(ctx context.Context, q repositories.Querier, userID string) (int, error) {
	if q == nil {
		return 0, nil
	}
	var count int
	if err := q.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM user_store_memberships
		WHERE user_id = $1
	`, strings.TrimSpace(userID)).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func defaultMembershipOrgNodeID(ctx context.Context, q repositories.Querier, role string) (string, error) {
	if q == nil {
		return "", nil
	}
	query := `
		SELECT COALESCE((
			SELECT id
			FROM org_nodes
			WHERE code = 'company' AND status = 'active'
			ORDER BY depth ASC, id ASC
			LIMIT 1
		), (
			SELECT org_node_id
			FROM stores
			WHERE status = 'active'
			ORDER BY id ASC
			LIMIT 1
		), '')
	`
	if _, ok := storeDefaultRoles[strings.TrimSpace(role)]; ok {
		query = `
			SELECT COALESCE((
				SELECT org_node_id
				FROM stores
				WHERE status = 'active'
				ORDER BY id ASC
				LIMIT 1
			), '')
		`
	}
	var orgNodeID string
	if err := q.QueryRow(ctx, query).Scan(&orgNodeID); err != nil {
		return "", err
	}
	return strings.TrimSpace(orgNodeID), nil
}

func isGlobalScopeRole(role string) bool {
	_, ok := globalScopeRoles[strings.TrimSpace(role)]
	return ok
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
