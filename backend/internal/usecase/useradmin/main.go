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
	// 1. 返回“useradmin.New”的业务处理结果
	return &Service{users: users}
}

func (s *Service) WithQuerier(q repositories.Querier) *Service {
	// 1. 在“useradmin.WithQuerier”中计算并保存业务中间结果
	s.q = q
	// 2. 返回“useradmin.WithQuerier”的业务处理结果
	return s
}

func (s *Service) WithTxManager(txManager repositories.TxManager) *Service {
	// 1. 在“useradmin.WithTxManager”中计算并保存业务中间结果
	s.txManager = txManager
	// 2. 返回“useradmin.WithTxManager”的业务处理结果
	return s
}

func (s *Service) WithUserIdentityBindings(identities repositories.UserIdentityBinding) *Service {
	// 1. 在“useradmin.WithUserIdentityBindings”中计算并保存业务中间结果
	s.identities = identities
	// 2. 返回“useradmin.WithUserIdentityBindings”的业务处理结果
	return s
}

func (s *Service) WithStores(stores repositories.Store) *Service {
	// 1. 在“useradmin.WithStores”中计算并保存业务中间结果
	s.stores = stores
	// 2. 返回“useradmin.WithStores”的业务处理结果
	return s
}

func (s *Service) GetCurrentUser(ctx context.Context, userID string) (*entities.User, error) {
	// 1. 调用“errors.New”校验“useradmin.GetCurrentUser”的业务前置条件或分支条件
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	// 2. 调用“s.users.GetByID”获取或更新“useradmin.GetCurrentUser”的业务数据
	user, err := s.users.GetByID(ctx, strings.TrimSpace(userID))
	// 3. 在“useradmin.GetCurrentUser”中校验业务分支条件
	if err != nil || user == nil {
		return user, err
	}
	// 4. 调用“s.isWechatBound”获取或更新“useradmin.GetCurrentUser”的业务数据
	user.WechatBound = s.isWechatBound(ctx, user)
	// 5. 返回“useradmin.GetCurrentUser”的业务处理结果
	return user, nil
}

func (s *Service) isWechatBound(ctx context.Context, user *entities.User) bool {
	// 1. 在“useradmin.isWechatBound”中校验业务分支条件
	if user == nil {
		return false
	}
	// 2. 调用“strings.TrimSpace”校验“useradmin.isWechatBound”的业务前置条件或分支条件
	if strings.TrimSpace(user.AuthProvider) == "wechat" {
		return true
	}
	// 3. 调用“strings.HasPrefix”校验“useradmin.isWechatBound”的业务前置条件或分支条件
	if user.OIDCSubject != nil && strings.HasPrefix(strings.TrimSpace(*user.OIDCSubject), "wechat:") {
		return true
	}
	// 4. 在“useradmin.isWechatBound”中校验业务分支条件
	if s.identities == nil {
		return false
	}
	// 5. 调用“s.identities.GetByUserProvider”获取或更新“useradmin.isWechatBound”的业务数据
	binding, err := s.identities.GetByUserProvider(ctx, user.ID, "wechat")
	// 6. 返回“useradmin.isWechatBound”的业务处理结果
	return err == nil && binding != nil
}

func (s *Service) GetCurrentUserScope(ctx context.Context, scope *authdomain.ActorScope) (*CurrentUserScope, error) {
	// 1. 调用“string”校验“useradmin.GetCurrentUserScope”的业务前置条件或分支条件
	if scope == nil {
		return &CurrentUserScope{
			Mode:           string(authdomain.ScopeModeOrg),
			AvailableRoles: []string{},
			StoreIDs:       []string{},
			OrgNodeIDs:     []string{},
			Stores:         []CurrentUserScopeStoreItem{},
		}, nil
	}
	// 2. 调用“errors.New”校验“useradmin.GetCurrentUserScope”的业务前置条件或分支条件
	if s.stores == nil {
		return nil, errors.New("nil stores repo")
	}

	// 3. 在“useradmin.GetCurrentUserScope”中声明业务处理所需数据
	var (
		stores []entities.Store
		err    error
	)
	// 4. 调用“s.stores.List”获取或更新“useradmin.GetCurrentUserScope”的业务数据
	switch scope.Mode {
	case authdomain.ScopeModeGlobal:
		stores, err = s.stores.List(ctx)
	default:
		stores, err = s.stores.ListByIDs(ctx, scope.StoreIDs)
	}
	// 5. 在“useradmin.GetCurrentUserScope”中校验业务分支条件
	if err != nil {
		return nil, err
	}

	// 6. 调用“string”生成并返回“useradmin.GetCurrentUserScope”的业务处理结果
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
	// 1. 调用“errors.New”校验“useradmin.ListUsers”的业务前置条件或分支条件
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	// 2. 调用“s.ensureManageUsers”校验“useradmin.ListUsers”的业务前置条件或分支条件
	if err := s.ensureManageUsers(ctx, actorRole); err != nil {
		return nil, err
	}
	// 3. 调用“s.users.List”生成并返回“useradmin.ListUsers”的业务处理结果
	return s.users.List(ctx, limit, keyword)
}

func (s *Service) CreateUser(ctx context.Context, actorID, actorRole string, p CreateUserParams) (*entities.User, error) {
	// 1. 调用“errors.New”校验“useradmin.CreateUser”的业务前置条件或分支条件
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	// 2. 调用“s.ensureManageUsers”校验“useradmin.CreateUser”的业务前置条件或分支条件
	if err := s.ensureManageUsers(ctx, actorRole); err != nil {
		return nil, err
	}
	// 3. 调用“normalizeUserEmail”获取或更新“useradmin.CreateUser”的业务数据
	email := normalizeUserEmail(p.Email)
	// 4. 调用“strings.TrimSpace”获取或更新“useradmin.CreateUser”的业务数据
	nickname := strings.TrimSpace(p.Nickname)
	// 5. 调用“strings.TrimSpace”获取或更新“useradmin.CreateUser”的业务数据
	password := strings.TrimSpace(p.Password)
	// 6. 调用“strings.TrimSpace”获取或更新“useradmin.CreateUser”的业务数据
	role := strings.TrimSpace(p.Role)
	// 7. 调用“errors.New”校验“useradmin.CreateUser”的业务前置条件或分支条件
	if email == "" {
		return nil, errors.New("EMAIL_REQUIRED")
	}
	// 8. 调用“strings.Contains”校验“useradmin.CreateUser”的业务前置条件或分支条件
	if !strings.Contains(email, "@") {
		return nil, errors.New("INVALID_EMAIL")
	}
	// 9. 调用“errors.New”校验“useradmin.CreateUser”的业务前置条件或分支条件
	if password == "" {
		return nil, errors.New("PASSWORD_REQUIRED")
	}
	// 10. 调用“len”校验“useradmin.CreateUser”的业务前置条件或分支条件
	if len(password) < 8 {
		return nil, errors.New("INVALID_PASSWORD")
	}
	// 11. 调用“errors.New”校验“useradmin.CreateUser”的业务前置条件或分支条件
	if role == "" {
		return nil, errors.New("ROLE_REQUIRED")
	}
	// 12. 调用“errors.New”校验“useradmin.CreateUser”的业务前置条件或分支条件
	if _, ok := allowedRoles[role]; !ok {
		return nil, errors.New("INVALID_ROLE")
	}
	// 13. 调用“strings.TrimSpace”校验“useradmin.CreateUser”的业务前置条件或分支条件
	if role == "owner" && strings.TrimSpace(actorRole) != "owner" {
		return nil, errors.New("OWNER_ASSIGNMENT_FORBIDDEN")
	}
	// 14. 调用“defaultUserNickname”校验“useradmin.CreateUser”的业务前置条件或分支条件
	if nickname == "" {
		nickname = defaultUserNickname(email)
	}
	// 15. 调用“s.users.GetByEmail”获取或更新“useradmin.CreateUser”的业务数据
	existing, err := s.users.GetByEmail(ctx, email)
	// 16. 在“useradmin.CreateUser”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 17. 调用“errors.New”校验“useradmin.CreateUser”的业务前置条件或分支条件
	if existing != nil {
		return nil, errors.New("EMAIL_EXISTS")
	}
	// 18. 调用“bcrypt.GenerateFromPassword”获取或更新“useradmin.CreateUser”的业务数据
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	// 19. 在“useradmin.CreateUser”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 20. 调用“UTC”获取或更新“useradmin.CreateUser”的业务数据
	now := time.Now().UTC()
	// 21. 调用“uuid.NewString”获取或更新“useradmin.CreateUser”的业务数据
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
	// 22. 调用“s.txManager.Exec”校验“useradmin.CreateUser”的业务前置条件或分支条件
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
	// 23. 调用“s.users.Create”校验“useradmin.CreateUser”的业务前置条件或分支条件
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}
	// 24. 调用“createDefaultMembership”校验“useradmin.CreateUser”的业务前置条件或分支条件
	if err := createDefaultMembership(ctx, s.q, user.ID, user.Role, now); err != nil {
		return nil, err
	}
	// 25. 返回“useradmin.CreateUser”的业务处理结果
	return user, nil
}

func (s *Service) UpdateUserRole(ctx context.Context, actorID, actorRole, targetID, nextRole string) (*entities.User, error) {
	// 1. 调用“errors.New”校验“useradmin.UpdateUserRole”的业务前置条件或分支条件
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	// 2. 调用“s.ensureManageUsers”校验“useradmin.UpdateUserRole”的业务前置条件或分支条件
	if err := s.ensureManageUsers(ctx, actorRole); err != nil {
		return nil, err
	}
	// 3. 调用“strings.TrimSpace”获取或更新“useradmin.UpdateUserRole”的业务数据
	actorID = strings.TrimSpace(actorID)
	// 4. 调用“strings.TrimSpace”获取或更新“useradmin.UpdateUserRole”的业务数据
	actorRole = strings.TrimSpace(actorRole)
	// 5. 调用“strings.TrimSpace”获取或更新“useradmin.UpdateUserRole”的业务数据
	targetID = strings.TrimSpace(targetID)
	// 6. 调用“strings.TrimSpace”获取或更新“useradmin.UpdateUserRole”的业务数据
	nextRole = strings.TrimSpace(nextRole)
	// 7. 调用“errors.New”校验“useradmin.UpdateUserRole”的业务前置条件或分支条件
	if targetID == "" {
		return nil, errors.New("TARGET_REQUIRED")
	}
	// 8. 调用“errors.New”校验“useradmin.UpdateUserRole”的业务前置条件或分支条件
	if nextRole == "" {
		return nil, errors.New("ROLE_REQUIRED")
	}
	// 9. 调用“errors.New”校验“useradmin.UpdateUserRole”的业务前置条件或分支条件
	if _, ok := allowedRoles[nextRole]; !ok {
		return nil, errors.New("INVALID_ROLE")
	}

	// 10. 调用“s.users.GetByID”获取或更新“useradmin.UpdateUserRole”的业务数据
	target, err := s.users.GetByID(ctx, targetID)
	// 11. 在“useradmin.UpdateUserRole”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 12. 调用“errors.New”校验“useradmin.UpdateUserRole”的业务前置条件或分支条件
	if target == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 13. 调用“errors.New”校验“useradmin.UpdateUserRole”的业务前置条件或分支条件
	if actorID == target.ID && target.Role != nextRole {
		return nil, errors.New("SELF_ROLE_CHANGE_FORBIDDEN")
	}
	// 14. 调用“errors.New”校验“useradmin.UpdateUserRole”的业务前置条件或分支条件
	if nextRole == "owner" && actorRole != "owner" {
		return nil, errors.New("OWNER_ASSIGNMENT_FORBIDDEN")
	}
	// 15. 调用“s.users.List”校验“useradmin.UpdateUserRole”的业务前置条件或分支条件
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
	// 16. 在“useradmin.UpdateUserRole”中校验业务分支条件
	if target.Role == nextRole {
		return target, nil
	}
	// 17. 调用“s.txManager.Exec”校验“useradmin.UpdateUserRole”的业务前置条件或分支条件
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
	// 18. 调用“s.users.UpdateRole”校验“useradmin.UpdateUserRole”的业务前置条件或分支条件
	if err := s.users.UpdateRole(ctx, target.ID, nextRole); err != nil {
		return nil, err
	}
	// 19. 在“useradmin.UpdateUserRole”中计算并保存业务中间结果
	target.Role = nextRole
	// 20. 调用“s.q.Exec”校验“useradmin.UpdateUserRole”的业务前置条件或分支条件
	if s.q != nil {
		if err := s.q.Exec(ctx, `UPDATE user_store_memberships SET role = $2 WHERE user_id = $1`, target.ID, nextRole); err != nil {
			return nil, err
		}
		if err := ensureDefaultMembership(ctx, s.q, target.ID, nextRole, time.Now().UTC()); err != nil {
			return nil, err
		}
	}
	// 21. 返回“useradmin.UpdateUserRole”的业务处理结果
	return target, nil
}

func (s *Service) UpdateUserStatus(ctx context.Context, actorID, actorRole, targetID, nextStatus string) (*entities.User, error) {
	// 1. 调用“errors.New”校验“useradmin.UpdateUserStatus”的业务前置条件或分支条件
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	// 2. 调用“s.ensureManageUsers”校验“useradmin.UpdateUserStatus”的业务前置条件或分支条件
	if err := s.ensureManageUsers(ctx, actorRole); err != nil {
		return nil, err
	}
	// 3. 调用“strings.TrimSpace”获取或更新“useradmin.UpdateUserStatus”的业务数据
	actorID = strings.TrimSpace(actorID)
	// 4. 调用“strings.TrimSpace”获取或更新“useradmin.UpdateUserStatus”的业务数据
	actorRole = strings.TrimSpace(actorRole)
	// 5. 调用“strings.TrimSpace”获取或更新“useradmin.UpdateUserStatus”的业务数据
	targetID = strings.TrimSpace(targetID)
	// 6. 调用“strings.TrimSpace”获取或更新“useradmin.UpdateUserStatus”的业务数据
	nextStatus = strings.TrimSpace(nextStatus)
	// 7. 调用“errors.New”校验“useradmin.UpdateUserStatus”的业务前置条件或分支条件
	if targetID == "" {
		return nil, errors.New("TARGET_REQUIRED")
	}
	// 8. 调用“errors.New”校验“useradmin.UpdateUserStatus”的业务前置条件或分支条件
	if nextStatus == "" {
		return nil, errors.New("STATUS_REQUIRED")
	}
	// 9. 调用“errors.New”校验“useradmin.UpdateUserStatus”的业务前置条件或分支条件
	if _, ok := allowedStatuses[nextStatus]; !ok {
		return nil, errors.New("INVALID_STATUS")
	}

	// 10. 调用“s.users.GetByID”获取或更新“useradmin.UpdateUserStatus”的业务数据
	target, err := s.users.GetByID(ctx, targetID)
	// 11. 在“useradmin.UpdateUserStatus”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 12. 调用“errors.New”校验“useradmin.UpdateUserStatus”的业务前置条件或分支条件
	if target == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 13. 调用“strings.TrimSpace”校验“useradmin.UpdateUserStatus”的业务前置条件或分支条件
	if actorID == target.ID && strings.TrimSpace(target.Status) != nextStatus {
		return nil, errors.New("SELF_STATUS_CHANGE_FORBIDDEN")
	}
	// 14. 调用“strings.TrimSpace”校验“useradmin.UpdateUserStatus”的业务前置条件或分支条件
	if strings.TrimSpace(target.Role) == "owner" && actorRole != "owner" && strings.TrimSpace(target.Status) != nextStatus {
		return nil, errors.New("OWNER_STATUS_CHANGE_FORBIDDEN")
	}
	// 15. 调用“currentStatus”校验“useradmin.UpdateUserStatus”的业务前置条件或分支条件
	if currentStatus(target.Status) == nextStatus {
		target.Status = nextStatus
		return target, nil
	}
	// 16. 调用“strings.TrimSpace”校验“useradmin.UpdateUserStatus”的业务前置条件或分支条件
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
	// 17. 调用“currentStatus”校验“useradmin.UpdateUserStatus”的业务前置条件或分支条件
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
	// 18. 调用“s.users.UpdateStatus”校验“useradmin.UpdateUserStatus”的业务前置条件或分支条件
	if err := s.users.UpdateStatus(ctx, target.ID, nextStatus); err != nil {
		return nil, err
	}
	// 19. 在“useradmin.UpdateUserStatus”中计算并保存业务中间结果
	target.Status = nextStatus
	// 20. 返回“useradmin.UpdateUserStatus”的业务处理结果
	return target, nil
}

func (s *Service) ResetUserPassword(ctx context.Context, actorID, actorRole, targetID, nextPassword string) (*entities.User, error) {
	// 1. 调用“errors.New”校验“useradmin.ResetUserPassword”的业务前置条件或分支条件
	if s.users == nil {
		return nil, errors.New("nil users repo")
	}
	// 2. 调用“s.ensureManageUsers”校验“useradmin.ResetUserPassword”的业务前置条件或分支条件
	if err := s.ensureManageUsers(ctx, actorRole); err != nil {
		return nil, err
	}
	// 3. 调用“strings.TrimSpace”获取或更新“useradmin.ResetUserPassword”的业务数据
	targetID = strings.TrimSpace(targetID)
	// 4. 调用“strings.TrimSpace”获取或更新“useradmin.ResetUserPassword”的业务数据
	actorRole = strings.TrimSpace(actorRole)
	// 5. 调用“strings.TrimSpace”获取或更新“useradmin.ResetUserPassword”的业务数据
	nextPassword = strings.TrimSpace(nextPassword)
	// 6. 调用“errors.New”校验“useradmin.ResetUserPassword”的业务前置条件或分支条件
	if targetID == "" {
		return nil, errors.New("TARGET_REQUIRED")
	}
	// 7. 调用“errors.New”校验“useradmin.ResetUserPassword”的业务前置条件或分支条件
	if nextPassword == "" {
		return nil, errors.New("PASSWORD_REQUIRED")
	}
	// 8. 调用“len”校验“useradmin.ResetUserPassword”的业务前置条件或分支条件
	if len(nextPassword) < 8 {
		return nil, errors.New("INVALID_PASSWORD")
	}

	// 9. 调用“s.users.GetByID”获取或更新“useradmin.ResetUserPassword”的业务数据
	target, err := s.users.GetByID(ctx, targetID)
	// 10. 在“useradmin.ResetUserPassword”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 11. 调用“errors.New”校验“useradmin.ResetUserPassword”的业务前置条件或分支条件
	if target == nil {
		return nil, errors.New("NOT_FOUND")
	}
	// 12. 调用“strings.TrimSpace”校验“useradmin.ResetUserPassword”的业务前置条件或分支条件
	if strings.TrimSpace(target.Role) == "owner" && actorRole != "owner" {
		return nil, errors.New("OWNER_PASSWORD_RESET_FORBIDDEN")
	}
	// 13. 调用“bcrypt.GenerateFromPassword”获取或更新“useradmin.ResetUserPassword”的业务数据
	hash, err := bcrypt.GenerateFromPassword([]byte(nextPassword), bcrypt.DefaultCost)
	// 14. 在“useradmin.ResetUserPassword”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 15. 调用“s.txManager.Exec”校验“useradmin.ResetUserPassword”的业务前置条件或分支条件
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
	// 16. 调用“s.users.UpdatePassword”校验“useradmin.ResetUserPassword”的业务前置条件或分支条件
	if err := s.users.UpdatePassword(ctx, target.ID, string(hash)); err != nil {
		return nil, err
	}
	// 17. 调用“string”获取或更新“useradmin.ResetUserPassword”的业务数据
	target.PasswordHash = string(hash)
	// 18. 返回“useradmin.ResetUserPassword”的业务处理结果
	return target, nil
}

func (s *Service) ensureManageUsers(ctx context.Context, actorRole string) error {
	// 1. 在“useradmin.ensureManageUsers”中校验业务分支条件
	if s.q == nil {
		return nil
	}
	// 2. 调用“shared.EnsureAdminConsolePermission”生成并返回“useradmin.ensureManageUsers”的业务处理结果
	return shared.EnsureAdminConsolePermission(ctx, s.q, actorRole, shared.PermissionManageUsers, "owner", "admin")
}

func currentStatus(status string) string {
	// 1. 调用“strings.TrimSpace”校验“useradmin.currentStatus”的业务前置条件或分支条件
	if strings.TrimSpace(status) == "" {
		return "active"
	}
	// 2. 调用“strings.TrimSpace”生成并返回“useradmin.currentStatus”的业务处理结果
	return strings.TrimSpace(status)
}

func createDefaultMembership(ctx context.Context, q repositories.Querier, userID, role string, now time.Time) error {
	// 1. 调用“strings.TrimSpace”获取或更新“useradmin.createDefaultMembership”的业务数据
	userID = strings.TrimSpace(userID)
	// 2. 调用“strings.TrimSpace”获取或更新“useradmin.createDefaultMembership”的业务数据
	role = strings.TrimSpace(role)
	// 3. 调用“isGlobalScopeRole”校验“useradmin.createDefaultMembership”的业务前置条件或分支条件
	if q == nil || userID == "" || role == "" || isGlobalScopeRole(role) {
		return nil
	}
	// 4. 调用“defaultMembershipOrgNodeID”获取或更新“useradmin.createDefaultMembership”的业务数据
	orgNodeID, err := defaultMembershipOrgNodeID(ctx, q, role)
	// 5. 在“useradmin.createDefaultMembership”中校验业务分支条件
	if err != nil {
		return err
	}
	// 6. 在“useradmin.createDefaultMembership”中校验业务分支条件
	if orgNodeID == "" {
		return nil
	}
	// 7. 调用“now.IsZero”校验“useradmin.createDefaultMembership”的业务前置条件或分支条件
	if now.IsZero() {
		now = time.Now().UTC()
	}
	// 8. 调用“q.Exec”生成并返回“useradmin.createDefaultMembership”的业务处理结果
	return q.Exec(ctx, `
		INSERT INTO user_store_memberships (id, user_id, org_node_id, role, is_primary, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, uuid.NewString(), userID, orgNodeID, role, true, now)
}

func ensureDefaultMembership(ctx context.Context, q repositories.Querier, userID, role string, now time.Time) error {
	// 1. 调用“strings.TrimSpace”获取或更新“useradmin.ensureDefaultMembership”的业务数据
	userID = strings.TrimSpace(userID)
	// 2. 调用“strings.TrimSpace”获取或更新“useradmin.ensureDefaultMembership”的业务数据
	role = strings.TrimSpace(role)
	// 3. 调用“isGlobalScopeRole”校验“useradmin.ensureDefaultMembership”的业务前置条件或分支条件
	if q == nil || userID == "" || role == "" || isGlobalScopeRole(role) {
		return nil
	}
	// 4. 调用“membershipCount”获取或更新“useradmin.ensureDefaultMembership”的业务数据
	count, err := membershipCount(ctx, q, userID)
	// 5. 在“useradmin.ensureDefaultMembership”中校验业务分支条件
	if err != nil {
		return err
	}
	// 6. 在“useradmin.ensureDefaultMembership”中校验业务分支条件
	if count > 0 {
		return nil
	}
	// 7. 调用“createDefaultMembership”生成并返回“useradmin.ensureDefaultMembership”的业务处理结果
	return createDefaultMembership(ctx, q, userID, role, now)
}

func membershipCount(ctx context.Context, q repositories.Querier, userID string) (int, error) {
	// 1. 在“useradmin.membershipCount”中校验业务分支条件
	if q == nil {
		return 0, nil
	}
	// 2. 在“useradmin.membershipCount”中声明业务处理所需数据
	var count int
	// 3. 调用“Scan”校验“useradmin.membershipCount”的业务前置条件或分支条件
	if err := q.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM user_store_memberships
		WHERE user_id = $1
	`, strings.TrimSpace(userID)).Scan(&count); err != nil {
		return 0, err
	}
	// 4. 返回“useradmin.membershipCount”的业务处理结果
	return count, nil
}

func defaultMembershipOrgNodeID(ctx context.Context, q repositories.Querier, role string) (string, error) {
	// 1. 在“useradmin.defaultMembershipOrgNodeID”中校验业务分支条件
	if q == nil {
		return "", nil
	}
	// 2. 在“useradmin.defaultMembershipOrgNodeID”中计算并保存业务中间结果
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
	// 3. 调用“strings.TrimSpace”校验“useradmin.defaultMembershipOrgNodeID”的业务前置条件或分支条件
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
	// 4. 在“useradmin.defaultMembershipOrgNodeID”中声明业务处理所需数据
	var orgNodeID string
	// 5. 调用“Scan”校验“useradmin.defaultMembershipOrgNodeID”的业务前置条件或分支条件
	if err := q.QueryRow(ctx, query).Scan(&orgNodeID); err != nil {
		return "", err
	}
	// 6. 调用“strings.TrimSpace”生成并返回“useradmin.defaultMembershipOrgNodeID”的业务处理结果
	return strings.TrimSpace(orgNodeID), nil
}

func isGlobalScopeRole(role string) bool {
	// 1. 调用“strings.TrimSpace”获取或更新“useradmin.isGlobalScopeRole”的业务数据
	_, ok := globalScopeRoles[strings.TrimSpace(role)]
	// 2. 返回“useradmin.isGlobalScopeRole”的业务处理结果
	return ok
}

func normalizeUserEmail(raw string) string {
	// 1. 调用“strings.TrimSpace”生成并返回“useradmin.normalizeUserEmail”的业务处理结果
	return strings.TrimSpace(strings.ToLower(raw))
}

func defaultUserNickname(email string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“useradmin.defaultUserNickname”的业务数据
	prefix := strings.TrimSpace(strings.SplitN(email, "@", 2)[0])
	// 2. 在“useradmin.defaultUserNickname”中校验业务分支条件
	if prefix == "" {
		return "user"
	}
	// 3. 返回“useradmin.defaultUserNickname”的业务处理结果
	return prefix
}

func buildCurrentUserScopeStores(items []entities.Store) []CurrentUserScopeStoreItem {
	// 1. 调用“make”获取或更新“useradmin.buildCurrentUserScopeStores”的业务数据
	stores := make([]CurrentUserScopeStoreItem, 0, len(items))
	// 2. 调用“strings.TrimSpace”遍历并处理“useradmin.buildCurrentUserScopeStores”的业务数据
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
	// 3. 返回“useradmin.buildCurrentUserScopeStores”的业务处理结果
	return stores
}
