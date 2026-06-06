package configs

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	llmclient "cloudpsi-backend/internal/infrastructure/gateways/llm"
)

const (
	defaultAddr                    = ":8115"
	defaultSQLiteDSN               = "cloudpsi.db"
	defaultUploadDir               = "cloudpsi-uploads"
	defaultBackupDir               = "cloudpsi-backups"
	defaultJWTSecret               = "CloudPSI-Dev-Secret-ChangeMe-0123456789"
	defaultUploadMaxBytes          = 200 << 20
	defaultUploadOrphanTTL         = 24 * time.Hour
	defaultFreightOverdueThreshold = 72 * time.Hour
	defaultCacheNamespace          = "cloudpsi"
	defaultCacheTTLSeconds         = 300
	defaultCacheSessionTTLSeconds  = 3600
	defaultNexusServerURL          = "https://guard.iluwen.cn"
	defaultNexusProjectSlug        = "cloudpsi"
	defaultNexusComponentSlug      = "backend"
	defaultNexusActivationTimeout  = 30 * time.Second
	defaultNexusHeartbeatInterval  = time.Hour
)

var defaultOIDCScopes = []string{"openid", "profile", "email"}

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Upload   UploadConfig   `mapstructure:"upload"`
	Backup   BackupConfig   `mapstructure:"backup"`
	Freight  FreightConfig  `mapstructure:"freight"`
	Cache    CacheConfig    `mapstructure:"cache"`
	OIDC     OIDCConfig     `mapstructure:"oidc"`
	AIQuery  AIQueryConfig  `mapstructure:"ai_query"`
	Nexus    NexusConfig    `mapstructure:"nexus"`
}

type ServerConfig struct {
	Addr string `mapstructure:"addr" toml:"addr"`
}

type DatabaseConfig struct {
	SQLiteDSN         string        `mapstructure:"sqlite_dsn" toml:"sqlite_dsn"`
	PostgresDSN       string        `mapstructure:"postgres_dsn" toml:"postgres_dsn"`
	Host              string        `mapstructure:"host" toml:"host"`
	Port              int           `mapstructure:"port" toml:"port"`
	User              string        `mapstructure:"user" toml:"user"`
	Password          string        `mapstructure:"password" toml:"password"`
	Name              string        `mapstructure:"name" toml:"name"`
	SSLMode           string        `mapstructure:"sslmode" toml:"sslmode"`
	MaxConns          int           `mapstructure:"max_conns" toml:"max_conns"`
	MinConns          int           `mapstructure:"min_conns" toml:"min_conns"`
	MaxConnLifetime   time.Duration `mapstructure:"max_conn_lifetime" toml:"max_conn_lifetime"`
	MaxConnIdleTime   time.Duration `mapstructure:"max_conn_idle_time" toml:"max_conn_idle_time"`
	HealthCheckPeriod time.Duration `mapstructure:"health_check_period" toml:"health_check_period"`
}

type JWTConfig struct {
	Secret string `mapstructure:"secret" toml:"secret"`
}

type UploadConfig struct {
	Dir          string        `mapstructure:"dir"`
	MaxSizeBytes int64         `mapstructure:"max_size_bytes"`
	OrphanTTL    time.Duration `mapstructure:"orphan_ttl"`
}

type BackupConfig struct {
	Dir string `mapstructure:"dir"`
}

type FreightConfig struct {
	OverdueThreshold time.Duration `mapstructure:"overdue_threshold"`
}

type CacheConfig struct {
	Namespace         string `mapstructure:"namespace" toml:"namespace"`
	DefaultTTLSeconds int    `mapstructure:"default_ttl_seconds" toml:"default_ttl_seconds"`
	Host              string `mapstructure:"host" toml:"host"`
	Port              int    `mapstructure:"port" toml:"port"`
	Password          string `mapstructure:"password" toml:"password"`
	DB                int    `mapstructure:"db" toml:"db"`
	SessionTTLSeconds int    `mapstructure:"session_ttl_seconds" toml:"session_ttl_seconds"`
}

type OIDCConfig struct {
	FrontendBaseURL string   `mapstructure:"frontend_base_url"`
	IssuerURL       string   `mapstructure:"issuer_url"`
	ClientID        string   `mapstructure:"client_id"`
	ClientSecret    string   `mapstructure:"client_secret"`
	RedirectURL     string   `mapstructure:"redirect_url"`
	Scopes          []string `mapstructure:"scopes"`
}

type AIQueryConfig struct {
	Provider string `mapstructure:"llm_provider" toml:"llm_provider"`
	Endpoint string `mapstructure:"llm_endpoint" toml:"llm_endpoint"`
	Model    string `mapstructure:"llm_model" toml:"llm_model"`
	APIKey   string `mapstructure:"llm_api_key" toml:"llm_api_key"`
}

type NexusConfig struct {
	Enabled           bool          `mapstructure:"enabled" toml:"enabled"`
	ServerURL         string        `mapstructure:"server_url" toml:"server_url"`
	LicenseKey        string        `mapstructure:"license_key" toml:"license_key"`
	PublicKeyPEM      string        `mapstructure:"public_key_pem" toml:"public_key_pem"`
	ProjectSlug       string        `mapstructure:"project_slug" toml:"project_slug"`
	ComponentSlug     string        `mapstructure:"component_slug" toml:"component_slug"`
	AllowSystemTrust  bool          `mapstructure:"allow_system_trust" toml:"allow_system_trust"`
	PinnedSPKIHashes  []string      `mapstructure:"pinned_spki_hashes" toml:"pinned_spki_hashes"`
	ActivationTimeout time.Duration `mapstructure:"activation_timeout" toml:"activation_timeout"`
	HeartbeatInterval time.Duration `mapstructure:"heartbeat_interval" toml:"heartbeat_interval"`
}

func (c AIQueryConfig) LLMConfig() llmclient.Config {
	return llmclient.Config{
		Provider: strings.TrimSpace(c.Provider),
		Endpoint: strings.TrimSpace(c.Endpoint),
		Model:    strings.TrimSpace(c.Model),
		APIKey:   strings.TrimSpace(c.APIKey),
	}
}

func (c *Config) Validate() error {
	c.Server.Addr = strings.TrimSpace(c.Server.Addr)
	if c.Server.Addr == "" {
		c.Server.Addr = defaultAddr
	}

	c.Database.SQLiteDSN = strings.TrimSpace(c.Database.SQLiteDSN)
	c.Database.PostgresDSN = strings.TrimSpace(c.Database.PostgresDSN)
	c.Database.Host = strings.TrimSpace(c.Database.Host)
	c.Database.User = strings.TrimSpace(c.Database.User)
	c.Database.Password = strings.TrimSpace(c.Database.Password)
	c.Database.Name = strings.TrimSpace(c.Database.Name)
	c.Database.SSLMode = strings.TrimSpace(c.Database.SSLMode)
	postgresEnabled := c.Database.PostgresEnabled()
	if c.Database.SQLiteDSN == "" && !postgresEnabled {
		c.Database.SQLiteDSN = defaultSQLiteDSN
	}
	if postgresEnabled {
		if c.Database.Port <= 0 {
			c.Database.Port = 5432
		}
		if c.Database.SSLMode == "" {
			c.Database.SSLMode = "disable"
		}
		if c.Database.MaxConns <= 0 {
			c.Database.MaxConns = 10
		}
		if c.Database.MinConns < 0 {
			c.Database.MinConns = 0
		}
		if c.Database.MaxConnLifetime <= 0 {
			c.Database.MaxConnLifetime = time.Hour
		}
		if c.Database.MaxConnIdleTime <= 0 {
			c.Database.MaxConnIdleTime = 30 * time.Minute
		}
		if c.Database.HealthCheckPeriod <= 0 {
			c.Database.HealthCheckPeriod = time.Minute
		}
		if c.Database.PostgresDSN == "" {
			if c.Database.Host == "" || c.Database.User == "" || c.Database.Name == "" {
				return fmt.Errorf("database postgres config requires host/user/name when postgres_dsn is empty")
			}
		}
	}

	c.JWT.Secret = strings.TrimSpace(c.JWT.Secret)
	if c.JWT.Secret == "" {
		c.JWT.Secret = defaultJWTSecret
	}

	c.Upload.Dir = resolveUploadDir(c.Upload.Dir, c.Database.SQLiteDSN, postgresEnabled)
	if c.Upload.MaxSizeBytes <= 0 {
		c.Upload.MaxSizeBytes = defaultUploadMaxBytes
	}
	if c.Upload.OrphanTTL <= 0 {
		c.Upload.OrphanTTL = defaultUploadOrphanTTL
	}

	c.Backup.Dir = resolveBackupDir(c.Backup.Dir, c.Database.SQLiteDSN, postgresEnabled)

	if c.Freight.OverdueThreshold <= 0 {
		c.Freight.OverdueThreshold = defaultFreightOverdueThreshold
	}

	c.Cache.Namespace = strings.TrimSpace(c.Cache.Namespace)
	if c.Cache.Namespace == "" {
		c.Cache.Namespace = defaultCacheNamespace
	}
	if c.Cache.DefaultTTLSeconds <= 0 {
		c.Cache.DefaultTTLSeconds = defaultCacheTTLSeconds
	}
	c.Cache.Host = strings.TrimSpace(c.Cache.Host)
	c.Cache.Password = strings.TrimSpace(c.Cache.Password)
	if c.Cache.Host != "" && (c.Cache.Port < 1 || c.Cache.Port > 65535) {
		return fmt.Errorf("invalid cache port: %d", c.Cache.Port)
	}
	if c.Cache.DB < 0 {
		return fmt.Errorf("cache db must be non-negative")
	}
	if c.Cache.SessionTTLSeconds <= 0 {
		c.Cache.SessionTTLSeconds = defaultCacheSessionTTLSeconds
	}

	c.OIDC.FrontendBaseURL = strings.TrimRight(strings.TrimSpace(c.OIDC.FrontendBaseURL), "/")
	c.OIDC.IssuerURL = strings.TrimSpace(c.OIDC.IssuerURL)
	c.OIDC.ClientID = strings.TrimSpace(c.OIDC.ClientID)
	c.OIDC.ClientSecret = strings.TrimSpace(c.OIDC.ClientSecret)
	c.OIDC.RedirectURL = strings.TrimSpace(c.OIDC.RedirectURL)
	c.OIDC.Scopes = normalizeScopes(c.OIDC.Scopes)

	c.AIQuery = AIQueryConfig(c.AIQuery.LLMConfig())
	c.Nexus = normalizeNexusConfig(c.Nexus)
	if err := c.Nexus.ValidateURL(); err != nil {
		return err
	}
	return nil
}

func normalizeNexusConfig(cfg NexusConfig) NexusConfig {
	cfg.ServerURL = strings.TrimRight(strings.TrimSpace(cfg.ServerURL), "/")
	if cfg.ServerURL == "" {
		cfg.ServerURL = defaultNexusServerURL
	}
	cfg.LicenseKey = strings.TrimSpace(cfg.LicenseKey)
	cfg.PublicKeyPEM = strings.TrimSpace(strings.ReplaceAll(cfg.PublicKeyPEM, `\n`, "\n"))
	cfg.ProjectSlug = strings.TrimSpace(cfg.ProjectSlug)
	if cfg.ProjectSlug == "" {
		cfg.ProjectSlug = defaultNexusProjectSlug
	}
	cfg.ComponentSlug = strings.TrimSpace(cfg.ComponentSlug)
	if cfg.ComponentSlug == "" {
		cfg.ComponentSlug = defaultNexusComponentSlug
	}
	cfg.PinnedSPKIHashes = normalizeStringList(cfg.PinnedSPKIHashes)
	if cfg.ActivationTimeout <= 0 {
		cfg.ActivationTimeout = defaultNexusActivationTimeout
	}
	if cfg.HeartbeatInterval <= 0 {
		cfg.HeartbeatInterval = defaultNexusHeartbeatInterval
	}
	return cfg
}

func normalizeStringList(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}

func (c NexusConfig) ValidateURL() error {
	parsed, err := url.Parse(strings.TrimSpace(c.ServerURL))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("nexus server url must be absolute")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("nexus server url must use http or https")
	}
	return nil
}

func (c DatabaseConfig) PostgresEnabled() bool {
	if strings.TrimSpace(c.PostgresDSN) != "" {
		return true
	}
	return strings.TrimSpace(c.Host) != "" ||
		strings.TrimSpace(c.User) != "" ||
		strings.TrimSpace(c.Name) != ""
}

func normalizeScopes(scopes []string) []string {
	parts := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		scope = strings.TrimSpace(scope)
		if scope != "" {
			parts = append(parts, scope)
		}
	}
	if len(parts) == 0 {
		return append([]string(nil), defaultOIDCScopes...)
	}
	return parts
}

func splitAndTrim(raw string) []string {
	return normalizeScopes(strings.Split(raw, ","))
}

func resolveUploadDir(raw, dbPath string, postgresEnabled bool) string {
	raw = strings.TrimSpace(raw)
	if raw != "" {
		return raw
	}
	if postgresEnabled {
		return defaultUploadDir
	}
	baseDir := filepath.Dir(strings.TrimSpace(dbPath))
	if baseDir == "" || baseDir == "." {
		baseDir = "."
	}
	return filepath.Join(baseDir, defaultUploadDir)
}

func resolveBackupDir(raw, dbPath string, postgresEnabled bool) string {
	raw = strings.TrimSpace(raw)
	if raw != "" {
		return raw
	}
	if postgresEnabled {
		return defaultBackupDir
	}
	baseDir := filepath.Dir(strings.TrimSpace(dbPath))
	if baseDir == "" || baseDir == "." {
		baseDir = "."
	}
	return filepath.Join(baseDir, defaultBackupDir)
}
