package configs

import (
	"flag"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

const (
	envAddr                    = "ADDR"
	envSQLiteDSN               = "SQLITE_DSN"
	envPostgresDSN             = "POSTGRES_DSN"
	envJWTSecret               = "JWT_SECRET"
	envUploadDir               = "UPLOAD_DIR"
	envUploadMaxBytes          = "UPLOAD_MAX_BYTES"
	envUploadOrphanTTL         = "UPLOAD_ORPHAN_TTL"
	envBackupDir               = "BACKUP_DIR"
	envFreightOverdueThreshold = "FREIGHT_OVERDUE_THRESHOLD"
	envAIQueryProvider         = "AI_QUERY_LLM_PROVIDER"
	envAIQueryEndpoint         = "AI_QUERY_LLM_ENDPOINT"
	envAIQueryModel            = "AI_QUERY_LLM_MODEL"
	envAIQueryAPIKey           = "AI_QUERY_LLM_API_KEY"
	envNexusEnabled            = "NEXUS_ENABLED"
	envNexusServerURL          = "NEXUS_SERVER_URL"
	envNexusLicenseKey         = "NEXUS_LICENSE_KEY"
	envNexusPublicKeyPEM       = "NEXUS_PUBLIC_KEY_PEM"
	envNexusProjectSlug        = "NEXUS_PROJECT_SLUG"
	envNexusComponentSlug      = "NEXUS_COMPONENT_SLUG"
	envNexusAllowSystemTrust   = "NEXUS_ALLOW_SYSTEM_TRUST"
	envNexusPinnedSPKIHashes   = "NEXUS_PINNED_SPKI_HASHES"
	envNexusActivationTimeout  = "NEXUS_ACTIVATION_TIMEOUT"
	envNexusHeartbeatInterval  = "NEXUS_HEARTBEAT_INTERVAL"
	envDBHost                  = "DB_HOST"
	envDBPort                  = "DB_PORT"
	envDBUser                  = "DB_USER"
	envDBPassword              = "DB_PASSWORD"
	envDBName                  = "DB_NAME"
	envDBSSLMode               = "DB_SSLMODE"
	envDBMaxConns              = "DB_MAX_CONNS"
	envDBMinConns              = "DB_MIN_CONNS"
	envDBMaxConnLifetime       = "DB_MAX_CONN_LIFETIME"
	envDBMaxConnIdleTime       = "DB_MAX_CONN_IDLE_TIME"
	envDBHealthCheckPeriod     = "DB_HEALTH_CHECK_PERIOD"
	envCacheNamespace          = "CACHE_NAMESPACE"
	envCacheDefaultTTLSeconds  = "CACHE_DEFAULT_TTL_SECONDS"
	envCacheHost               = "CACHE_HOST"
	envCachePort               = "CACHE_PORT"
	envCachePassword           = "CACHE_PASSWORD"
	envCacheDB                 = "CACHE_DB"
	envCacheSessionTTLSeconds  = "CACHE_SESSION_TTL_SECONDS"
)

type envLookup func(string) (string, bool)

func Load() *Config {
	fs := flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	cfg, err := loadWith(fs, os.Args[1:], os.LookupEnv, findConfigFile())
	if err != nil {
		panic(err)
	}
	return cfg
}

func loadWith(fs *flag.FlagSet, args []string, lookup envLookup, configPath string) (*Config, error) {
	fs.SetOutput(io.Discard)

	dbFlag := fs.String("db", "", "SQLite数据库文件路径")
	addrFlag := fs.String("addr", "", "HTTP监听地址，例如 :8115")
	jwtFlag := fs.String("jwt-secret", "", "用于签名Token的JWT密钥")
	uploadDirFlag := fs.String("upload-dir", "", "上传文件存储目录")
	uploadMaxBytesFlag := fs.Int64("upload-max-bytes", 0, "上传目录最大容量，单位字节")
	uploadOrphanTTLFlag := fs.Duration("upload-orphan-ttl", 0, "孤儿上传文件的清理宽限期")
	backupDirFlag := fs.String("backup-dir", "", "备份归档保存目录")
	freightOverdueThresholdFlag := fs.Duration("freight-overdue-threshold", 0, "运费逾期提醒阈值")
	frontendBaseURLFlag := fs.String("frontend-base-url", "", "前端地址，用于 OIDC 回调后的页面跳转")
	oidcIssuerFlag := fs.String("oidc-issuer-url", "", "OIDC issuer 或 discovery 地址")
	oidcClientIDFlag := fs.String("oidc-client-id", "", "OIDC client id")
	oidcClientSecretFlag := fs.String("oidc-client-secret", "", "OIDC client secret")
	oidcRedirectFlag := fs.String("oidc-redirect-url", "", "显式指定 OIDC 回调地址")
	oidcScopesFlag := fs.String("oidc-scopes", "", "逗号分隔的 OIDC scopes")
	aiQueryProviderFlag := fs.String("ai-query-llm-provider", "", "AI query LLM provider")
	aiQueryEndpointFlag := fs.String("ai-query-llm-endpoint", "", "AI query LLM endpoint")
	aiQueryModelFlag := fs.String("ai-query-llm-model", "", "AI query LLM model")
	aiQueryAPIKeyFlag := fs.String("ai-query-llm-api-key", "", "AI query LLM api key")
	nexusEnabledFlag := fs.Bool("nexus-enabled", false, "启用 Nexus 项目激活入口")
	nexusServerURLFlag := fs.String("nexus-server-url", "", "Nexus guard 服务地址")
	nexusLicenseKeyFlag := fs.String("nexus-license-key", "", "Nexus license key")
	nexusPublicKeyPEMFlag := fs.String("nexus-public-key-pem", "", "Nexus Ed25519 公钥 PEM")
	nexusProjectSlugFlag := fs.String("nexus-project-slug", "", "Nexus project slug")
	nexusComponentSlugFlag := fs.String("nexus-component-slug", "", "Nexus component slug")
	nexusAllowSystemTrustFlag := fs.Bool("nexus-allow-system-trust", false, "Nexus HTTPS 允许系统 CA 信任")
	nexusPinnedSPKIHashesFlag := fs.String("nexus-pinned-spki-hashes", "", "逗号分隔的 Nexus TLS SPKI pin")
	nexusActivationTimeoutFlag := fs.Duration("nexus-activation-timeout", 0, "Nexus 激活请求超时")
	nexusHeartbeatIntervalFlag := fs.Duration("nexus-heartbeat-interval", 0, "Nexus 心跳间隔")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	visited := map[string]bool{}
	fs.Visit(func(f *flag.Flag) {
		visited[f.Name] = true
	})

	fileV := viper.New()
	fileV.SetConfigType("toml")
	if configPath != "" {
		fileV.SetConfigFile(configPath)
		if err := fileV.ReadInConfig(); err != nil {
			return nil, err
		}
	}

	cfg := &Config{}
	cfg.Server.Addr = chooseString(visited["addr"], *addrFlag, firstEnv(lookup, envAddr), fileV.GetString("server.addr"))
	cfg.Database.SQLiteDSN = chooseString(visited["db"], *dbFlag, firstEnv(lookup, envSQLiteDSN), fileV.GetString("database.sqlite_dsn"))
	cfg.Database.PostgresDSN = chooseString(false, "", firstEnv(lookup, envPostgresDSN), fileV.GetString("database.postgres_dsn"))
	cfg.Database.Host = chooseString(false, "", firstEnv(lookup, envDBHost), fileV.GetString("database.host"))
	cfg.Database.Port = chooseInt(false, 0, parseIntWithDefault(firstEnv(lookup, envDBPort), 0), fileV.GetInt("database.port"))
	cfg.Database.User = chooseString(false, "", firstEnv(lookup, envDBUser), fileV.GetString("database.user"))
	cfg.Database.Password = chooseString(false, "", firstEnv(lookup, envDBPassword), fileV.GetString("database.password"))
	cfg.Database.Name = chooseString(false, "", firstEnv(lookup, envDBName), fileV.GetString("database.name"))
	cfg.Database.SSLMode = chooseString(false, "", firstEnv(lookup, envDBSSLMode), fileV.GetString("database.sslmode"))
	cfg.Database.MaxConns = chooseInt(false, 0, parseIntWithDefault(firstEnv(lookup, envDBMaxConns), 0), fileV.GetInt("database.max_conns"))
	cfg.Database.MinConns = chooseInt(false, 0, parseIntWithDefault(firstEnv(lookup, envDBMinConns), 0), fileV.GetInt("database.min_conns"))
	cfg.Database.MaxConnLifetime = chooseDuration(false, 0, parseDurationWithDefault(firstEnv(lookup, envDBMaxConnLifetime), 0), fileV.GetDuration("database.max_conn_lifetime"))
	cfg.Database.MaxConnIdleTime = chooseDuration(false, 0, parseDurationWithDefault(firstEnv(lookup, envDBMaxConnIdleTime), 0), fileV.GetDuration("database.max_conn_idle_time"))
	cfg.Database.HealthCheckPeriod = chooseDuration(false, 0, parseDurationWithDefault(firstEnv(lookup, envDBHealthCheckPeriod), 0), fileV.GetDuration("database.health_check_period"))
	cfg.JWT.Secret = chooseString(visited["jwt-secret"], *jwtFlag, firstEnv(lookup, envJWTSecret), fileV.GetString("jwt.secret"))
	cfg.Cache.Namespace = chooseString(false, "", firstEnv(lookup, envCacheNamespace), fileV.GetString("cache.namespace"))
	cfg.Cache.DefaultTTLSeconds = chooseInt(false, 0, parseIntWithDefault(firstEnv(lookup, envCacheDefaultTTLSeconds), 0), fileV.GetInt("cache.default_ttl_seconds"))
	cfg.Cache.Host = chooseString(false, "", firstEnv(lookup, envCacheHost), fileV.GetString("cache.host"))
	cfg.Cache.Port = chooseInt(false, 0, parseIntWithDefault(firstEnv(lookup, envCachePort), 0), fileV.GetInt("cache.port"))
	cfg.Cache.Password = chooseString(false, "", firstEnv(lookup, envCachePassword), fileV.GetString("cache.password"))
	cfg.Cache.DB = chooseInt(false, 0, parseIntWithDefault(firstEnv(lookup, envCacheDB), 0), fileV.GetInt("cache.db"))
	cfg.Cache.SessionTTLSeconds = chooseInt(false, 0, parseIntWithDefault(firstEnv(lookup, envCacheSessionTTLSeconds), 0), fileV.GetInt("cache.session_ttl_seconds"))

	cfg.Upload.Dir = chooseString(visited["upload-dir"], *uploadDirFlag, firstEnv(lookup, envUploadDir), "")
	cfg.Upload.MaxSizeBytes = chooseInt64(
		visited["upload-max-bytes"],
		*uploadMaxBytesFlag,
		parseInt64WithDefault(firstEnv(lookup, envUploadMaxBytes), 0),
		0,
	)
	cfg.Upload.OrphanTTL = chooseDuration(
		visited["upload-orphan-ttl"],
		*uploadOrphanTTLFlag,
		parseDurationWithDefault(firstEnv(lookup, envUploadOrphanTTL), 0),
		0,
	)
	cfg.Backup.Dir = chooseString(visited["backup-dir"], *backupDirFlag, firstEnv(lookup, envBackupDir), fileV.GetString("backup.dir"))
	cfg.Freight.OverdueThreshold = chooseDuration(
		visited["freight-overdue-threshold"],
		*freightOverdueThresholdFlag,
		parseDurationWithDefault(firstEnv(lookup, envFreightOverdueThreshold), 0),
		0,
	)

	cfg.OIDC.FrontendBaseURL = chooseString(visited["frontend-base-url"], *frontendBaseURLFlag, firstEnv(lookup, "FRONTEND_BASE_URL"), "")
	cfg.OIDC.IssuerURL = chooseString(
		visited["oidc-issuer-url"],
		*oidcIssuerFlag,
		firstEnv(lookup, "OIDC_ISSUER_URL", "LAZYCAT_AUTH_OIDC_ISSUER_URI", "LAZYCAT_AUTH_OIDC_ENDPOINT"),
		"",
	)
	cfg.OIDC.ClientID = chooseString(
		visited["oidc-client-id"],
		*oidcClientIDFlag,
		firstEnv(lookup, "OIDC_CLIENT_ID", "LAZYCAT_AUTH_OIDC_CLIENT_ID"),
		"",
	)
	cfg.OIDC.ClientSecret = chooseString(
		visited["oidc-client-secret"],
		*oidcClientSecretFlag,
		firstEnv(lookup, "OIDC_CLIENT_SECRET", "LAZYCAT_AUTH_OIDC_CLIENT_SECRET"),
		"",
	)
	cfg.OIDC.RedirectURL = chooseString(visited["oidc-redirect-url"], *oidcRedirectFlag, firstEnv(lookup, "OIDC_REDIRECT_URL"), "")
	cfg.OIDC.Scopes = chooseScopes(visited["oidc-scopes"], *oidcScopesFlag, firstEnv(lookup, "OIDC_SCOPES"))

	cfg.AIQuery.Provider = chooseString(visited["ai-query-llm-provider"], *aiQueryProviderFlag, firstEnv(lookup, envAIQueryProvider), fileV.GetString("ai_query.llm_provider"))
	cfg.AIQuery.Endpoint = chooseString(visited["ai-query-llm-endpoint"], *aiQueryEndpointFlag, firstEnv(lookup, envAIQueryEndpoint), fileV.GetString("ai_query.llm_endpoint"))
	cfg.AIQuery.Model = chooseString(visited["ai-query-llm-model"], *aiQueryModelFlag, firstEnv(lookup, envAIQueryModel), fileV.GetString("ai_query.llm_model"))
	cfg.AIQuery.APIKey = chooseString(visited["ai-query-llm-api-key"], *aiQueryAPIKeyFlag, firstEnv(lookup, envAIQueryAPIKey), fileV.GetString("ai_query.llm_api_key"))

	nexusEnabledEnv, nexusEnabledEnvOK := boolEnv(lookup, envNexusEnabled)
	nexusAllowSystemTrustEnv, nexusAllowSystemTrustEnvOK := boolEnv(lookup, envNexusAllowSystemTrust)
	cfg.Nexus.Enabled = chooseBool(visited["nexus-enabled"], *nexusEnabledFlag, nexusEnabledEnv, nexusEnabledEnvOK, fileV.GetBool("nexus.enabled"))
	cfg.Nexus.ServerURL = chooseString(visited["nexus-server-url"], *nexusServerURLFlag, firstEnv(lookup, envNexusServerURL), fileV.GetString("nexus.server_url"))
	cfg.Nexus.LicenseKey = chooseString(visited["nexus-license-key"], *nexusLicenseKeyFlag, firstEnv(lookup, envNexusLicenseKey), fileV.GetString("nexus.license_key"))
	cfg.Nexus.PublicKeyPEM = chooseString(visited["nexus-public-key-pem"], *nexusPublicKeyPEMFlag, firstEnv(lookup, envNexusPublicKeyPEM), fileV.GetString("nexus.public_key_pem"))
	cfg.Nexus.ProjectSlug = chooseString(visited["nexus-project-slug"], *nexusProjectSlugFlag, firstEnv(lookup, envNexusProjectSlug), fileV.GetString("nexus.project_slug"))
	cfg.Nexus.ComponentSlug = chooseString(visited["nexus-component-slug"], *nexusComponentSlugFlag, firstEnv(lookup, envNexusComponentSlug), fileV.GetString("nexus.component_slug"))
	cfg.Nexus.AllowSystemTrust = chooseBool(visited["nexus-allow-system-trust"], *nexusAllowSystemTrustFlag, nexusAllowSystemTrustEnv, nexusAllowSystemTrustEnvOK, fileV.GetBool("nexus.allow_system_trust"))
	cfg.Nexus.PinnedSPKIHashes = chooseStringList(visited["nexus-pinned-spki-hashes"], *nexusPinnedSPKIHashesFlag, firstEnv(lookup, envNexusPinnedSPKIHashes), fileV.GetStringSlice("nexus.pinned_spki_hashes"))
	cfg.Nexus.ActivationTimeout = chooseDuration(visited["nexus-activation-timeout"], *nexusActivationTimeoutFlag, parseDurationWithDefault(firstEnv(lookup, envNexusActivationTimeout), 0), fileV.GetDuration("nexus.activation_timeout"))
	cfg.Nexus.HeartbeatInterval = chooseDuration(visited["nexus-heartbeat-interval"], *nexusHeartbeatIntervalFlag, parseDurationWithDefault(firstEnv(lookup, envNexusHeartbeatInterval), 0), fileV.GetDuration("nexus.heartbeat_interval"))

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func findConfigFile() string {
	paths := []string{"configs/config.toml", "config.toml"}
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	var found string
	_ = filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if found != "" {
			return fs.SkipAll
		}
		if err == nil && !d.IsDir() && filepath.Base(path) == "config.toml" {
			found = path
			return fs.SkipAll
		}
		return nil
	})
	return found
}

func firstEnv(lookup envLookup, keys ...string) string {
	for _, key := range keys {
		if value, ok := lookup(key); ok {
			value = strings.TrimSpace(value)
			if value != "" {
				return value
			}
		}
	}
	return ""
}

func chooseString(hasFlag bool, flagValue, envValue, fileValue string) string {
	if hasFlag {
		return strings.TrimSpace(flagValue)
	}
	if strings.TrimSpace(envValue) != "" {
		return strings.TrimSpace(envValue)
	}
	return strings.TrimSpace(fileValue)
}

func chooseInt64(hasFlag bool, flagValue, envValue, fileValue int64) int64 {
	if hasFlag {
		return flagValue
	}
	if envValue != 0 {
		return envValue
	}
	return fileValue
}

func chooseInt(hasFlag bool, flagValue, envValue, fileValue int) int {
	if hasFlag {
		return flagValue
	}
	if envValue != 0 {
		return envValue
	}
	return fileValue
}

func chooseDuration(hasFlag bool, flagValue, envValue, fileValue time.Duration) time.Duration {
	if hasFlag {
		return flagValue
	}
	if envValue != 0 {
		return envValue
	}
	return fileValue
}

func chooseBool(hasFlag bool, flagValue, envValue bool, hasEnv bool, fileValue bool) bool {
	if hasFlag {
		return flagValue
	}
	if hasEnv {
		return envValue
	}
	return fileValue
}

func chooseStringList(hasFlag bool, flagValue, envValue string, fileValue []string) []string {
	if hasFlag {
		return splitCSV(flagValue)
	}
	if strings.TrimSpace(envValue) != "" {
		return splitCSV(envValue)
	}
	return append([]string(nil), fileValue...)
}

func chooseScopes(hasFlag bool, flagValue, envValue string) []string {
	if hasFlag {
		return splitAndTrim(flagValue)
	}
	if strings.TrimSpace(envValue) != "" {
		return splitAndTrim(envValue)
	}
	return nil
}

func boolEnv(lookup envLookup, key string) (bool, bool) {
	raw, ok := lookup(key)
	if !ok {
		return false, false
	}
	value, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return false, false
	}
	return value, true
}

func splitCSV(raw string) []string {
	values := strings.Split(raw, ",")
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}

func parseInt64WithDefault(raw string, fallback int64) int64 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func parseIntWithDefault(raw string, fallback int) int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func parseDurationWithDefault(raw string, fallback time.Duration) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback
	}
	value, err := time.ParseDuration(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
