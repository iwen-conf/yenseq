package useradmin

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	supportscopes "cloudpsi-backend/internal/infrastructure/support/scopes"
	"cloudpsi-backend/internal/usecase/shared"
	"cloudpsi-backend/internal/usecase/supplychaintest"
)

type fakeUserRepo struct {
	users map[string]*entities.User
}

func newFakeUserRepo(users ...*entities.User) *fakeUserRepo {
	items := make(map[string]*entities.User, len(users))
	for _, user := range users {
		items[user.ID] = user
	}
	return &fakeUserRepo{users: items}
}

func (r *fakeUserRepo) Create(context.Context, *entities.User) error { return nil }
func (r *fakeUserRepo) Count(context.Context) (int64, error)         { return int64(len(r.users)), nil }
func (r *fakeUserRepo) List(_ context.Context, _ int, _ string) ([]entities.User, error) {
	items := make([]entities.User, 0, len(r.users))
	for _, user := range r.users {
		items = append(items, *user)
	}
	return items, nil
}
func (r *fakeUserRepo) GetByID(_ context.Context, id string) (*entities.User, error) {
	return r.users[id], nil
}
func (r *fakeUserRepo) GetByEmail(_ context.Context, email string) (*entities.User, error) {
	for _, user := range r.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, nil
}
func (r *fakeUserRepo) GetByOIDCSubject(context.Context, string) (*entities.User, error) {
	return nil, nil
}
func (r *fakeUserRepo) Update(_ context.Context, u *entities.User) error {
	if u != nil {
		r.users[u.ID] = u
	}
	return nil
}
func (r *fakeUserRepo) UpdateRole(_ context.Context, id string, role string) error {
	if user := r.users[id]; user != nil {
		user.Role = role
	}
	return nil
}
func (r *fakeUserRepo) UpdateStatus(_ context.Context, id string, status string) error {
	if user := r.users[id]; user != nil {
		user.Status = status
	}
	return nil
}
func (r *fakeUserRepo) UpdatePassword(context.Context, string, string) error { return nil }

type staticAdminConsoleQuerier struct {
	settings shared.AdminConsoleSettings
}

func (q staticAdminConsoleQuerier) Dialect() repositories.Dialect {
	return repositories.DialectPostgres
}

func (q staticAdminConsoleQuerier) Exec(context.Context, string, ...any) error {
	return nil
}

func (q staticAdminConsoleQuerier) Query(context.Context, string, ...any) (repositories.Rows, error) {
	return nil, nil
}

func (q staticAdminConsoleQuerier) QueryRow(context.Context, string, ...any) repositories.Row {
	raw, _ := json.Marshal(q.settings)
	return staticAdminConsoleRow{valueJSON: string(raw), updatedBy: q.settings.UpdatedBy, updatedAt: q.settings.UpdatedAt}
}

type staticAdminConsoleRow struct {
	valueJSON string
	updatedBy string
	updatedAt time.Time
}

func (r staticAdminConsoleRow) Scan(dest ...any) error {
	if len(dest) != 4 {
		return sql.ErrNoRows
	}
	if v, ok := dest[0].(*string); ok {
		*v = shared.AdminConsoleSettingKey
	}
	if v, ok := dest[1].(*string); ok {
		*v = r.valueJSON
	}
	if v, ok := dest[2].(*string); ok {
		*v = r.updatedBy
	}
	if v, ok := dest[3].(*time.Time); ok {
		*v = r.updatedAt
	}
	return nil
}

func TestUpdateUserRoleRejectsSelfChange(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo(&entities.User{ID: "u1", Role: "owner"})
	service := New(repo)

	_, err := service.UpdateUserRole(context.Background(), "u1", "owner", "u1", "admin")
	if err == nil || err.Error() != "SELF_ROLE_CHANGE_FORBIDDEN" {
		t.Fatalf("expected SELF_ROLE_CHANGE_FORBIDDEN, got %v", err)
	}
}

func TestUpdateUserRoleRejectsLastOwnerDemotion(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo(
		&entities.User{ID: "u1", Role: "owner"},
		&entities.User{ID: "u2", Role: "admin"},
	)
	service := New(repo)

	_, err := service.UpdateUserRole(context.Background(), "u2", "admin", "u1", "admin")
	if err == nil || err.Error() != "LAST_OWNER" {
		t.Fatalf("expected LAST_OWNER, got %v", err)
	}
}

func TestUpdateUserRoleAllowsOwnerAssignmentByOwner(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo(
		&entities.User{ID: "u1", Role: "owner"},
		&entities.User{ID: "u2", Role: "admin"},
	)
	service := New(repo)

	user, err := service.UpdateUserRole(context.Background(), "u1", "owner", "u2", "owner")
	if err != nil {
		t.Fatalf("update role: %v", err)
	}
	if user.Role != "owner" {
		t.Fatalf("expected owner, got %q", user.Role)
	}
}

func TestCreateUserRejectsDuplicateEmail(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo(&entities.User{ID: "u1", Email: "staff@example.com", Role: "seller", Status: "active"})
	service := New(repo)

	_, err := service.CreateUser(context.Background(), "owner-1", "owner", CreateUserParams{
		Email:    "staff@example.com",
		Nickname: "成员",
		Password: "password123",
		Role:     "seller",
	})
	if err == nil || err.Error() != "EMAIL_EXISTS" {
		t.Fatalf("expected EMAIL_EXISTS, got %v", err)
	}
}

func TestCreateUserAllowsOwnerCreateMember(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo(&entities.User{ID: "owner-1", Email: "owner@example.com", Role: "owner", Status: "active"})
	service := New(repo)

	user, err := service.CreateUser(context.Background(), "owner-1", "owner", CreateUserParams{
		Email:    "staff@example.com",
		Nickname: "新成员",
		Password: "password123",
		Role:     "seller",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if user.Email != "staff@example.com" || user.Role != "seller" || user.Status != "active" {
		t.Fatalf("unexpected created user: %+v", user)
	}
	if user.PasswordHash == "" {
		t.Fatalf("expected password hash to be set")
	}
}

func TestCreateUserCreatesDefaultMembership(t *testing.T) {
	t.Parallel()

	db := supplychaintest.OpenDB(t, t.Name())
	supplychaintest.Seed(t, db)
	userRepo := repo.NewUserRepository(db)
	membershipRepo := repo.NewUserStoreMembershipRepository(db)
	service := New(userRepo).(*Service)
	service.WithQuerier(sqlitepersist.NewGormQuerier(db))
	service.WithTxManager(sqlitepersist.NewGormTxManager(db))

	user, err := service.CreateUser(context.Background(), supplychaintest.UserOwnerID, "owner", CreateUserParams{
		Email:    "buyer.created@example.com",
		Nickname: "Created Buyer",
		Password: "password123",
		Role:     "buyer",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	memberships, err := membershipRepo.ListByUserID(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("list memberships: %v", err)
	}
	if !hasUserAdminMembership(memberships, supplychaintest.OrgCompanyID, "buyer") {
		t.Fatalf("expected buyer company membership, got %+v", memberships)
	}

	resolver := supportscopes.NewScopeResolver(
		userRepo,
		repo.NewOrgNodeRepository(db),
		repo.NewStoreRepository(db),
		membershipRepo,
	)
	scope, err := resolver.Resolve(context.Background(), user.ID, "")
	if err != nil {
		t.Fatalf("resolve scope: %v", err)
	}
	if len(scope.StoreIDs) == 0 || len(scope.WarehouseIDs) == 0 {
		t.Fatalf("expected non-empty store and warehouse scope, got %+v", scope)
	}
}

func TestCreateUserRejectsByDynamicPermission(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo(&entities.User{ID: "admin-1", Email: "admin@example.com", Role: "admin", Status: "active"})
	service := &Service{users: repo}

	settings := shared.DefaultAdminConsoleSettings()
	settings.Permissions.Admin.ManageUsers = false
	settings.UpdatedAt = time.Now().UTC()
	settings.UpdatedBy = "owner-1"
	service.WithQuerier(staticAdminConsoleQuerier{settings: settings})

	_, err := service.CreateUser(context.Background(), "admin-1", "admin", CreateUserParams{
		Email:    "staff@example.com",
		Nickname: "新成员",
		Password: "password123",
		Role:     "seller",
	})
	if err == nil || err.Error() != "FORBIDDEN" {
		t.Fatalf("expected FORBIDDEN, got %v", err)
	}
}

func TestUpdateUserStatusRejectsSelfDeactivate(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo(&entities.User{ID: "u1", Role: "owner", Status: "active"})
	service := New(repo)

	_, err := service.UpdateUserStatus(context.Background(), "u1", "owner", "u1", "inactive")
	if err == nil || err.Error() != "SELF_STATUS_CHANGE_FORBIDDEN" {
		t.Fatalf("expected SELF_STATUS_CHANGE_FORBIDDEN, got %v", err)
	}
}

func TestUpdateUserStatusRejectsLastActiveOwnerDeactivate(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo(
		&entities.User{ID: "u1", Role: "owner", Status: "active"},
		&entities.User{ID: "u2", Role: "admin", Status: "active"},
	)
	service := New(repo)

	_, err := service.UpdateUserStatus(context.Background(), "u1", "owner", "u1", "inactive")
	if err == nil || err.Error() != "SELF_STATUS_CHANGE_FORBIDDEN" {
		t.Fatalf("expected SELF_STATUS_CHANGE_FORBIDDEN for self deactivate, got %v", err)
	}

	_, err = service.UpdateUserStatus(context.Background(), "u2", "admin", "u1", "inactive")
	if err == nil || err.Error() != "OWNER_STATUS_CHANGE_FORBIDDEN" {
		t.Fatalf("expected OWNER_STATUS_CHANGE_FORBIDDEN, got %v", err)
	}
}

func TestUpdateUserStatusAllowsOwnerToggleOtherUser(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo(
		&entities.User{ID: "u1", Role: "owner", Status: "active"},
		&entities.User{ID: "u2", Role: "seller", Status: "active"},
	)
	service := New(repo)

	user, err := service.UpdateUserStatus(context.Background(), "u1", "owner", "u2", "inactive")
	if err != nil {
		t.Fatalf("update status: %v", err)
	}
	if user.Status != "inactive" {
		t.Fatalf("expected inactive, got %q", user.Status)
	}
}

func TestResetUserPasswordAllowsOwnerResetMember(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo(
		&entities.User{ID: "u1", Email: "owner@example.com", Role: "owner", Status: "active"},
		&entities.User{ID: "u2", Email: "staff@example.com", Role: "seller", Status: "active"},
	)
	service := New(repo)

	user, err := service.ResetUserPassword(context.Background(), "u1", "owner", "u2", "password123")
	if err != nil {
		t.Fatalf("reset password: %v", err)
	}
	if user.PasswordHash == "" {
		t.Fatalf("expected password hash to be updated")
	}
}

func TestResetUserPasswordRejectsAdminResetOwner(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo(
		&entities.User{ID: "u1", Email: "owner@example.com", Role: "owner", Status: "active"},
		&entities.User{ID: "u2", Email: "admin@example.com", Role: "admin", Status: "active"},
	)
	service := New(repo)

	_, err := service.ResetUserPassword(context.Background(), "u2", "admin", "u1", "password123")
	if err == nil || err.Error() != "OWNER_PASSWORD_RESET_FORBIDDEN" {
		t.Fatalf("expected OWNER_PASSWORD_RESET_FORBIDDEN, got %v", err)
	}
}

func hasUserAdminMembership(items []entities.UserStoreMembership, orgNodeID, role string) bool {
	for _, item := range items {
		if item.OrgNodeID == orgNodeID && item.Role == role {
			return true
		}
	}
	return false
}
