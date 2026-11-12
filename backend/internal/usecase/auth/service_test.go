package auth

import (
	"context"
	"reflect"
	"testing"
	"time"

	"cloudpsi-backend/internal/domain/entities"
)

type fakeUserRepo struct {
	byID          map[string]*entities.User
	byEmail       map[string]*entities.User
	byOIDCSubject map[string]*entities.User
}

type fakeIdentityRepo struct {
	byProviderSubject map[string]*entities.UserIdentityBinding
	byUserProvider    map[string]*entities.UserIdentityBinding
}

type fakeWechatExchanger struct {
	enabled bool
	session WechatSession
	err     error
	code    string
}

type fakeTokenIssuer struct {
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func (i fakeTokenIssuer) SignAccessToken(userID string) (string, error) {
	return "access:" + userID, nil
}

func (i fakeTokenIssuer) SignRefreshToken(userID string) (string, error) {
	return "refresh:" + userID, nil
}

func (i fakeTokenIssuer) AccessTokenTTL() time.Duration {
	return i.accessTTL
}

func (i fakeTokenIssuer) RefreshTokenTTL() time.Duration {
	return i.refreshTTL
}

func (e *fakeWechatExchanger) Enabled() bool {
	return e.enabled
}

func (e *fakeWechatExchanger) ExchangeCode(_ context.Context, code string) (WechatSession, error) {
	e.code = code
	return e.session, e.err
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{
		byID:          map[string]*entities.User{},
		byEmail:       map[string]*entities.User{},
		byOIDCSubject: map[string]*entities.User{},
	}
}

func newFakeIdentityRepo() *fakeIdentityRepo {
	return &fakeIdentityRepo{
		byProviderSubject: map[string]*entities.UserIdentityBinding{},
		byUserProvider:    map[string]*entities.UserIdentityBinding{},
	}
}

func (r *fakeIdentityRepo) Create(_ context.Context, binding *entities.UserIdentityBinding) error {
	r.byProviderSubject[binding.Provider+":"+binding.Subject] = binding
	r.byUserProvider[binding.UserID+":"+binding.Provider] = binding
	return nil
}

func (r *fakeIdentityRepo) GetByProviderSubject(_ context.Context, provider, subject string) (*entities.UserIdentityBinding, error) {
	return r.byProviderSubject[provider+":"+subject], nil
}

func (r *fakeIdentityRepo) GetByUserProvider(_ context.Context, userID, provider string) (*entities.UserIdentityBinding, error) {
	return r.byUserProvider[userID+":"+provider], nil
}

func (r *fakeUserRepo) Create(_ context.Context, u *entities.User) error {
	r.byID[u.ID] = u
	r.byEmail[u.Email] = u
	if u.OIDCSubject != nil && *u.OIDCSubject != "" {
		r.byOIDCSubject[*u.OIDCSubject] = u
	}
	return nil
}

func (r *fakeUserRepo) Count(_ context.Context) (int64, error) {
	return int64(len(r.byID)), nil
}

func (r *fakeUserRepo) List(_ context.Context, _ int, _ string) ([]entities.User, error) {
	items := make([]entities.User, 0, len(r.byID))
	for _, user := range r.byID {
		items = append(items, *user)
	}
	return items, nil
}

func (r *fakeUserRepo) GetByID(_ context.Context, id string) (*entities.User, error) {
	return r.byID[id], nil
}

func (r *fakeUserRepo) GetByEmail(_ context.Context, email string) (*entities.User, error) {
	return r.byEmail[email], nil
}

func (r *fakeUserRepo) GetByOIDCSubject(_ context.Context, subject string) (*entities.User, error) {
	return r.byOIDCSubject[subject], nil
}

func (r *fakeUserRepo) Update(_ context.Context, u *entities.User) error {
	if existing := r.byID[u.ID]; existing != nil {
		delete(r.byEmail, existing.Email)
		if existing.OIDCSubject != nil && *existing.OIDCSubject != "" {
			delete(r.byOIDCSubject, *existing.OIDCSubject)
		}
	}
	r.byID[u.ID] = u
	r.byEmail[u.Email] = u
	if u.OIDCSubject != nil && *u.OIDCSubject != "" {
		r.byOIDCSubject[*u.OIDCSubject] = u
	}
	return nil
}

func (r *fakeUserRepo) UpdatePassword(_ context.Context, id string, passwordHash string) error {
	if user := r.byID[id]; user != nil {
		user.PasswordHash = passwordHash
	}
	return nil
}

func (r *fakeUserRepo) UpdateRole(_ context.Context, id string, role string) error {
	if user := r.byID[id]; user != nil {
		user.Role = role
	}
	return nil
}

func (r *fakeUserRepo) UpdateStatus(_ context.Context, id string, status string) error {
	if user := r.byID[id]; user != nil {
		user.Status = status
	}
	return nil
}

func TestRegisterAssignsOwnerThenWarehouseClerk(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	service := New(repo)

	first, err := service.Register(context.Background(), RegisterParams{
		Email:    "owner@example.com",
		Password: "password123",
		Nickname: "owner",
	})
	if err != nil {
		t.Fatalf("register first user: %v", err)
	}
	if first.User.Role != roleOwner {
		t.Fatalf("expected first user role %q, got %q", roleOwner, first.User.Role)
	}

	second, err := service.Register(context.Background(), RegisterParams{
		Email:    "clerk@example.com",
		Password: "password123",
		Nickname: "clerk",
	})
	if err != nil {
		t.Fatalf("register second user: %v", err)
	}
	if second.User.Role != roleWarehouseClerk {
		t.Fatalf("expected second user role %q, got %q", roleWarehouseClerk, second.User.Role)
	}
}

func TestRegisterAndLoginIssueRefreshToken(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	service := New(repo).(*Service)
	service.WithTokenIssuer(fakeTokenIssuer{accessTTL: time.Hour, refreshTTL: 30 * 24 * time.Hour})

	registered, err := service.Register(context.Background(), RegisterParams{
		Email:    "owner@example.com",
		Password: "password123",
		Nickname: "owner",
	})
	if err != nil {
		t.Fatalf("register user: %v", err)
	}
	if registered.AccessToken == "" || registered.RefreshToken == "" {
		t.Fatalf("register should return both access and refresh tokens: %#v", registered)
	}

	loggedIn, err := service.Login(context.Background(), LoginParams{
		Email:    "OWNER@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("login user: %v", err)
	}
	if loggedIn.AccessToken == "" || loggedIn.RefreshToken == "" {
		t.Fatalf("login should return both access and refresh tokens: %#v", loggedIn)
	}
	if loggedIn.User.Email != "owner@example.com" {
		t.Fatalf("expected normalized email owner@example.com, got %q", loggedIn.User.Email)
	}
	if loggedIn.RefreshTokenExpires <= 0 {
		t.Fatalf("expected positive refresh token ttl, got %d", loggedIn.RefreshTokenExpires)
	}
}

func TestRegisterDoesNotBindLocalPasswordForOIDCUser(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	seed := &entities.User{
		ID:           "oidc-user",
		Status:       "active",
		Email:        "reviewer@example.com",
		Nickname:     "reviewer",
		Role:         roleOwner,
		AuthProvider: "oidc",
		OIDCSubject:  stringPtr("lazycat-reviewer"),
	}
	if err := repo.Create(context.Background(), seed); err != nil {
		t.Fatalf("seed user: %v", err)
	}

	service := New(repo)
	result, err := service.Register(context.Background(), RegisterParams{
		Email:    "reviewer@example.com",
		Password: "password123",
		Nickname: "本地兜底账号",
	})
	if err == nil || err.Error() != "EMAIL_EXISTS" || result != nil {
		t.Fatal("existing OIDC account must reject anonymous password binding")
	}
	if repo.byID["oidc-user"].PasswordHash != "" {
		t.Fatal("anonymous registration bound a local password")
	}
}

func TestRegisterRejectsExistingOIDCAccountWithoutVerifiedOwnership(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo := newFakeUserRepo()
	identities := newFakeIdentityRepo()
	user := entities.User{
		ID: "existing-oidc", Status: "active", Email: "existing@example.com",
		Nickname: "Original", Role: roleOwner, AuthProvider: "oidc",
		OIDCSubject: stringPtr("verified-subject"), CreatedAt: time.Now().UTC(),
	}
	before := user
	before.OIDCSubject = stringPtr(*user.OIDCSubject)
	if err := repo.Create(ctx, &user); err != nil {
		t.Fatal(err)
	}
	binding := entities.UserIdentityBinding{ID: "binding", UserID: user.ID, Provider: "oidc", Subject: *user.OIDCSubject}
	beforeBinding := binding
	if err := identities.Create(ctx, &binding); err != nil {
		t.Fatal(err)
	}
	service := New(repo).(*Service)
	service.WithUserIdentityBindings(identities)
	service.WithTokenIssuer(fakeTokenIssuer{accessTTL: time.Hour, refreshTTL: 24 * time.Hour})
	result, err := service.Register(ctx, RegisterParams{
		Email: " EXISTING@EXAMPLE.COM ", Password: "attacker-password", Nickname: "Attacker",
	})
	if err == nil || err.Error() != "EMAIL_EXISTS" {
		t.Error("existing account registration must return EMAIL_EXISTS")
	}
	if result != nil {
		t.Error("existing account registration returned an authentication result")
	}
	if !reflect.DeepEqual(before, *repo.byID[user.ID]) {
		t.Error("existing account changed during anonymous registration")
	}
	if !reflect.DeepEqual(beforeBinding, *identities.byUserProvider[user.ID+":oidc"]) {
		t.Error("existing identity binding changed during anonymous registration")
	}
}

func TestSyncOIDCUserBindsExistingLocalAccount(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	service := New(repo)

	registered, err := service.Register(context.Background(), RegisterParams{
		Email:    "buyer@example.com",
		Password: "password123",
		Nickname: "采购员",
	})
	if err != nil {
		t.Fatalf("seed local user: %v", err)
	}

	result, err := service.SyncOIDCUser(context.Background(), OIDCProfile{
		Subject: "lazycat-buyer",
		Email:   "buyer@example.com",
		Name:    "采购主管",
	})
	if err != nil {
		t.Fatalf("sync oidc user: %v", err)
	}
	if result.User.ID != registered.User.ID {
		t.Fatalf("expected oidc sync to reuse local user, got %q want %q", result.User.ID, registered.User.ID)
	}
	if result.User.AuthProvider != "oidc" {
		t.Fatalf("expected auth provider oidc, got %q", result.User.AuthProvider)
	}
	if result.User.OIDCSubject != "lazycat-buyer" {
		t.Fatalf("expected oidc subject lazycat-buyer, got %q", result.User.OIDCSubject)
	}
}

func TestBindOIDCProfileBindsExistingAccount(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	identities := newFakeIdentityRepo()
	local := &entities.User{
		ID:           "local-1",
		Status:       "active",
		Email:        "local@example.com",
		Nickname:     "本地账号",
		Role:         roleOwner,
		AuthProvider: "local",
	}
	if err := repo.Create(context.Background(), local); err != nil {
		t.Fatalf("seed local user: %v", err)
	}
	service := New(repo).(*Service)
	service.WithUserIdentityBindings(identities)

	result, err := service.BindOIDCProfile(context.Background(), local.ID, OIDCProfile{
		Subject: "lazycat-local",
		Email:   "lazycat@example.com",
		Name:    "懒猫用户",
	})
	if err != nil {
		t.Fatalf("bind oidc profile: %v", err)
	}
	if result.User.ID != local.ID {
		t.Fatalf("expected local user %q, got %q", local.ID, result.User.ID)
	}
	if result.User.OIDCSubject != "lazycat-local" {
		t.Fatalf("expected oidc subject lazycat-local, got %q", result.User.OIDCSubject)
	}
	if got := identities.byUserProvider[local.ID+":oidc"]; got == nil || got.Subject != "lazycat-local" {
		t.Fatalf("expected oidc identity binding, got %#v", got)
	}
}

func TestBindOIDCProfileRejectsOIDCBoundToAnotherAccount(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	if err := repo.Create(context.Background(), &entities.User{
		ID:           "user-a",
		Status:       "active",
		Email:        "a@example.com",
		Role:         roleOwner,
		AuthProvider: "oidc",
		OIDCSubject:  stringPtr("lazycat-a"),
	}); err != nil {
		t.Fatalf("seed user a: %v", err)
	}
	if err := repo.Create(context.Background(), &entities.User{ID: "user-b", Status: "active", Email: "b@example.com", Role: roleWarehouseClerk}); err != nil {
		t.Fatalf("seed user b: %v", err)
	}
	service := New(repo)

	_, err := service.BindOIDCProfile(context.Background(), "user-b", OIDCProfile{Subject: "lazycat-a"})
	if err == nil || err.Error() != "OIDC_ALREADY_BOUND" {
		t.Fatalf("expected OIDC_ALREADY_BOUND, got %v", err)
	}
}

func TestBindOIDCProfileRejectsAccountBoundToAnotherOIDC(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	identities := newFakeIdentityRepo()
	if err := repo.Create(context.Background(), &entities.User{
		ID:           "user-a",
		Status:       "active",
		Email:        "a@example.com",
		Role:         roleOwner,
		AuthProvider: "oidc",
		OIDCSubject:  stringPtr("lazycat-old"),
	}); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if err := identities.Create(context.Background(), &entities.UserIdentityBinding{
		ID:       "binding-a",
		UserID:   "user-a",
		Provider: "oidc",
		Subject:  "lazycat-old",
	}); err != nil {
		t.Fatalf("seed binding: %v", err)
	}
	service := New(repo).(*Service)
	service.WithUserIdentityBindings(identities)

	_, err := service.BindOIDCProfile(context.Background(), "user-a", OIDCProfile{Subject: "lazycat-new"})
	if err == nil || err.Error() != "OIDC_ACCOUNT_HAS_BINDING" {
		t.Fatalf("expected OIDC_ACCOUNT_HAS_BINDING, got %v", err)
	}
}

func TestSyncOnePassKeyUserCreatesOwnerForFirstUser(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	service := New(repo)

	result, err := service.SyncOnePassKeyUser(context.Background(), OnePassKeyIdentity{
		UserID:   "lazycat-owner",
		UserRole: "NORMAL",
	})
	if err != nil {
		t.Fatalf("sync onepasskey user: %v", err)
	}
	if result.User.Role != roleOwner {
		t.Fatalf("expected first onepasskey user to become owner, got %q", result.User.Role)
	}
	if result.User.AuthProvider != "onepasskey" {
		t.Fatalf("expected auth provider onepasskey, got %q", result.User.AuthProvider)
	}
	if result.User.OIDCSubject != "onepasskey:lazycat-owner" {
		t.Fatalf("expected onepasskey subject onepasskey:lazycat-owner, got %q", result.User.OIDCSubject)
	}
}

func TestSyncOnePassKeyUserCreatesAdminForLazycatAdmin(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	if err := repo.Create(context.Background(), &entities.User{
		ID:           "owner-1",
		Status:       "active",
		Email:        "owner@example.com",
		Nickname:     "owner",
		Role:         roleOwner,
		AuthProvider: "local",
	}); err != nil {
		t.Fatalf("seed owner: %v", err)
	}
	service := New(repo)

	result, err := service.SyncOnePassKeyUser(context.Background(), OnePassKeyIdentity{
		UserID:   "lazycat-admin",
		UserRole: "ADMIN",
	})
	if err != nil {
		t.Fatalf("sync onepasskey admin: %v", err)
	}
	if result.User.Role != "admin" {
		t.Fatalf("expected lazycat admin to become app admin, got %q", result.User.Role)
	}
}

func TestLoginWithWechatCodeCreatesOwnerForFirstUser(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	exchanger := &fakeWechatExchanger{
		enabled: true,
		session: WechatSession{OpenID: "OPENID_001", UnionID: "UNION_001"},
	}
	service := New(repo).(*Service)
	service.WithWechatCodeExchanger(exchanger)

	result, err := service.LoginWithWechatCode(context.Background(), WechatLoginParams{Code: "wx-code"})
	if err != nil {
		t.Fatalf("login with wechat code: %v", err)
	}
	if exchanger.code != "wx-code" {
		t.Fatalf("expected exchanger to receive wx-code, got %q", exchanger.code)
	}
	if result.User.Role != roleOwner {
		t.Fatalf("expected first wechat user to become owner, got %q", result.User.Role)
	}
	if result.User.AuthProvider != "wechat" {
		t.Fatalf("expected auth provider wechat, got %q", result.User.AuthProvider)
	}
	if result.User.OIDCSubject != "wechat:OPENID_001" {
		t.Fatalf("expected wechat subject, got %q", result.User.OIDCSubject)
	}
	if result.User.Email != "openid_001@wechat.local" {
		t.Fatalf("expected generated wechat email, got %q", result.User.Email)
	}
}

func TestLoginWithWechatCodeReusesExistingOpenID(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	exchanger := &fakeWechatExchanger{
		enabled: true,
		session: WechatSession{OpenID: "openid-reuse"},
	}
	service := New(repo).(*Service)
	service.WithWechatCodeExchanger(exchanger)

	first, err := service.LoginWithWechatCode(context.Background(), WechatLoginParams{Code: "first-code"})
	if err != nil {
		t.Fatalf("first wechat login: %v", err)
	}
	second, err := service.LoginWithWechatCode(context.Background(), WechatLoginParams{Code: "second-code"})
	if err != nil {
		t.Fatalf("second wechat login: %v", err)
	}
	if second.User.ID != first.User.ID {
		t.Fatalf("expected existing wechat user to be reused, got %q want %q", second.User.ID, first.User.ID)
	}
}

func TestLoginWithWechatCodeRequiresBindingWhenUsersExist(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	if err := repo.Create(context.Background(), &entities.User{
		ID:           "official-1",
		Status:       "active",
		Email:        "owner@example.com",
		Nickname:     "owner",
		Role:         roleOwner,
		AuthProvider: "local",
	}); err != nil {
		t.Fatalf("seed official user: %v", err)
	}
	service := New(repo).(*Service)
	service.WithUserIdentityBindings(newFakeIdentityRepo())
	service.WithWechatCodeExchanger(&fakeWechatExchanger{
		enabled: true,
		session: WechatSession{OpenID: "openid-unbound"},
	})

	_, err := service.LoginWithWechatCode(context.Background(), WechatLoginParams{Code: "wx-code"})
	if err == nil || err.Error() != "WECHAT_ACCOUNT_UNBOUND" {
		t.Fatalf("expected WECHAT_ACCOUNT_UNBOUND, got %v", err)
	}
}

func TestBindWechatCodeBindsOfficialAccountAndLoginReusesIt(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	identities := newFakeIdentityRepo()
	official := &entities.User{
		ID:           "official-1",
		Status:       "active",
		Email:        "owner@example.com",
		Nickname:     "owner",
		Role:         roleOwner,
		AuthProvider: "local",
	}
	if err := repo.Create(context.Background(), official); err != nil {
		t.Fatalf("seed official user: %v", err)
	}
	exchanger := &fakeWechatExchanger{
		enabled: true,
		session: WechatSession{OpenID: "openid-bind"},
	}
	service := New(repo).(*Service)
	service.WithUserIdentityBindings(identities)
	service.WithWechatCodeExchanger(exchanger)

	bound, err := service.BindWechatCode(context.Background(), official.ID, WechatLoginParams{Code: "bind-code"})
	if err != nil {
		t.Fatalf("bind wechat: %v", err)
	}
	if !bound.User.WechatBound {
		t.Fatalf("expected bound result to mark wechat_bound")
	}
	if got := identities.byUserProvider[official.ID+":wechat"]; got == nil || got.Subject != "openid-bind" {
		t.Fatalf("expected identity binding for official user, got %#v", got)
	}

	loggedIn, err := service.LoginWithWechatCode(context.Background(), WechatLoginParams{Code: "login-code"})
	if err != nil {
		t.Fatalf("login with bound wechat: %v", err)
	}
	if loggedIn.User.ID != official.ID {
		t.Fatalf("expected wechat login to reuse official user %q, got %q", official.ID, loggedIn.User.ID)
	}
	if !loggedIn.User.WechatBound {
		t.Fatalf("expected wechat_bound after login")
	}
}

func TestBindWechatCodeRejectsWechatBoundToAnotherAccount(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	identities := newFakeIdentityRepo()
	if err := repo.Create(context.Background(), &entities.User{ID: "user-a", Status: "active", Email: "a@example.com", Role: roleOwner}); err != nil {
		t.Fatalf("seed user a: %v", err)
	}
	if err := repo.Create(context.Background(), &entities.User{ID: "user-b", Status: "active", Email: "b@example.com", Role: roleWarehouseClerk}); err != nil {
		t.Fatalf("seed user b: %v", err)
	}
	if err := identities.Create(context.Background(), &entities.UserIdentityBinding{
		ID:       "binding-a",
		UserID:   "user-a",
		Provider: "wechat",
		Subject:  "openid-a",
	}); err != nil {
		t.Fatalf("seed binding: %v", err)
	}
	service := New(repo).(*Service)
	service.WithUserIdentityBindings(identities)
	service.WithWechatCodeExchanger(&fakeWechatExchanger{enabled: true, session: WechatSession{OpenID: "openid-a"}})

	_, err := service.BindWechatCode(context.Background(), "user-b", WechatLoginParams{Code: "bind-code"})
	if err == nil || err.Error() != "WECHAT_ALREADY_BOUND" {
		t.Fatalf("expected WECHAT_ALREADY_BOUND, got %v", err)
	}
}

func TestLoginWithWechatCodeRequiresConfiguredExchanger(t *testing.T) {
	t.Parallel()

	service := New(newFakeUserRepo())
	_, err := service.LoginWithWechatCode(context.Background(), WechatLoginParams{Code: "wx-code"})
	if err == nil || err.Error() != "WECHAT_LOGIN_DISABLED" {
		t.Fatalf("expected WECHAT_LOGIN_DISABLED, got %v", err)
	}
}

func TestSyncOnePassKeyUserKeepsExistingLocalRole(t *testing.T) {
	t.Parallel()

	repo := newFakeUserRepo()
	service := New(repo)

	registered, err := service.Register(context.Background(), RegisterParams{
		Email:    "lazycat-user@onepasskey.local",
		Password: "password123",
		Nickname: "本地成员",
	})
	if err != nil {
		t.Fatalf("seed local user: %v", err)
	}

	result, err := service.SyncOnePassKeyUser(context.Background(), OnePassKeyIdentity{
		UserID:   "lazycat-user",
		UserRole: "ADMIN",
		Config: OnePassKeyConfig{
			SubjectPrefix: "",
		},
	})
	if err != nil {
		t.Fatalf("sync onepasskey existing user: %v", err)
	}
	if result.User.ID != registered.User.ID {
		t.Fatalf("expected onepasskey sync to reuse local user, got %q want %q", result.User.ID, registered.User.ID)
	}
	if result.User.Role != registered.User.Role {
		t.Fatalf("expected existing local role to stay %q, got %q", registered.User.Role, result.User.Role)
	}
	if result.User.AuthProvider != "onepasskey" {
		t.Fatalf("expected auth provider onepasskey, got %q", result.User.AuthProvider)
	}
}
