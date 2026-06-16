package activation

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

const (
	SettingKey = "nexus_activation"

	stateInactive  = "INACTIVE"
	stateActivated = "ACTIVATED"
	stateError     = "ERROR"
)

type persistedSettings struct {
	Enabled          *bool     `json:"enabled,omitempty"`
	ServerURL        string    `json:"server_url,omitempty"`
	PublicKeyPEM     string    `json:"public_key_pem,omitempty"`
	ProjectSlug      string    `json:"project_slug,omitempty"`
	ComponentSlug    string    `json:"component_slug,omitempty"`
	AllowSystemTrust *bool     `json:"allow_system_trust,omitempty"`
	PinnedSPKIHashes []string  `json:"pinned_spki_hashes,omitempty"`
	LicenseKey       string    `json:"license_key,omitempty"`
	ExpiresAt        string    `json:"expires_at,omitempty"`
	ActivatedAt      time.Time `json:"activated_at,omitempty"`
	LastStatus       string    `json:"last_status,omitempty"`
	LastCheckedAt    time.Time `json:"last_checked_at,omitempty"`
	LastErrorCode    string    `json:"last_error_code,omitempty"`
	LastErrorMsg     string    `json:"last_error_message,omitempty"`
}

type Service struct {
	q      repositories.Querier
	cfg    Config
	client Client
}

func New(q repositories.Querier, cfg Config) Contract {
	// 1. 调用“normalizeConfig”生成并返回“activation.New”的业务处理结果
	return &Service{q: q, cfg: normalizeConfig(cfg), client: SDKClient{}}
}

func NewWithClient(q repositories.Querier, cfg Config, client Client) *Service {
	// 1. 在“activation.NewWithClient”中校验业务分支条件
	if client == nil {
		client = SDKClient{}
	}
	// 2. 调用“normalizeConfig”生成并返回“activation.NewWithClient”的业务处理结果
	return &Service{q: q, cfg: normalizeConfig(cfg), client: client}
}

func (s *Service) Status(ctx context.Context) (*Status, error) {
	// 1. 调用“s.load”获取或更新“activation.Status”的业务数据
	settings, updatedBy, updatedAt, err := s.load(ctx)
	// 2. 在“activation.Status”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“s.statusFrom”生成并返回“activation.Status”的业务处理结果
	return s.statusFrom(ctx, settings, updatedBy, updatedAt), nil
}

func (s *Service) UpdateSettings(ctx context.Context, params ConfigSettings) (*Status, error) {
	// 1. 调用“errors.New”校验“activation.UpdateSettings”的业务前置条件或分支条件
	if s == nil {
		return nil, errors.New("missing activation service")
	}
	// 2. 调用“s.load”获取或更新“activation.UpdateSettings”的业务数据
	settings, _, _, err := s.load(ctx)
	// 3. 在“activation.UpdateSettings”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 在“activation.UpdateSettings”中计算并保存业务中间结果
	enabled := params.Enabled
	// 5. 在“activation.UpdateSettings”中计算并保存业务中间结果
	allowSystemTrust := params.AllowSystemTrust
	// 6. 在“activation.UpdateSettings”中计算并保存业务中间结果
	settings.Enabled = &enabled
	// 7. 调用“strings.TrimRight”获取或更新“activation.UpdateSettings”的业务数据
	settings.ServerURL = strings.TrimRight(strings.TrimSpace(params.ServerURL), "/")
	// 8. 调用“strings.TrimSpace”获取或更新“activation.UpdateSettings”的业务数据
	settings.PublicKeyPEM = strings.TrimSpace(strings.ReplaceAll(params.PublicKeyPEM, `\n`, "\n"))
	// 9. 调用“strings.TrimSpace”获取或更新“activation.UpdateSettings”的业务数据
	settings.ProjectSlug = strings.TrimSpace(params.ProjectSlug)
	// 10. 调用“strings.TrimSpace”获取或更新“activation.UpdateSettings”的业务数据
	settings.ComponentSlug = strings.TrimSpace(params.ComponentSlug)
	// 11. 在“activation.UpdateSettings”中计算并保存业务中间结果
	settings.AllowSystemTrust = &allowSystemTrust
	// 12. 调用“trimList”获取或更新“activation.UpdateSettings”的业务数据
	settings.PinnedSPKIHashes = trimList(params.PinnedSPKIHashes)
	// 13. 调用“validateConfig”校验“activation.UpdateSettings”的业务前置条件或分支条件
	if err := validateConfig(s.effectiveConfig(settings)); err != nil {
		return nil, err
	}
	// 14. 调用“UTC”获取或更新“activation.UpdateSettings”的业务数据
	now := time.Now().UTC()
	// 15. 调用“s.save”校验“activation.UpdateSettings”的业务前置条件或分支条件
	if err := s.save(ctx, settings, params.UpdatedBy, now); err != nil {
		return nil, err
	}
	// 16. 调用“s.statusFrom”生成并返回“activation.UpdateSettings”的业务处理结果
	return s.statusFrom(ctx, settings, params.UpdatedBy, now), nil
}

func (s *Service) Activate(ctx context.Context, params ActivateParams) (*Status, error) {
	// 1. 调用“errors.New”校验“activation.Activate”的业务前置条件或分支条件
	if s == nil {
		return nil, errors.New("missing activation service")
	}
	// 2. 调用“s.load”获取或更新“activation.Activate”的业务数据
	settings, _, _, err := s.load(ctx)
	// 3. 在“activation.Activate”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“s.effectiveConfig”获取或更新“activation.Activate”的业务数据
	cfg := s.effectiveConfig(settings)
	// 5. 调用“errors.New”校验“activation.Activate”的业务前置条件或分支条件
	if !cfg.Enabled {
		return nil, errors.New("NEXUS_DISABLED")
	}
	// 6. 调用“strings.TrimSpace”获取或更新“activation.Activate”的业务数据
	params.Code = strings.TrimSpace(params.Code)
	// 7. 调用“strings.TrimSpace”获取或更新“activation.Activate”的业务数据
	params.Organization = strings.TrimSpace(params.Organization)
	// 8. 调用“strings.TrimSpace”获取或更新“activation.Activate”的业务数据
	params.Email = strings.TrimSpace(params.Email)
	// 9. 调用“strings.TrimSpace”获取或更新“activation.Activate”的业务数据
	params.UpdatedBy = strings.TrimSpace(params.UpdatedBy)
	// 10. 调用“errors.New”校验“activation.Activate”的业务前置条件或分支条件
	if params.Code == "" {
		return nil, errors.New("NEXUS_CODE_REQUIRED")
	}
	// 11. 调用“errors.New”校验“activation.Activate”的业务前置条件或分支条件
	if params.Organization == "" {
		return nil, errors.New("NEXUS_ORGANIZATION_REQUIRED")
	}

	// 12. 调用“s.client.Activate”获取或更新“activation.Activate”的业务数据
	result, err := s.client.Activate(ctx, ActivateRequest{
		ServerURL:        cfg.ServerURL,
		Code:             params.Code,
		Organization:     params.Organization,
		Email:            params.Email,
		Timeout:          cfg.ActivationTimeout,
		AllowSystemTrust: cfg.AllowSystemTrust,
		PinnedSPKIHashes: append([]string(nil), cfg.PinnedSPKIHashes...),
	})
	// 13. 在“activation.Activate”中校验业务分支条件
	if err != nil {
		return nil, err
	}

	// 14. 调用“UTC”获取或更新“activation.Activate”的业务数据
	now := time.Now().UTC()
	// 15. 调用“strings.TrimSpace”获取或更新“activation.Activate”的业务数据
	settings.LicenseKey = strings.TrimSpace(result.LicenseKey)
	// 16. 调用“strings.TrimSpace”获取或更新“activation.Activate”的业务数据
	settings.ExpiresAt = strings.TrimSpace(result.ExpiresAt)
	// 17. 调用“strings.TrimSpace”获取或更新“activation.Activate”的业务数据
	settings.ProjectSlug = strings.TrimSpace(result.ProjectSlug)
	// 18. 在“activation.Activate”中校验业务分支条件
	if settings.ProjectSlug == "" {
		settings.ProjectSlug = cfg.ProjectSlug
	}
	// 19. 在“activation.Activate”中计算并保存业务中间结果
	settings.ActivatedAt = now
	// 20. 在“activation.Activate”中计算并保存业务中间结果
	settings.LastStatus = stateActivated
	// 21. 在“activation.Activate”中计算并保存业务中间结果
	settings.LastErrorCode = ""
	// 22. 在“activation.Activate”中计算并保存业务中间结果
	settings.LastErrorMsg = ""

	// 23. 调用“s.save”校验“activation.Activate”的业务前置条件或分支条件
	if err := s.save(ctx, settings, params.UpdatedBy, now); err != nil {
		return nil, err
	}
	// 24. 调用“s.Check”生成并返回“activation.Activate”的业务处理结果
	return s.Check(ctx, params.UpdatedBy)
}

func (s *Service) Check(ctx context.Context, updatedBy string) (*Status, error) {
	// 1. 调用“errors.New”校验“activation.Check”的业务前置条件或分支条件
	if s == nil {
		return nil, errors.New("missing activation service")
	}
	// 2. 调用“s.load”获取或更新“activation.Check”的业务数据
	settings, _, _, err := s.load(ctx)
	// 3. 在“activation.Check”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“UTC”获取或更新“activation.Check”的业务数据
	now := time.Now().UTC()
	// 5. 调用“strings.TrimSpace”获取或更新“activation.Check”的业务数据
	updatedBy = strings.TrimSpace(updatedBy)
	// 6. 调用“s.effectiveLicenseKey”获取或更新“activation.Check”的业务数据
	licenseKey := s.effectiveLicenseKey(settings)
	// 7. 调用“s.effectiveConfig”获取或更新“activation.Check”的业务数据
	cfg := s.effectiveConfig(settings)
	// 8. 在“activation.Check”中计算并保存业务中间结果
	settings.LastCheckedAt = now
	// 9. 在“activation.Check”中计算并保存业务中间结果
	settings.LastErrorCode = ""
	// 10. 在“activation.Check”中计算并保存业务中间结果
	settings.LastErrorMsg = ""

	// 11. 调用“strings.TrimSpace”获取或更新“activation.Check”的业务数据
	switch {
	case !cfg.Enabled:
		settings.LastStatus = stateInactive
		settings.LastErrorCode = "NEXUS_DISABLED"
		settings.LastErrorMsg = "Nexus activation is disabled"
	case strings.TrimSpace(licenseKey) == "":
		settings.LastStatus = stateInactive
		settings.LastErrorCode = "NEXUS_NOT_ACTIVATED"
		settings.LastErrorMsg = "Nexus license key is not configured"
	case strings.TrimSpace(cfg.PublicKeyPEM) == "":
		settings.LastStatus = stateActivated
		settings.LastErrorCode = "NEXUS_PUBLIC_KEY_MISSING"
		settings.LastErrorMsg = "Nexus public key PEM is required before license verification"
	default:
		state, verifyErr := s.client.Verify(ctx, VerifyRequest{
			ServerURL:         cfg.ServerURL,
			LicenseKey:        licenseKey,
			PublicKeyPEM:      cfg.PublicKeyPEM,
			ProjectSlug:       cfg.ProjectSlug,
			ComponentSlug:     cfg.ComponentSlug,
			HeartbeatInterval: cfg.HeartbeatInterval,
			AllowSystemTrust:  cfg.AllowSystemTrust,
			PinnedSPKIHashes:  append([]string(nil), cfg.PinnedSPKIHashes...),
		})
		if verifyErr != nil {
			settings.LastStatus = stateError
			settings.LastErrorCode = ErrorCode(verifyErr)
			settings.LastErrorMsg = verifyErr.Error()
		} else {
			settings.LastStatus = strings.TrimSpace(state)
			if settings.LastStatus == "" {
				settings.LastStatus = stateActivated
			}
		}
	}

	// 12. 调用“s.save”校验“activation.Check”的业务前置条件或分支条件
	if err := s.save(ctx, settings, updatedBy, now); err != nil {
		return nil, err
	}
	// 13. 调用“s.statusFrom”生成并返回“activation.Check”的业务处理结果
	return s.statusFrom(ctx, settings, updatedBy, now), nil
}

func (s *Service) load(ctx context.Context) (persistedSettings, string, time.Time, error) {
	// 1. 在“activation.load”中校验业务分支条件
	if s == nil || s.q == nil {
		return persistedSettings{}, "", time.Time{}, nil
	}
	// 2. 在“activation.load”中声明业务处理所需数据
	var item entities.SystemSetting
	// 3. 调用“Scan”校验“activation.load”的业务前置条件或分支条件
	if err := s.q.QueryRow(ctx, `
		SELECT key, value_json, updated_by, updated_at
		FROM system_settings
		WHERE key = $1
	`, SettingKey).Scan(&item.Key, &item.ValueJSON, &item.UpdatedBy, &item.UpdatedAt); err != nil {
		if isNoRows(err) {
			return persistedSettings{}, "", time.Time{}, nil
		}
		return persistedSettings{}, "", time.Time{}, err
	}
	// 4. 在“activation.load”中声明业务处理所需数据
	var settings persistedSettings
	// 5. 调用“json.Unmarshal”校验“activation.load”的业务前置条件或分支条件
	if err := json.Unmarshal([]byte(item.ValueJSON), &settings); err != nil {
		return persistedSettings{}, item.UpdatedBy, item.UpdatedAt, nil
	}
	// 6. 返回“activation.load”的业务处理结果
	return settings, item.UpdatedBy, item.UpdatedAt, nil
}

func (s *Service) save(ctx context.Context, settings persistedSettings, updatedBy string, updatedAt time.Time) error {
	// 1. 调用“errors.New”校验“activation.save”的业务前置条件或分支条件
	if s == nil || s.q == nil {
		return errors.New("nil db")
	}
	// 2. 调用“strings.TrimRight”获取或更新“activation.save”的业务数据
	settings.ServerURL = strings.TrimRight(strings.TrimSpace(settings.ServerURL), "/")
	// 3. 调用“strings.TrimSpace”获取或更新“activation.save”的业务数据
	settings.PublicKeyPEM = strings.TrimSpace(strings.ReplaceAll(settings.PublicKeyPEM, `\n`, "\n"))
	// 4. 调用“strings.TrimSpace”获取或更新“activation.save”的业务数据
	settings.ProjectSlug = strings.TrimSpace(settings.ProjectSlug)
	// 5. 调用“strings.TrimSpace”获取或更新“activation.save”的业务数据
	settings.ComponentSlug = strings.TrimSpace(settings.ComponentSlug)
	// 6. 调用“trimList”获取或更新“activation.save”的业务数据
	settings.PinnedSPKIHashes = trimList(settings.PinnedSPKIHashes)
	// 7. 调用“strings.TrimSpace”获取或更新“activation.save”的业务数据
	settings.LicenseKey = strings.TrimSpace(settings.LicenseKey)
	// 8. 调用“strings.TrimSpace”获取或更新“activation.save”的业务数据
	settings.ExpiresAt = strings.TrimSpace(settings.ExpiresAt)
	// 9. 调用“strings.TrimSpace”获取或更新“activation.save”的业务数据
	settings.LastStatus = strings.TrimSpace(settings.LastStatus)
	// 10. 调用“strings.TrimSpace”获取或更新“activation.save”的业务数据
	settings.LastErrorCode = strings.TrimSpace(settings.LastErrorCode)
	// 11. 调用“strings.TrimSpace”获取或更新“activation.save”的业务数据
	settings.LastErrorMsg = strings.TrimSpace(settings.LastErrorMsg)
	// 12. 调用“json.Marshal”获取或更新“activation.save”的业务数据
	value, err := json.Marshal(settings)
	// 13. 在“activation.save”中校验业务分支条件
	if err != nil {
		return err
	}
	// 14. 调用“s.q.Exec”生成并返回“activation.save”的业务处理结果
	return s.q.Exec(ctx, `
		INSERT INTO system_settings (key, value_json, updated_by, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (key) DO UPDATE
		SET value_json = EXCLUDED.value_json,
		    updated_by = EXCLUDED.updated_by,
		    updated_at = EXCLUDED.updated_at
	`, SettingKey, string(value), strings.TrimSpace(updatedBy), updatedAt)
}

func (s *Service) statusFrom(ctx context.Context, settings persistedSettings, updatedBy string, updatedAt time.Time) *Status {
	// 1. 调用“s.effectiveConfig”获取或更新“activation.statusFrom”的业务数据
	cfg := s.effectiveConfig(settings)
	// 2. 调用“s.effectiveLicenseKey”获取或更新“activation.statusFrom”的业务数据
	licenseKey := s.effectiveLicenseKey(settings)
	// 3. 调用“strings.TrimSpace”获取或更新“activation.statusFrom”的业务数据
	state := strings.TrimSpace(settings.LastStatus)
	// 4. 调用“strings.TrimSpace”校验“activation.statusFrom”的业务前置条件或分支条件
	if state == "" {
		if strings.TrimSpace(licenseKey) == "" {
			state = stateInactive
		} else {
			state = stateActivated
		}
	}
	// 5. 调用“strings.TrimSpace”生成并返回“activation.statusFrom”的业务处理结果
	return &Status{
		Enabled:          cfg.Enabled,
		Configured:       strings.TrimSpace(cfg.ServerURL) != "" && strings.TrimSpace(cfg.ProjectSlug) != "" && strings.TrimSpace(cfg.ComponentSlug) != "",
		Activated:        strings.TrimSpace(licenseKey) != "",
		Verifiable:       strings.TrimSpace(licenseKey) != "" && strings.TrimSpace(cfg.PublicKeyPEM) != "",
		ServerURL:        cfg.ServerURL,
		ProjectSlug:      cfg.ProjectSlug,
		ComponentSlug:    cfg.ComponentSlug,
		PublicKeyPEM:     cfg.PublicKeyPEM,
		AllowSystemTrust: cfg.AllowSystemTrust,
		PinnedSPKIHashes: append([]string(nil), cfg.PinnedSPKIHashes...),
		LicenseKeySuffix: licenseSuffix(licenseKey),
		State:            state,
		ExpiresAt:        settings.ExpiresAt,
		LastCheckedAt:    settings.LastCheckedAt,
		ErrorCode:        settings.LastErrorCode,
		ErrorMessage:     settings.LastErrorMsg,
		UpdatedBy:        strings.TrimSpace(updatedBy),
		UpdatedByName:    resolveUserDisplayName(ctx, s.q, updatedBy),
		UpdatedAt:        updatedAt,
	}
}

func resolveUserDisplayName(ctx context.Context, q repositories.Querier, userID string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“activation.resolveUserDisplayName”的业务数据
	userID = strings.TrimSpace(userID)
	// 2. 在“activation.resolveUserDisplayName”中校验业务分支条件
	if userID == "" || q == nil {
		return ""
	}
	// 3. 在“activation.resolveUserDisplayName”中声明业务处理所需数据
	var name string
	// 4. 调用“Scan”校验“activation.resolveUserDisplayName”的业务前置条件或分支条件
	if err := q.QueryRow(ctx, `
		SELECT COALESCE(NULLIF(nickname, ''), email, '')
		FROM users
		WHERE id = $1
	`, userID).Scan(&name); err != nil {
		return ""
	}
	// 5. 调用“strings.TrimSpace”生成并返回“activation.resolveUserDisplayName”的业务处理结果
	return strings.TrimSpace(name)
}

func (s *Service) effectiveConfig(settings persistedSettings) Config {
	// 1. 在“activation.effectiveConfig”中校验业务分支条件
	if s == nil {
		return Config{}
	}
	// 2. 在“activation.effectiveConfig”中计算并保存业务中间结果
	cfg := s.cfg
	// 3. 在“activation.effectiveConfig”中校验业务分支条件
	if settings.Enabled != nil {
		cfg.Enabled = *settings.Enabled
	}
	// 4. 在“activation.effectiveConfig”中校验业务分支条件
	if settings.ServerURL != "" {
		cfg.ServerURL = settings.ServerURL
	}
	// 5. 在“activation.effectiveConfig”中校验业务分支条件
	if settings.PublicKeyPEM != "" {
		cfg.PublicKeyPEM = settings.PublicKeyPEM
	}
	// 6. 在“activation.effectiveConfig”中校验业务分支条件
	if settings.ProjectSlug != "" {
		cfg.ProjectSlug = settings.ProjectSlug
	}
	// 7. 在“activation.effectiveConfig”中校验业务分支条件
	if settings.ComponentSlug != "" {
		cfg.ComponentSlug = settings.ComponentSlug
	}
	// 8. 在“activation.effectiveConfig”中校验业务分支条件
	if settings.AllowSystemTrust != nil {
		cfg.AllowSystemTrust = *settings.AllowSystemTrust
	}
	// 9. 在“activation.effectiveConfig”中校验业务分支条件
	if settings.PinnedSPKIHashes != nil {
		cfg.PinnedSPKIHashes = settings.PinnedSPKIHashes
	}
	// 10. 调用“normalizeConfig”生成并返回“activation.effectiveConfig”的业务处理结果
	return normalizeConfig(cfg)
}

func (s *Service) effectiveLicenseKey(settings persistedSettings) string {
	// 1. 调用“strings.TrimSpace”校验“activation.effectiveLicenseKey”的业务前置条件或分支条件
	if s != nil && strings.TrimSpace(s.cfg.LicenseKey) != "" {
		return strings.TrimSpace(s.cfg.LicenseKey)
	}
	// 2. 调用“strings.TrimSpace”生成并返回“activation.effectiveLicenseKey”的业务处理结果
	return strings.TrimSpace(settings.LicenseKey)
}

func normalizeConfig(cfg Config) Config {
	// 1. 调用“strings.TrimRight”获取或更新“activation.normalizeConfig”的业务数据
	cfg.ServerURL = strings.TrimRight(strings.TrimSpace(cfg.ServerURL), "/")
	// 2. 调用“strings.TrimSpace”获取或更新“activation.normalizeConfig”的业务数据
	cfg.LicenseKey = strings.TrimSpace(cfg.LicenseKey)
	// 3. 调用“strings.TrimSpace”获取或更新“activation.normalizeConfig”的业务数据
	cfg.PublicKeyPEM = strings.TrimSpace(strings.ReplaceAll(cfg.PublicKeyPEM, `\n`, "\n"))
	// 4. 调用“strings.TrimSpace”获取或更新“activation.normalizeConfig”的业务数据
	cfg.ProjectSlug = strings.TrimSpace(cfg.ProjectSlug)
	// 5. 调用“strings.TrimSpace”获取或更新“activation.normalizeConfig”的业务数据
	cfg.ComponentSlug = strings.TrimSpace(cfg.ComponentSlug)
	// 6. 调用“trimList”获取或更新“activation.normalizeConfig”的业务数据
	cfg.PinnedSPKIHashes = trimList(cfg.PinnedSPKIHashes)
	// 7. 返回“activation.normalizeConfig”的业务处理结果
	return cfg
}

func validateConfig(cfg Config) error {
	// 1. 在“activation.validateConfig”中校验业务分支条件
	if !cfg.Enabled {
		return nil
	}
	// 2. 调用“strings.TrimSpace”校验“activation.validateConfig”的业务前置条件或分支条件
	if strings.TrimSpace(cfg.ServerURL) == "" {
		return errors.New("NEXUS_SERVER_URL_REQUIRED")
	}
	// 3. 调用“strings.TrimSpace”校验“activation.validateConfig”的业务前置条件或分支条件
	if strings.TrimSpace(cfg.ProjectSlug) == "" {
		return errors.New("NEXUS_PROJECT_SLUG_REQUIRED")
	}
	// 4. 调用“strings.TrimSpace”校验“activation.validateConfig”的业务前置条件或分支条件
	if strings.TrimSpace(cfg.ComponentSlug) == "" {
		return errors.New("NEXUS_COMPONENT_SLUG_REQUIRED")
	}
	// 5. 返回“activation.validateConfig”的业务处理结果
	return nil
}

func trimList(values []string) []string {
	// 1. 调用“make”获取或更新“activation.trimList”的业务数据
	out := make([]string, 0, len(values))
	// 2. 调用“strings.TrimSpace”遍历并处理“activation.trimList”的业务数据
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			out = append(out, value)
		}
	}
	// 3. 返回“activation.trimList”的业务处理结果
	return out
}

func licenseSuffix(value string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“activation.licenseSuffix”的业务数据
	value = strings.TrimSpace(value)
	// 2. 在“activation.licenseSuffix”中校验业务分支条件
	if value == "" {
		return ""
	}
	// 3. 在“activation.licenseSuffix”中声明业务处理所需数据
	const suffixLen = 6
	// 4. 调用“len”校验“activation.licenseSuffix”的业务前置条件或分支条件
	if len(value) <= suffixLen {
		return value
	}
	// 5. 调用“len”生成并返回“activation.licenseSuffix”的业务处理结果
	return value[len(value)-suffixLen:]
}

func isNoRows(err error) bool {
	// 1. 调用“errors.Is”生成并返回“activation.isNoRows”的业务处理结果
	return errors.Is(err, sql.ErrNoRows)
}
