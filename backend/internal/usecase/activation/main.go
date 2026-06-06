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
	"github.com/jackc/pgx/v5"
)

const (
	SettingKey = "nexus_activation"

	stateInactive  = "INACTIVE"
	stateActivated = "ACTIVATED"
	stateError     = "ERROR"
)

type persistedSettings struct {
	LicenseKey    string    `json:"license_key,omitempty"`
	ProjectSlug   string    `json:"project_slug,omitempty"`
	ExpiresAt     string    `json:"expires_at,omitempty"`
	ActivatedAt   time.Time `json:"activated_at,omitempty"`
	LastStatus    string    `json:"last_status,omitempty"`
	LastCheckedAt time.Time `json:"last_checked_at,omitempty"`
	LastErrorCode string    `json:"last_error_code,omitempty"`
	LastErrorMsg  string    `json:"last_error_message,omitempty"`
}

type Service struct {
	q      repositories.Querier
	cfg    Config
	client Client
}

func New(q repositories.Querier, cfg Config) Contract {
	return &Service{q: q, cfg: normalizeConfig(cfg), client: SDKClient{}}
}

func NewWithClient(q repositories.Querier, cfg Config, client Client) *Service {
	if client == nil {
		client = SDKClient{}
	}
	return &Service{q: q, cfg: normalizeConfig(cfg), client: client}
}

func (s *Service) Status(ctx context.Context) (*Status, error) {
	settings, updatedBy, updatedAt, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	return s.statusFrom(settings, updatedBy, updatedAt), nil
}

func (s *Service) Activate(ctx context.Context, params ActivateParams) (*Status, error) {
	if s == nil {
		return nil, errors.New("missing activation service")
	}
	if !s.cfg.Enabled {
		return nil, errors.New("NEXUS_DISABLED")
	}
	params.Code = strings.TrimSpace(params.Code)
	params.Organization = strings.TrimSpace(params.Organization)
	params.Email = strings.TrimSpace(params.Email)
	params.UpdatedBy = strings.TrimSpace(params.UpdatedBy)
	if params.Code == "" {
		return nil, errors.New("NEXUS_CODE_REQUIRED")
	}
	if params.Organization == "" {
		return nil, errors.New("NEXUS_ORGANIZATION_REQUIRED")
	}

	result, err := s.client.Activate(ctx, ActivateRequest{
		ServerURL:        s.cfg.ServerURL,
		Code:             params.Code,
		Organization:     params.Organization,
		Email:            params.Email,
		Timeout:          s.cfg.ActivationTimeout,
		AllowSystemTrust: s.cfg.AllowSystemTrust,
		PinnedSPKIHashes: append([]string(nil), s.cfg.PinnedSPKIHashes...),
	})
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	settings, _, _, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	settings.LicenseKey = strings.TrimSpace(result.LicenseKey)
	settings.ExpiresAt = strings.TrimSpace(result.ExpiresAt)
	settings.ProjectSlug = strings.TrimSpace(result.ProjectSlug)
	if settings.ProjectSlug == "" {
		settings.ProjectSlug = s.cfg.ProjectSlug
	}
	settings.ActivatedAt = now
	settings.LastStatus = stateActivated
	settings.LastErrorCode = ""
	settings.LastErrorMsg = ""

	if err := s.save(ctx, settings, params.UpdatedBy, now); err != nil {
		return nil, err
	}
	return s.Check(ctx, params.UpdatedBy)
}

func (s *Service) Check(ctx context.Context, updatedBy string) (*Status, error) {
	if s == nil {
		return nil, errors.New("missing activation service")
	}
	settings, _, _, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	updatedBy = strings.TrimSpace(updatedBy)
	licenseKey := s.effectiveLicenseKey(settings)
	settings.LastCheckedAt = now
	settings.LastErrorCode = ""
	settings.LastErrorMsg = ""

	switch {
	case !s.cfg.Enabled:
		settings.LastStatus = stateInactive
		settings.LastErrorCode = "NEXUS_DISABLED"
		settings.LastErrorMsg = "Nexus activation is disabled"
	case strings.TrimSpace(licenseKey) == "":
		settings.LastStatus = stateInactive
		settings.LastErrorCode = "NEXUS_NOT_ACTIVATED"
		settings.LastErrorMsg = "Nexus license key is not configured"
	case strings.TrimSpace(s.cfg.PublicKeyPEM) == "":
		settings.LastStatus = stateActivated
		settings.LastErrorCode = "NEXUS_PUBLIC_KEY_MISSING"
		settings.LastErrorMsg = "Nexus public key PEM is required before license verification"
	default:
		state, verifyErr := s.client.Verify(ctx, VerifyRequest{
			ServerURL:         s.cfg.ServerURL,
			LicenseKey:        licenseKey,
			PublicKeyPEM:      s.cfg.PublicKeyPEM,
			ProjectSlug:       s.cfg.ProjectSlug,
			ComponentSlug:     s.cfg.ComponentSlug,
			HeartbeatInterval: s.cfg.HeartbeatInterval,
			AllowSystemTrust:  s.cfg.AllowSystemTrust,
			PinnedSPKIHashes:  append([]string(nil), s.cfg.PinnedSPKIHashes...),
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

	if err := s.save(ctx, settings, updatedBy, now); err != nil {
		return nil, err
	}
	return s.statusFrom(settings, updatedBy, now), nil
}

func (s *Service) load(ctx context.Context) (persistedSettings, string, time.Time, error) {
	if s == nil || s.q == nil {
		return persistedSettings{}, "", time.Time{}, nil
	}
	var item entities.SystemSetting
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
	var settings persistedSettings
	if err := json.Unmarshal([]byte(item.ValueJSON), &settings); err != nil {
		return persistedSettings{}, item.UpdatedBy, item.UpdatedAt, nil
	}
	return settings, item.UpdatedBy, item.UpdatedAt, nil
}

func (s *Service) save(ctx context.Context, settings persistedSettings, updatedBy string, updatedAt time.Time) error {
	if s == nil || s.q == nil {
		return errors.New("nil db")
	}
	settings.LicenseKey = strings.TrimSpace(settings.LicenseKey)
	settings.ProjectSlug = strings.TrimSpace(settings.ProjectSlug)
	settings.ExpiresAt = strings.TrimSpace(settings.ExpiresAt)
	settings.LastStatus = strings.TrimSpace(settings.LastStatus)
	settings.LastErrorCode = strings.TrimSpace(settings.LastErrorCode)
	settings.LastErrorMsg = strings.TrimSpace(settings.LastErrorMsg)
	value, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	return s.q.Exec(ctx, `
		INSERT INTO system_settings (key, value_json, updated_by, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (key) DO UPDATE
		SET value_json = EXCLUDED.value_json,
		    updated_by = EXCLUDED.updated_by,
		    updated_at = EXCLUDED.updated_at
	`, SettingKey, string(value), strings.TrimSpace(updatedBy), updatedAt)
}

func (s *Service) statusFrom(settings persistedSettings, updatedBy string, updatedAt time.Time) *Status {
	cfg := Config{}
	if s != nil {
		cfg = s.cfg
	}
	licenseKey := s.effectiveLicenseKey(settings)
	state := strings.TrimSpace(settings.LastStatus)
	if state == "" {
		if strings.TrimSpace(licenseKey) == "" {
			state = stateInactive
		} else {
			state = stateActivated
		}
	}
	return &Status{
		Enabled:          cfg.Enabled,
		Configured:       strings.TrimSpace(cfg.ServerURL) != "" && strings.TrimSpace(cfg.ProjectSlug) != "" && strings.TrimSpace(cfg.ComponentSlug) != "",
		Activated:        strings.TrimSpace(licenseKey) != "",
		Verifiable:       strings.TrimSpace(licenseKey) != "" && strings.TrimSpace(cfg.PublicKeyPEM) != "",
		ServerURL:        cfg.ServerURL,
		ProjectSlug:      cfg.ProjectSlug,
		ComponentSlug:    cfg.ComponentSlug,
		LicenseKeySuffix: licenseSuffix(licenseKey),
		State:            state,
		ExpiresAt:        settings.ExpiresAt,
		LastCheckedAt:    settings.LastCheckedAt,
		ErrorCode:        settings.LastErrorCode,
		ErrorMessage:     settings.LastErrorMsg,
		UpdatedBy:        strings.TrimSpace(updatedBy),
		UpdatedAt:        updatedAt,
	}
}

func (s *Service) effectiveLicenseKey(settings persistedSettings) string {
	if s != nil && strings.TrimSpace(s.cfg.LicenseKey) != "" {
		return strings.TrimSpace(s.cfg.LicenseKey)
	}
	return strings.TrimSpace(settings.LicenseKey)
}

func normalizeConfig(cfg Config) Config {
	cfg.ServerURL = strings.TrimRight(strings.TrimSpace(cfg.ServerURL), "/")
	cfg.LicenseKey = strings.TrimSpace(cfg.LicenseKey)
	cfg.PublicKeyPEM = strings.TrimSpace(strings.ReplaceAll(cfg.PublicKeyPEM, `\n`, "\n"))
	cfg.ProjectSlug = strings.TrimSpace(cfg.ProjectSlug)
	cfg.ComponentSlug = strings.TrimSpace(cfg.ComponentSlug)
	cfg.PinnedSPKIHashes = trimList(cfg.PinnedSPKIHashes)
	return cfg
}

func trimList(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}

func licenseSuffix(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	const suffixLen = 6
	if len(value) <= suffixLen {
		return value
	}
	return value[len(value)-suffixLen:]
}

func isNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows)
}
