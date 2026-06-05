package wire

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"cloudpsi-backend/configs"
	"cloudpsi-backend/internal/infrastructure/support/logger"
	"cloudpsi-backend/internal/infrastructure/support/security"
	"cloudpsi-backend/internal/interface/restful/livesync"
	authUC "cloudpsi-backend/internal/usecase/auth"
	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

func testApplicationDeps(cfg *configs.Config) applicationDeps {
	return applicationDeps{
		loadConfig: func() *configs.Config {
			return cfg
		},
		provideDB: func(*configs.Config) (*gorm.DB, error) {
			return nil, nil
		},
		provideLogger: func() (logger.Contract, error) {
			return nil, nil
		},
		providePostgresPool: func(context.Context, *configs.Config) (*pgxpool.Pool, error) {
			return nil, nil
		},
		provideJWTService: func(*configs.Config) *security.JWTService {
			return nil
		},
		provideOIDCManager: func(context.Context, *configs.Config) (*authUC.Manager, error) {
			return nil, nil
		},
		provideRepositories: func(*gorm.DB, *pgxpool.Pool) Repos {
			return Repos{}
		},
		provideUsecases: func(*configs.Config, *gorm.DB, Repos, *security.JWTService) usecaseSet {
			return usecaseSet{}
		},
		provideLiveSyncBus: func() livesync.Bus {
			return livesync.NewHub()
		},
		seedSupplyChainData: func(*gorm.DB) error {
			return nil
		},
		provideHTTPServer: func(server *http.Server, _ *configs.Config, _ usecaseSet, _ *security.JWTService, _ *authUC.Manager, _ *gorm.DB, _ Repos, _ livesync.Bus) *http.Server {
			server.Handler = http.NewServeMux()
			return server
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
				deps.provideDB = func(*configs.Config) (*gorm.DB, error) { return nil, err }
			},
		},
		{
			name: "logger",
			patch: func(deps *applicationDeps, err error) {
				deps.provideLogger = func() (logger.Contract, error) { return nil, err }
			},
		},
		{
			name: "postgres",
			patch: func(deps *applicationDeps, err error) {
				deps.providePostgresPool = func(context.Context, *configs.Config) (*pgxpool.Pool, error) { return nil, err }
			},
		},
		{
			name: "oidc",
			patch: func(deps *applicationDeps, err error) {
				deps.provideOIDCManager = func(context.Context, *configs.Config) (*authUC.Manager, error) { return nil, err }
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
		deps.provideDB == nil ||
		deps.provideLogger == nil ||
		deps.providePostgresPool == nil ||
		deps.provideJWTService == nil ||
		deps.provideOIDCManager == nil ||
		deps.provideRepositories == nil ||
		deps.provideUsecases == nil ||
		deps.provideLiveSyncBus == nil ||
		deps.seedSupplyChainData == nil ||
		deps.provideHTTPServer == nil {
		t.Fatal("expected all default application deps to be initialized")
	}
}
