package wire

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"cloudpsi-backend/configs"
	"cloudpsi-backend/internal/bootstrap"
	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/repositories"
	cacheinfra "cloudpsi-backend/internal/infrastructure/support/cache"
	"cloudpsi-backend/internal/infrastructure/support/logger"
	"cloudpsi-backend/internal/infrastructure/support/security"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/livesync"
	authService "cloudpsi-backend/internal/usecase/auth"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

type testManager struct {
	server *http.Server
}

func (m testManager) Setup() *http.Server {
	m.server.Handler = http.NewServeMux()
	return m.server
}

func testApplicationDeps(cfg *configs.Config) applicationDeps {
	return applicationDeps{
		loadConfig: func() *configs.Config {
			return cfg
		},
		newDB: func(*configs.Config) (*gorm.DB, error) {
			return nil, nil
		},
		newLogger: func() (logger.Contract, error) {
			return nil, nil
		},
		newPostgresPool: func(context.Context, *configs.Config) (*pgxpool.Pool, error) {
			return nil, nil
		},
		newJWTService: func(*configs.Config) *security.JWTService {
			return nil
		},
		newOIDCManager: func(context.Context, *configs.Config) (*authService.Manager, error) {
			return nil, nil
		},
		newRepositorySet: func(*gorm.DB, *pgxpool.Pool) repositorySet {
			return repositorySet{}
		},
		newUsecaseSet: func(*configs.Config, repositorySet, *security.JWTService) usecaseSet {
			return usecaseSet{}
		},
		newAuthorization: func(repositories.Querier) (authdomain.Contract, error) {
			return nil, nil
		},
		seedAuthorizationPolicies: func(context.Context, authdomain.Contract) error {
			return nil
		},
		newCache: func(configs.CacheConfig) (cacheinfra.Contract, func() error, error) {
			return nil, nil, nil
		},
		newLiveSyncBus: func() livesync.Bus {
			return livesync.NewHub()
		},
		seedSupplyChainData: func(context.Context, bootstrap.SupplyChainSeedRepos) error {
			return nil
		},
		newManager: func(server *http.Server, _ *controllers.Controllers, _ *security.JWTService, _ repositories.User, _ repositories.Querier, _ authdomain.ScopeResolver, _ authdomain.Contract) managerSetup {
			return testManager{server: server}
		},
	}
}

func TestNewApplicationWithDepsSuccess(t *testing.T) {
	cfg := &configs.Config{Server: configs.ServerConfig{Addr: ":18080"}}

	app, err := newApplicationWithDeps(context.Background(), cfg, testApplicationDeps(cfg))
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if app == nil || app.Config != cfg {
		t.Fatalf("expected application to keep provided config, got %#v", app)
	}
	if app.Server == nil || app.Server.Addr != ":18080" || app.Server.Handler == nil {
		t.Fatalf("unexpected server %#v", app.Server)
	}
	if app.LiveSyncBus == nil {
		t.Fatal("expected live sync bus to be retained")
	}
}

func TestNewApplicationWithDepsLoadsMissingConfig(t *testing.T) {
	cfg := &configs.Config{Server: configs.ServerConfig{Addr: ":18081"}}
	deps := testApplicationDeps(cfg)

	app, err := newApplicationWithDeps(context.Background(), nil, deps)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if app.Config != cfg {
		t.Fatalf("expected loaded config to be used, got %#v", app.Config)
	}
}

func TestNewApplicationWithDepsFailureBranches(t *testing.T) {
	cfg := &configs.Config{Server: configs.ServerConfig{Addr: ":18082"}}

	cases := []struct {
		name  string
		patch func(*applicationDeps, error)
	}{
		{
			name: "database",
			patch: func(deps *applicationDeps, err error) {
				deps.newDB = func(*configs.Config) (*gorm.DB, error) { return nil, err }
			},
		},
		{
			name: "logger",
			patch: func(deps *applicationDeps, err error) {
				deps.newLogger = func() (logger.Contract, error) { return nil, err }
			},
		},
		{
			name: "postgres",
			patch: func(deps *applicationDeps, err error) {
				deps.newPostgresPool = func(context.Context, *configs.Config) (*pgxpool.Pool, error) { return nil, err }
			},
		},
		{
			name: "oidc",
			patch: func(deps *applicationDeps, err error) {
				deps.newOIDCManager = func(context.Context, *configs.Config) (*authService.Manager, error) { return nil, err }
			},
		},
		{
			name: "authorization",
			patch: func(deps *applicationDeps, err error) {
				deps.newAuthorization = func(repositories.Querier) (authdomain.Contract, error) { return nil, err }
			},
		},
		{
			name: "authorization-seed",
			patch: func(deps *applicationDeps, err error) {
				deps.seedAuthorizationPolicies = func(context.Context, authdomain.Contract) error { return err }
			},
		},
		{
			name: "cache",
			patch: func(deps *applicationDeps, err error) {
				deps.newCache = func(configs.CacheConfig) (cacheinfra.Contract, func() error, error) {
					return nil, nil, err
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expected := errors.New(tc.name + " failed")
			deps := testApplicationDeps(cfg)
			tc.patch(&deps, expected)

			if _, err := newApplicationWithDeps(context.Background(), cfg, deps); !errors.Is(err, expected) {
				t.Fatalf("expected %v, got %v", expected, err)
			}
		})
	}
}

func TestDefaultApplicationDepsAreWired(t *testing.T) {
	deps := defaultApplicationDeps()
	if deps.loadConfig == nil ||
		deps.newDB == nil ||
		deps.newLogger == nil ||
		deps.newPostgresPool == nil ||
		deps.newJWTService == nil ||
		deps.newOIDCManager == nil ||
		deps.newRepositorySet == nil ||
		deps.newUsecaseSet == nil ||
		deps.newAuthorization == nil ||
		deps.seedAuthorizationPolicies == nil ||
		deps.newCache == nil ||
		deps.newLiveSyncBus == nil ||
		deps.seedSupplyChainData == nil ||
		deps.newManager == nil {
		t.Fatal("expected all default application deps to be initialized")
	}
}

func TestApplicationStopClosesCache(t *testing.T) {
	closed := false
	app := &Application{
		Server: &http.Server{},
		closeCache: func() error {
			closed = true
			return nil
		},
	}

	if err := app.Stop(); err != nil {
		t.Fatalf("stop app: %v", err)
	}
	if !closed {
		t.Fatal("expected cache closer to be called")
	}
}

func TestNewCacheServiceUsesMemoryWhenHostEmpty(t *testing.T) {
	t.Parallel()

	cacheSvc, closeCache, err := newCacheService(configs.CacheConfig{
		Namespace:         "cloudpsi-test",
		DefaultTTLSeconds: 1,
	})
	if err != nil {
		t.Fatalf("new cache service: %v", err)
	}
	t.Cleanup(func() { _ = closeCache() })

	ctx := context.Background()
	if err := cacheSvc.Set(ctx, "key", []byte("value"), time.Second); err != nil {
		t.Fatalf("set cache: %v", err)
	}
	got, err := cacheSvc.Get(ctx, "key")
	if err != nil {
		t.Fatalf("get cache: %v", err)
	}
	if string(got) != "value" {
		t.Fatalf("unexpected cache value %q", string(got))
	}
}
