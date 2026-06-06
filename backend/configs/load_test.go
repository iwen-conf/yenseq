package configs

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadWithPrecedence(t *testing.T) {
	t.Parallel()

	configPath := writeConfigFile(t, `
[server]
addr = ":7001"

[database]
sqlite_dsn = "file-db.sqlite3"

[jwt]
secret = "file-secret"

[backup]
dir = "file-backups"

[cache]
namespace = "file-cache"
default_ttl_seconds = 120
host = "file-redis"
port = 6380
password = "file-cache-secret"
db = 2
session_ttl_seconds = 1800

[ai_query]
llm_provider = "file-provider"
llm_endpoint = "https://file.example.com"
llm_model = "file-model"
llm_api_key = "file-key"
`)

	t.Run("flag_over_env_over_file", func(t *testing.T) {
		cfg := mustLoadForTest(t, []string{
			"-addr=:9001",
			"-db=flag-db.sqlite3",
			"-jwt-secret=flag-secret",
			"-backup-dir=flag-backups",
			"-ai-query-llm-endpoint=https://flag.example.com",
		}, map[string]string{
			envAddr:            ":8001",
			envSQLiteDSN:       "env-db.sqlite3",
			envJWTSecret:       "env-secret",
			envBackupDir:       "env-backups",
			envCacheNamespace:  "env-cache",
			envAIQueryEndpoint: "https://env.example.com",
		}, configPath)

		if cfg.Server.Addr != ":9001" {
			t.Fatalf("expected flag addr, got %q", cfg.Server.Addr)
		}
		if cfg.Database.SQLiteDSN != "flag-db.sqlite3" {
			t.Fatalf("expected flag db, got %q", cfg.Database.SQLiteDSN)
		}
		if cfg.JWT.Secret != "flag-secret" {
			t.Fatalf("expected flag jwt, got %q", cfg.JWT.Secret)
		}
		if cfg.Backup.Dir != "flag-backups" {
			t.Fatalf("expected flag backup dir, got %q", cfg.Backup.Dir)
		}
		if cfg.Cache.Namespace != "env-cache" {
			t.Fatalf("expected env cache namespace, got %q", cfg.Cache.Namespace)
		}
		if cfg.AIQuery.Endpoint != "https://flag.example.com" {
			t.Fatalf("expected flag ai endpoint, got %q", cfg.AIQuery.Endpoint)
		}
	})

	t.Run("env_over_file", func(t *testing.T) {
		cfg := mustLoadForTest(t, nil, map[string]string{
			envAddr:      ":8002",
			envSQLiteDSN: "env-db-2.sqlite3",
			envJWTSecret: "env-secret-2",
			envBackupDir: "env-backups-2",
			envCacheHost: "env-redis",
			envCachePort: "6379",
		}, configPath)

		if cfg.Server.Addr != ":8002" {
			t.Fatalf("expected env addr, got %q", cfg.Server.Addr)
		}
		if cfg.Database.SQLiteDSN != "env-db-2.sqlite3" {
			t.Fatalf("expected env db, got %q", cfg.Database.SQLiteDSN)
		}
		if cfg.JWT.Secret != "env-secret-2" {
			t.Fatalf("expected env jwt, got %q", cfg.JWT.Secret)
		}
		if cfg.Backup.Dir != "env-backups-2" {
			t.Fatalf("expected env backup dir, got %q", cfg.Backup.Dir)
		}
		if cfg.Cache.Host != "env-redis" || cfg.Cache.Port != 6379 {
			t.Fatalf("expected env cache connection, got %#v", cfg.Cache)
		}
	})

	t.Run("file_over_default_and_fallbacks", func(t *testing.T) {
		cfg := mustLoadForTest(t, nil, map[string]string{
			"LAZYCAT_AUTH_OIDC_CLIENT_ID": "lazycat-client",
		}, configPath)

		if cfg.Server.Addr != ":7001" {
			t.Fatalf("expected file addr, got %q", cfg.Server.Addr)
		}
		if cfg.Database.SQLiteDSN != "file-db.sqlite3" {
			t.Fatalf("expected file db, got %q", cfg.Database.SQLiteDSN)
		}
		if cfg.JWT.Secret != "file-secret" {
			t.Fatalf("expected file jwt, got %q", cfg.JWT.Secret)
		}
		if cfg.Backup.Dir != "file-backups" {
			t.Fatalf("expected file backup dir, got %q", cfg.Backup.Dir)
		}
		if cfg.Upload.Dir != filepath.Join(".", "cloudpsi-uploads") && cfg.Upload.Dir != "cloudpsi-uploads" {
			t.Fatalf("unexpected derived upload dir: %q", cfg.Upload.Dir)
		}
		if cfg.Upload.MaxSizeBytes != defaultUploadMaxBytes {
			t.Fatalf("expected default upload max size, got %d", cfg.Upload.MaxSizeBytes)
		}
		if cfg.Upload.OrphanTTL != defaultUploadOrphanTTL {
			t.Fatalf("expected default upload orphan ttl, got %s", cfg.Upload.OrphanTTL)
		}
		if cfg.Freight.OverdueThreshold != defaultFreightOverdueThreshold {
			t.Fatalf("expected default freight threshold, got %s", cfg.Freight.OverdueThreshold)
		}
		if cfg.Cache.Namespace != "file-cache" || cfg.Cache.DefaultTTLSeconds != 120 || cfg.Cache.SessionTTLSeconds != 1800 {
			t.Fatalf("expected file cache config, got %#v", cfg.Cache)
		}
		if cfg.Cache.Host != "file-redis" || cfg.Cache.Port != 6380 || cfg.Cache.Password != "file-cache-secret" || cfg.Cache.DB != 2 {
			t.Fatalf("expected file cache connection config, got %#v", cfg.Cache)
		}
		if cfg.OIDC.ClientID != "lazycat-client" {
			t.Fatalf("expected lazycat fallback client id, got %q", cfg.OIDC.ClientID)
		}
		if len(cfg.OIDC.Scopes) != 3 || cfg.OIDC.Scopes[0] != "openid" {
			t.Fatalf("unexpected default scopes: %#v", cfg.OIDC.Scopes)
		}
	})
}

func TestLoadWithDurationAndEnvFields(t *testing.T) {
	t.Parallel()

	cfg := mustLoadForTest(t, nil, map[string]string{
		envUploadDir:               "/tmp/cloudpsi",
		envBackupDir:               "/tmp/cloudpsi/backups",
		envUploadMaxBytes:          "4096",
		envUploadOrphanTTL:         "2h",
		envFreightOverdueThreshold: "48h",
		envCacheNamespace:          "env-cache",
		envCacheDefaultTTLSeconds:  "600",
		envCacheSessionTTLSeconds:  "7200",
		"FRONTEND_BASE_URL":        "https://app.example.com/",
		"OIDC_SCOPES":              "openid,profile,custom",
	}, "")

	if cfg.Upload.Dir != "/tmp/cloudpsi" {
		t.Fatalf("expected upload dir from env, got %q", cfg.Upload.Dir)
	}
	if cfg.Backup.Dir != "/tmp/cloudpsi/backups" {
		t.Fatalf("expected backup dir from env, got %q", cfg.Backup.Dir)
	}
	if cfg.Upload.MaxSizeBytes != 4096 {
		t.Fatalf("expected upload max bytes from env, got %d", cfg.Upload.MaxSizeBytes)
	}
	if cfg.Upload.OrphanTTL != 2*time.Hour {
		t.Fatalf("expected upload orphan ttl from env, got %s", cfg.Upload.OrphanTTL)
	}
	if cfg.Freight.OverdueThreshold != 48*time.Hour {
		t.Fatalf("expected freight threshold from env, got %s", cfg.Freight.OverdueThreshold)
	}
	if cfg.Cache.Namespace != "env-cache" || cfg.Cache.DefaultTTLSeconds != 600 || cfg.Cache.SessionTTLSeconds != 7200 {
		t.Fatalf("expected cache env fields, got %#v", cfg.Cache)
	}
	if cfg.OIDC.FrontendBaseURL != "https://app.example.com" {
		t.Fatalf("expected trimmed frontend base url, got %q", cfg.OIDC.FrontendBaseURL)
	}
	if len(cfg.OIDC.Scopes) != 3 || cfg.OIDC.Scopes[2] != "custom" {
		t.Fatalf("unexpected scopes: %#v", cfg.OIDC.Scopes)
	}
}

func TestLoadWithNexusEnvFields(t *testing.T) {
	t.Parallel()

	cfg := mustLoadForTest(t, nil, map[string]string{
		envNexusEnabled:           "true",
		envNexusServerURL:         "https://guard.example.com/",
		envNexusLicenseKey:        "LIC-001",
		envNexusPublicKeyPEM:      "-----BEGIN PUBLIC KEY-----\\nabc\\n-----END PUBLIC KEY-----",
		envNexusProjectSlug:       "cloudpsi-test",
		envNexusComponentSlug:     "api",
		envNexusAllowSystemTrust:  "true",
		envNexusPinnedSPKIHashes:  "pin-a, pin-b",
		envNexusActivationTimeout: "15s",
		envNexusHeartbeatInterval: "30m",
	}, "")

	if !cfg.Nexus.Enabled {
		t.Fatalf("expected nexus enabled")
	}
	if cfg.Nexus.ServerURL != "https://guard.example.com" {
		t.Fatalf("expected trimmed nexus server url, got %q", cfg.Nexus.ServerURL)
	}
	if cfg.Nexus.LicenseKey != "LIC-001" {
		t.Fatalf("expected license key, got %q", cfg.Nexus.LicenseKey)
	}
	if !strings.Contains(cfg.Nexus.PublicKeyPEM, "\nabc\n") {
		t.Fatalf("expected escaped newlines to be normalized, got %q", cfg.Nexus.PublicKeyPEM)
	}
	if cfg.Nexus.ProjectSlug != "cloudpsi-test" || cfg.Nexus.ComponentSlug != "api" {
		t.Fatalf("unexpected nexus slugs: %#v", cfg.Nexus)
	}
	if !cfg.Nexus.AllowSystemTrust {
		t.Fatalf("expected allow system trust")
	}
	if len(cfg.Nexus.PinnedSPKIHashes) != 2 || cfg.Nexus.PinnedSPKIHashes[1] != "pin-b" {
		t.Fatalf("unexpected pins: %#v", cfg.Nexus.PinnedSPKIHashes)
	}
	if cfg.Nexus.ActivationTimeout != 15*time.Second {
		t.Fatalf("expected activation timeout, got %s", cfg.Nexus.ActivationTimeout)
	}
	if cfg.Nexus.HeartbeatInterval != 30*time.Minute {
		t.Fatalf("expected heartbeat interval, got %s", cfg.Nexus.HeartbeatInterval)
	}
}

func TestLoadWithPostgresEnv(t *testing.T) {
	t.Parallel()

	cfg := mustLoadForTest(t, nil, map[string]string{
		envPostgresDSN:         "postgres://user:pass@localhost:5432/cloudpsi?sslmode=disable",
		envDBMaxConns:          "12",
		envDBMinConns:          "2",
		envDBMaxConnLifetime:   "2h",
		envDBMaxConnIdleTime:   "15m",
		envDBHealthCheckPeriod: "45s",
	}, "")

	if !cfg.Database.PostgresEnabled() {
		t.Fatalf("expected postgres to be enabled")
	}
	if cfg.Database.PostgresDSN == "" {
		t.Fatalf("expected postgres dsn to be loaded")
	}
	if cfg.Database.SQLiteDSN != "" {
		t.Fatalf("expected postgres config to leave sqlite dsn unset, got %q", cfg.Database.SQLiteDSN)
	}
	if cfg.Database.MaxConns != 12 {
		t.Fatalf("expected max conns 12, got %d", cfg.Database.MaxConns)
	}
	if cfg.Database.MinConns != 2 {
		t.Fatalf("expected min conns 2, got %d", cfg.Database.MinConns)
	}
	if cfg.Database.MaxConnLifetime != 2*time.Hour {
		t.Fatalf("expected max conn lifetime 2h, got %s", cfg.Database.MaxConnLifetime)
	}
	if cfg.Database.MaxConnIdleTime != 15*time.Minute {
		t.Fatalf("expected max conn idle 15m, got %s", cfg.Database.MaxConnIdleTime)
	}
	if cfg.Database.HealthCheckPeriod != 45*time.Second {
		t.Fatalf("expected health check 45s, got %s", cfg.Database.HealthCheckPeriod)
	}
	if cfg.Upload.Dir != "cloudpsi-uploads" {
		t.Fatalf("expected postgres upload default independent of sqlite dsn, got %q", cfg.Upload.Dir)
	}
	if cfg.Backup.Dir != "cloudpsi-backups" {
		t.Fatalf("expected postgres backup default independent of sqlite dsn, got %q", cfg.Backup.Dir)
	}
}

func TestConfigValidateAppliesCacheMemoryDefaults(t *testing.T) {
	t.Parallel()

	cfg := &Config{}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("validate default config: %v", err)
	}
	if cfg.Cache.Namespace != defaultCacheNamespace {
		t.Fatalf("expected default cache namespace, got %q", cfg.Cache.Namespace)
	}
	if cfg.Cache.DefaultTTLSeconds != defaultCacheTTLSeconds {
		t.Fatalf("expected default cache ttl, got %d", cfg.Cache.DefaultTTLSeconds)
	}
	if cfg.Cache.Host != "" {
		t.Fatalf("expected empty cache host for memory engine, got %q", cfg.Cache.Host)
	}
	if cfg.Cache.SessionTTLSeconds != defaultCacheSessionTTLSeconds {
		t.Fatalf("expected default session ttl, got %d", cfg.Cache.SessionTTLSeconds)
	}
}

func TestConfigValidateRejectsInvalidRedisCacheConfig(t *testing.T) {
	t.Parallel()

	cfg := &Config{}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("validate default config: %v", err)
	}
	cfg.Cache.Host = "127.0.0.1"
	cfg.Cache.Port = 0
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected invalid redis cache port error")
	}
}

func mustLoadForTest(t *testing.T, args []string, env map[string]string, configPath string) *Config {
	t.Helper()

	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	cfg, err := loadWith(fs, args, func(key string) (string, bool) {
		value, ok := env[key]
		return value, ok
	}, configPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	return cfg
}

func writeConfigFile(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write config file: %v", err)
	}
	return path
}
