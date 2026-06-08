package shared

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	domainai "cloudpsi-backend/internal/domain/aiquery"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

const (
	AISettingsKey = "ai_settings"

	AIProtocolResponse  = "response"
	AIProtocolChat      = "chat"
	AIProtocolAnthropic = "anthropic"
)

type AISettings struct {
	Protocol  string    `json:"protocol"`
	BaseURL   string    `json:"base_url"`
	APIKey    string    `json:"api_key"`
	Model     string    `json:"model"`
	UpdatedBy string    `json:"updated_by"`
	UpdatedAt time.Time `json:"updated_at"`
}

type AIModel struct {
	ID string `json:"id"`
}

type AIModelList struct {
	Models []AIModel `json:"models"`
}

func DefaultAISettings() AISettings {
	return AISettings{Protocol: AIProtocolChat}
}

func AISettingsFromValues(protocol, baseURL, model, apiKey string) AISettings {
	settings := DefaultAISettings()
	if normalized := NormalizeAIProtocol(protocol); normalized != "" {
		settings.Protocol = normalized
	}
	settings.BaseURL = strings.TrimSpace(baseURL)
	settings.Model = strings.TrimSpace(model)
	settings.APIKey = strings.TrimSpace(apiKey)
	return settings
}

func NormalizeAIProtocol(protocol string) string {
	switch strings.ToLower(strings.TrimSpace(protocol)) {
	case "", AIProtocolChat:
		return AIProtocolChat
	case "responses", AIProtocolResponse:
		return AIProtocolResponse
	case "claude", AIProtocolAnthropic:
		return AIProtocolAnthropic
	default:
		return ""
	}
}

func LoadAISettings(ctx context.Context, q repositories.Querier) (*AISettings, error) {
	return LoadAISettingsWithDefault(ctx, q, DefaultAISettings())
}

func LoadAISettingsWithDefault(ctx context.Context, q repositories.Querier, defaults AISettings) (*AISettings, error) {
	defaults = normalizeAISettings(defaults)
	if defaults.Protocol == "" {
		defaults.Protocol = AIProtocolChat
	}
	if q == nil {
		return &defaults, nil
	}
	var item entities.SystemSetting
	if err := q.QueryRow(ctx, `
		SELECT key, value_json, updated_by, updated_at
		FROM system_settings
		WHERE key = $1
	`, AISettingsKey).Scan(&item.Key, &item.ValueJSON, &item.UpdatedBy, &item.UpdatedAt); err != nil {
		if isNoRows(err) {
			return &defaults, nil
		}
		return nil, err
	}
	var settings AISettings
	if err := json.Unmarshal([]byte(item.ValueJSON), &settings); err != nil {
		return &defaults, nil
	}
	settings = mergeAISettings(defaults, settings)
	if item.UpdatedBy != "" {
		settings.UpdatedBy = item.UpdatedBy
	}
	if !item.UpdatedAt.IsZero() {
		settings.UpdatedAt = item.UpdatedAt
	}
	return &settings, nil
}

func SaveAISettings(ctx context.Context, q repositories.Querier, settings AISettings) error {
	if q == nil {
		return errors.New("nil db")
	}
	settings = normalizeAISettings(settings)
	if err := ValidateAISettings(settings); err != nil {
		return err
	}
	value, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	return q.Exec(ctx, `
		INSERT INTO system_settings (key, value_json, updated_by, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (key) DO UPDATE
		SET value_json = EXCLUDED.value_json,
		    updated_by = EXCLUDED.updated_by,
		    updated_at = EXCLUDED.updated_at
	`, AISettingsKey, string(value), settings.UpdatedBy, settings.UpdatedAt)
}

func ValidateAISettings(settings AISettings) error {
	if err := ValidateAISettingsForModelList(settings); err != nil {
		return err
	}
	if strings.TrimSpace(settings.Model) == "" {
		return errors.New("AI_MODEL_REQUIRED")
	}
	return nil
}

func ValidateAISettingsForModelList(settings AISettings) error {
	if NormalizeAIProtocol(settings.Protocol) == "" {
		return errors.New("INVALID_AI_PROTOCOL")
	}
	if !isValidBaseURL(settings.BaseURL) {
		return errors.New("INVALID_AI_BASE_URL")
	}
	if strings.TrimSpace(settings.APIKey) == "" {
		return errors.New("AI_API_KEY_REQUIRED")
	}
	return nil
}

func normalizeAISettings(settings AISettings) AISettings {
	settings.Protocol = NormalizeAIProtocol(settings.Protocol)
	settings.BaseURL = domainai.NormalizeEndpointBaseURL(settings.Protocol, settings.BaseURL)
	settings.APIKey = strings.TrimSpace(settings.APIKey)
	settings.Model = strings.TrimSpace(settings.Model)
	settings.UpdatedBy = strings.TrimSpace(settings.UpdatedBy)
	return settings
}

func mergeAISettings(defaults, current AISettings) AISettings {
	current = normalizeAISettings(current)
	defaults = normalizeAISettings(defaults)
	if current.Protocol == "" {
		current.Protocol = defaults.Protocol
	}
	if current.BaseURL == "" {
		current.BaseURL = defaults.BaseURL
	}
	if current.APIKey == "" {
		current.APIKey = defaults.APIKey
	}
	if current.Model == "" {
		current.Model = defaults.Model
	}
	return current
}

func isValidBaseURL(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}
