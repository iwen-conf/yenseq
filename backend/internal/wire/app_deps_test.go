package wire

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"cloudpsi-backend/configs"
	"cloudpsi-backend/internal/bootstrap"
	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/repositories"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	storagegateway "cloudpsi-backend/internal/infrastructure/gateways/storage"
	cacheinfra "cloudpsi-backend/internal/infrastructure/support/cache"
	"cloudpsi-backend/internal/infrastructure/support/logger"
	"cloudpsi-backend/internal/infrastructure/support/security"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/livesync"
	authService "cloudpsi-backend/internal/usecase/auth"
	setattachmentService "cloudpsi-backend/internal/usecase/settlementattachment"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type testManager struct {
	server *http.Server
}

type testLogger struct {
	sync func() error
}

func (l testLogger) Logger() *zap.Logger {
	return zap.NewNop()
}

func (l testLogger) Sugar() *zap.SugaredLogger {
	return zap.NewNop().Sugar()
}

func (l testLogger) Sync() error {
	if l.sync != nil {
		return l.sync()
	}
	return nil
}

func (testLogger) Debug(string, ...zap.Field) {}
func (testLogger) Info(string, ...zap.Field)  {}
func (testLogger) Warn(string, ...zap.Field)  {}
func (testLogger) Error(string, ...zap.Field) {}
func (testLogger) Debugf(string, ...interface{}) {
}
func (testLogger) Infof(string, ...interface{}) {
}
func (testLogger) Warnf(string, ...interface{}) {
}
func (testLogger) Errorf(string, ...interface{}) {
}

type testSettlementAttachmentService struct {
	sweepErr error
}

func (s testSettlementAttachmentService) Store(context.Context, setattachmentService.StoreParams) (*setattachmentService.StoredAttachment, error) {
	return nil, nil
}

func (s testSettlementAttachmentService) Get(context.Context, string) (*setattachmentService.AttachmentFile, error) {
	return nil, nil
}

func (s testSettlementAttachmentService) Sweep(context.Context) error {
	return s.sweepErr
}

func (s testSettlementAttachmentService) Directory() string {
	return ""
}

func (m testManager) Setup() *http.Server {
	m.server.Handler = http.NewServeMux()
	return m.server
}

func testApplicationDeps(cfg *configs.Config) applicationDeps {
	return applicationDeps{
		runBootstrap: func(*configs.Config) error {
			return nil
		},
		loadConfig: func() *configs.Config {
			return cfg
		},
		newDB: func(*configs.Config) (*gorm.DB, error) {
			return nil, nil
		},
		newLogger: func() (logger.Contract, error) {
			return nil, nil
		},
		connectPostgres: func(context.Context, *configs.Config) (*pgxpool.Pool, error) {
			return nil, nil
		},
		applyPostgresMigrations: func(context.Context, *pgxpool.Pool) error {
			return nil
		},
		newSettlementAttachmentStorage: func(*configs.Config) (storagegateway.Contract, error) {
			return nil, nil
		},
		newJWT: func(*configs.Config) (*security.JWTService, error) {
			return nil, nil
		},
		newOIDC: func(context.Context, *configs.Config) (*authService.Manager, error) {
			return nil, nil
		},
		newWechatMiniProgram: func(*configs.Config) authService.WechatCodeExchanger {
			return nil
		},
		newRepositorySet: func(*gorm.DB, *pgxpool.Pool) repositorySet {
			return repositorySet{}
		},
		newUsecaseSet: func(*configs.Config, *gorm.DB, repositorySet, *security.JWTService, authService.WechatCodeExchanger, cacheinfra.Contract, storagegateway.Contract) (usecaseSet, error) {
			return usecaseSet{settlementAttachment: testSettlementAttachmentService{}}, nil
		},
		newAuthz: func(repositories.Querier) (authdomain.Contract, error) {
			return nil, nil
		},
		seedPolicies: func(context.Context, authdomain.Contract) error {
			return nil
		},
		newCache: func(configs.CacheConfig) (cacheinfra.Contract, func() error, error) {
			return nil, nil, nil
		},
		newLiveSyncBus: func() livesync.Bus {
			return livesync.NewHub()
		},
		seedSupplyChain: func(context.Context, bootstrap.SupplyChainSeedRepos) error {
			return nil
		},
		backfillLegacyData: func(context.Context, repositories.Querier) error {
			return nil
		},
		newManager: func(server *http.Server, _ *controllers.Controllers, _ *security.JWTService, _ repositories.User, _ repositories.Querier, _ authdomain.ScopeResolver, _ authdomain.Contract, _ int64) managerSetup {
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

func TestNewApplicationWithDepsSkipsSQLiteWhenPostgresEnabled(t *testing.T) {
	cfg := &configs.Config{
		Server: configs.ServerConfig{Addr: ":18082"},
		Database: configs.DatabaseConfig{
			PostgresDSN: "postgres://cloudpsi@example.com/cloudpsi",
		},
	}
	dbCalled := false
	deps := testApplicationDeps(cfg)
	deps.newDB = func(*configs.Config) (*gorm.DB, error) {
		dbCalled = true
		return nil, nil
	}
	deps.newRepositorySet = func(db *gorm.DB, pool *pgxpool.Pool) repositorySet {
		if db != nil {
			t.Fatalf("expected sqlite db to be nil in postgres mode, got %#v", db)
		}
		return repositorySet{}
	}

	app, err := newApplicationWithDeps(context.Background(), cfg, deps)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if dbCalled {
		t.Fatal("expected sqlite database initialization to be skipped")
	}
	if app.Database != nil {
		t.Fatalf("expected postgres database handle to match fake nil pool, got %#v", app.Database)
	}
	if app.sqlite != nil {
		t.Fatalf("expected sqlite compatibility handle to be nil in postgres mode, got %#v", app.sqlite)
	}
}

func TestNewApplicationWithDepsFailureBranches(t *testing.T) {
	cfg := &configs.Config{Server: configs.ServerConfig{Addr: ":18082"}}

	cases := []struct {
		name  string
		want  string
		patch func(*applicationDeps, error)
	}{
		{
			name: "bootstrap",
			want: "bootstrap failed: bootstrap failed",
			patch: func(deps *applicationDeps, err error) {
				deps.runBootstrap = func(*configs.Config) error { return err }
			},
		},
		{
			name: "database",
			want: "init sqlite database failed: database failed",
			patch: func(deps *applicationDeps, err error) {
				deps.newDB = func(*configs.Config) (*gorm.DB, error) { return nil, err }
			},
		},
		{
			name: "logger",
			want: "init logger failed: logger failed",
			patch: func(deps *applicationDeps, err error) {
				deps.newLogger = func() (logger.Contract, error) { return nil, err }
			},
		},
		{
			name: "postgres",
			want: "connect postgres failed: postgres failed",
			patch: func(deps *applicationDeps, err error) {
				deps.connectPostgres = func(context.Context, *configs.Config) (*pgxpool.Pool, error) { return nil, err }
			},
		},
		{
			name: "postgres-migrations",
			want: "apply postgres migrations failed: postgres-migrations failed",
			patch: func(deps *applicationDeps, err error) {
				deps.applyPostgresMigrations = func(context.Context, *pgxpool.Pool) error { return err }
			},
		},
		{
			name: "jwt",
			want: "init jwt service failed: jwt failed",
			patch: func(deps *applicationDeps, err error) {
				deps.newJWT = func(*configs.Config) (*security.JWTService, error) { return nil, err }
			},
		},
		{
			name: "oidc",
			want: "init oidc manager failed: oidc failed",
			patch: func(deps *applicationDeps, err error) {
				deps.newOIDC = func(context.Context, *configs.Config) (*authService.Manager, error) { return nil, err }
			},
		},
		{
			name: "authorization",
			want: "init authorization service failed: authorization failed",
			patch: func(deps *applicationDeps, err error) {
				deps.newAuthz = func(repositories.Querier) (authdomain.Contract, error) { return nil, err }
			},
		},
		{
			name: "authorization-seed",
			want: "seed authorization policies failed: authorization-seed failed",
			patch: func(deps *applicationDeps, err error) {
				deps.seedPolicies = func(context.Context, authdomain.Contract) error { return err }
			},
		},
		{
			name: "cache",
			want: "init cache service failed: cache failed",
			patch: func(deps *applicationDeps, err error) {
				deps.newCache = func(configs.CacheConfig) (cacheinfra.Contract, func() error, error) {
					return nil, nil, err
				}
			},
		},
		{
			name: "settlement-attachment-storage",
			want: "init settlement attachment storage failed: settlement-attachment-storage failed",
			patch: func(deps *applicationDeps, err error) {
				deps.newSettlementAttachmentStorage = func(*configs.Config) (storagegateway.Contract, error) {
					return nil, err
				}
			},
		},
		{
			name: "usecases",
			want: "init usecases failed: usecases failed",
			patch: func(deps *applicationDeps, err error) {
				deps.newUsecaseSet = func(*configs.Config, *gorm.DB, repositorySet, *security.JWTService, authService.WechatCodeExchanger, cacheinfra.Contract, storagegateway.Contract) (usecaseSet, error) {
					return usecaseSet{}, err
				}
			},
		},
		{
			name: "runtime-seed",
			want: "seed runtime data failed: seed supply chain data failed: runtime-seed failed",
			patch: func(deps *applicationDeps, err error) {
				deps.seedSupplyChain = func(context.Context, bootstrap.SupplyChainSeedRepos) error {
					return err
				}
			},
		},
		{
			name: "legacy-backfill",
			want: "backfill legacy data failed: legacy-backfill failed",
			patch: func(deps *applicationDeps, err error) {
				deps.backfillLegacyData = func(context.Context, repositories.Querier) error {
					return err
				}
			},
		},
		{
			name: "attachment-sweep",
			want: "sweep settlement attachment storage failed: attachment-sweep failed",
			patch: func(deps *applicationDeps, err error) {
				deps.newUsecaseSet = func(*configs.Config, *gorm.DB, repositorySet, *security.JWTService, authService.WechatCodeExchanger, cacheinfra.Contract, storagegateway.Contract) (usecaseSet, error) {
					return usecaseSet{settlementAttachment: testSettlementAttachmentService{sweepErr: err}}, nil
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
			} else if err.Error() != tc.want {
				t.Fatalf("expected error %q, got %q", tc.want, err.Error())
			}
		})
	}
}

func TestNewApplicationWithDepsCleansInitializedResourcesOnFailure(t *testing.T) {
	cfg := &configs.Config{
		Server: configs.ServerConfig{Addr: ":18083"},
		Database: configs.DatabaseConfig{
			SQLiteDSN: "file:" + strings.ReplaceAll(t.Name(), "/", "_") + "?mode=memory&cache=shared",
		},
	}
	expected := errors.New("usecases failed")
	var opened *gorm.DB
	loggerClosed := false
	cacheClosed := false
	deps := testApplicationDeps(cfg)
	deps.newDB = func(*configs.Config) (*gorm.DB, error) {
		db, err := sqlite.OpenDB(cfg.Database.SQLiteDSN)
		opened = db
		return db, err
	}
	deps.newLogger = func() (logger.Contract, error) {
		return testLogger{sync: func() error {
			loggerClosed = true
			return nil
		}}, nil
	}
	deps.newCache = func(configs.CacheConfig) (cacheinfra.Contract, func() error, error) {
		return nil, func() error {
			cacheClosed = true
			return nil
		}, nil
	}
	deps.newUsecaseSet = func(*configs.Config, *gorm.DB, repositorySet, *security.JWTService, authService.WechatCodeExchanger, cacheinfra.Contract, storagegateway.Contract) (usecaseSet, error) {
		return usecaseSet{}, expected
	}

	if _, err := newApplicationWithDeps(context.Background(), cfg, deps); !errors.Is(err, expected) {
		t.Fatalf("expected %v, got %v", expected, err)
	}
	if opened == nil {
		t.Fatal("expected sqlite database to be opened")
	}
	sqlDB, err := opened.DB()
	if err != nil {
		t.Fatalf("unwrap sqlite database: %v", err)
	}
	if err := sqlDB.Ping(); err == nil {
		t.Fatal("expected sqlite database to be closed after startup failure")
	}
	if !loggerClosed {
		t.Fatal("expected logger to be closed after startup failure")
	}
	if !cacheClosed {
		t.Fatal("expected cache to be closed after startup failure")
	}
}

func TestDefaultApplicationDepsAreWired(t *testing.T) {
	deps := defaultApplicationDeps()
	if deps.runBootstrap == nil ||
		deps.loadConfig == nil ||
		deps.newDB == nil ||
		deps.newLogger == nil ||
		deps.connectPostgres == nil ||
		deps.applyPostgresMigrations == nil ||
		deps.newSettlementAttachmentStorage == nil ||
		deps.newJWT == nil ||
		deps.newOIDC == nil ||
		deps.newRepositorySet == nil ||
		deps.newUsecaseSet == nil ||
		deps.newAuthz == nil ||
		deps.seedPolicies == nil ||
		deps.newCache == nil ||
		deps.newLiveSyncBus == nil ||
		deps.seedSupplyChain == nil ||
		deps.newManager == nil {
		t.Fatal("expected all default application deps to be initialized")
	}
}

func TestApplicationStopClosesCache(t *testing.T) {
	closed := false
	app := &Application{
		Server: &http.Server{},
		closeResources: func() error {
			closed = true
			return nil
		},
	}

	if err := app.Stop(); err != nil {
		t.Fatalf("stop app: %v", err)
	}
	if !closed {
		t.Fatal("expected resource closer to be called")
	}
}

func TestCombineClosersRunsAllAndReturnsFirstError(t *testing.T) {
	firstErr := errors.New("first")
	secondErr := errors.New("second")
	called := make([]string, 0, 3)

	closer := combineClosers(
		func() error {
			called = append(called, "first")
			return firstErr
		},
		nil,
		func() error {
			called = append(called, "second")
			return secondErr
		},
		func() error {
			called = append(called, "third")
			return nil
		},
	)

	if err := closer(); !errors.Is(err, firstErr) {
		t.Fatalf("expected first error, got %v", err)
	}
	if strings.Join(called, ",") != "first,second,third" {
		t.Fatalf("expected all non-nil closers to run, got %v", called)
	}
}

func TestApplicationStartAndStopShutsDownCleanly(t *testing.T) {
	addr := freeTCPAddr(t)
	app := &Application{
		Server: &http.Server{
			Addr: addr,
			Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}),
		},
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- app.Start()
	}()

	waitForHTTPServer(t, addr)

	resp, err := http.Get("http://" + addr)
	if err != nil {
		t.Fatalf("get test server: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d", resp.StatusCode)
	}

	if err := app.Stop(); err != nil {
		t.Fatalf("stop app: %v", err)
	}

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("expected Start to exit cleanly after Stop, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Start to exit")
	}
}

func TestApplicationStartReturnsListenErrors(t *testing.T) {
	t.Parallel()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	defer func() { _ = listener.Close() }()

	app := &Application{
		Server: &http.Server{
			Addr:    listener.Addr().String(),
			Handler: http.NewServeMux(),
		},
	}

	err = app.Start()
	if err == nil {
		t.Fatal("expected start failure")
	}
	if !strings.Contains(err.Error(), "server start failed") {
		t.Fatalf("unexpected start error: %v", err)
	}
}

func TestApplicationHealthCheck(t *testing.T) {
	t.Parallel()

	db, err := sqlite.OpenDB("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() {
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			_ = sqlDB.Close()
		}
	})

	if err := (&Application{sqlite: db}).HealthCheck(context.Background()); err != nil {
		t.Fatalf("health check: %v", err)
	}
	if err := (&Application{}).HealthCheck(nil); err != nil {
		t.Fatalf("empty health check: %v", err)
	}
}

func TestApplicationHealthCheckReportsClosedSQLite(t *testing.T) {
	t.Parallel()

	db, err := sqlite.OpenDB("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("unwrap db: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}

	if err := (&Application{sqlite: db}).HealthCheck(context.Background()); err == nil {
		t.Fatal("expected health check to fail for closed database")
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

func freeTCPAddr(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve tcp addr: %v", err)
	}
	defer func() { _ = listener.Close() }()

	return listener.Addr().String()
}

func waitForHTTPServer(t *testing.T, addr string) {
	t.Helper()

	client := &http.Client{Timeout: 100 * time.Millisecond}
	deadline := time.Now().Add(3 * time.Second)
	url := "http://" + addr
	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			_ = resp.Body.Close()
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("server at %s did not start in time", addr)
}
