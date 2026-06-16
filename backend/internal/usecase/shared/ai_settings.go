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
	// 1. 返回“shared.DefaultAISettings”的业务处理结果
	return AISettings{Protocol: AIProtocolChat}
}

func AISettingsFromValues(protocol, baseURL, model, apiKey string) AISettings {
	// 1. 调用“DefaultAISettings”获取或更新“shared.AISettingsFromValues”的业务数据
	settings := DefaultAISettings()
	// 2. 调用“NormalizeAIProtocol”校验“shared.AISettingsFromValues”的业务前置条件或分支条件
	if normalized := NormalizeAIProtocol(protocol); normalized != "" {
		settings.Protocol = normalized
	}
	// 3. 调用“strings.TrimSpace”获取或更新“shared.AISettingsFromValues”的业务数据
	settings.BaseURL = strings.TrimSpace(baseURL)
	// 4. 调用“strings.TrimSpace”获取或更新“shared.AISettingsFromValues”的业务数据
	settings.Model = strings.TrimSpace(model)
	// 5. 调用“strings.TrimSpace”获取或更新“shared.AISettingsFromValues”的业务数据
	settings.APIKey = strings.TrimSpace(apiKey)
	// 6. 返回“shared.AISettingsFromValues”的业务处理结果
	return settings
}

func NormalizeAIProtocol(protocol string) string {
	// 1. 调用“strings.ToLower”获取或更新“shared.NormalizeAIProtocol”的业务数据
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
	// 1. 调用“LoadAISettingsWithDefault”生成并返回“shared.LoadAISettings”的业务处理结果
	return LoadAISettingsWithDefault(ctx, q, DefaultAISettings())
}

func LoadAISettingsWithDefault(ctx context.Context, q repositories.Querier, defaults AISettings) (*AISettings, error) {
	// 1. 调用“normalizeAISettings”获取或更新“shared.LoadAISettingsWithDefault”的业务数据
	defaults = normalizeAISettings(defaults)
	// 2. 在“shared.LoadAISettingsWithDefault”中校验业务分支条件
	if defaults.Protocol == "" {
		defaults.Protocol = AIProtocolChat
	}
	// 3. 在“shared.LoadAISettingsWithDefault”中校验业务分支条件
	if q == nil {
		return &defaults, nil
	}
	// 4. 在“shared.LoadAISettingsWithDefault”中声明业务处理所需数据
	var item entities.SystemSetting
	// 5. 调用“Scan”校验“shared.LoadAISettingsWithDefault”的业务前置条件或分支条件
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
	// 6. 在“shared.LoadAISettingsWithDefault”中声明业务处理所需数据
	var settings AISettings
	// 7. 调用“json.Unmarshal”校验“shared.LoadAISettingsWithDefault”的业务前置条件或分支条件
	if err := json.Unmarshal([]byte(item.ValueJSON), &settings); err != nil {
		return &defaults, nil
	}
	// 8. 调用“mergeAISettings”获取或更新“shared.LoadAISettingsWithDefault”的业务数据
	settings = mergeAISettings(defaults, settings)
	// 9. 在“shared.LoadAISettingsWithDefault”中校验业务分支条件
	if item.UpdatedBy != "" {
		settings.UpdatedBy = item.UpdatedBy
	}
	// 10. 调用“item.UpdatedAt.IsZero”校验“shared.LoadAISettingsWithDefault”的业务前置条件或分支条件
	if !item.UpdatedAt.IsZero() {
		settings.UpdatedAt = item.UpdatedAt
	}
	// 11. 返回“shared.LoadAISettingsWithDefault”的业务处理结果
	return &settings, nil
}

func SaveAISettings(ctx context.Context, q repositories.Querier, settings AISettings) error {
	// 1. 调用“errors.New”校验“shared.SaveAISettings”的业务前置条件或分支条件
	if q == nil {
		return errors.New("nil db")
	}
	// 2. 调用“normalizeAISettings”获取或更新“shared.SaveAISettings”的业务数据
	settings = normalizeAISettings(settings)
	// 3. 调用“ValidateAISettings”校验“shared.SaveAISettings”的业务前置条件或分支条件
	if err := ValidateAISettings(settings); err != nil {
		return err
	}
	// 4. 调用“json.Marshal”获取或更新“shared.SaveAISettings”的业务数据
	value, err := json.Marshal(settings)
	// 5. 在“shared.SaveAISettings”中校验业务分支条件
	if err != nil {
		return err
	}
	// 6. 调用“q.Exec”生成并返回“shared.SaveAISettings”的业务处理结果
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
	// 1. 调用“ValidateAISettingsForModelList”校验“shared.ValidateAISettings”的业务前置条件或分支条件
	if err := ValidateAISettingsForModelList(settings); err != nil {
		return err
	}
	// 2. 调用“strings.TrimSpace”校验“shared.ValidateAISettings”的业务前置条件或分支条件
	if strings.TrimSpace(settings.Model) == "" {
		return errors.New("AI_MODEL_REQUIRED")
	}
	// 3. 返回“shared.ValidateAISettings”的业务处理结果
	return nil
}

func ValidateAISettingsForModelList(settings AISettings) error {
	// 1. 调用“NormalizeAIProtocol”校验“shared.ValidateAISettingsForModelList”的业务前置条件或分支条件
	if NormalizeAIProtocol(settings.Protocol) == "" {
		return errors.New("INVALID_AI_PROTOCOL")
	}
	// 2. 调用“isValidBaseURL”校验“shared.ValidateAISettingsForModelList”的业务前置条件或分支条件
	if !isValidBaseURL(settings.BaseURL) {
		return errors.New("INVALID_AI_BASE_URL")
	}
	// 3. 调用“strings.TrimSpace”校验“shared.ValidateAISettingsForModelList”的业务前置条件或分支条件
	if strings.TrimSpace(settings.APIKey) == "" {
		return errors.New("AI_API_KEY_REQUIRED")
	}
	// 4. 返回“shared.ValidateAISettingsForModelList”的业务处理结果
	return nil
}

func normalizeAISettings(settings AISettings) AISettings {
	// 1. 调用“NormalizeAIProtocol”获取或更新“shared.normalizeAISettings”的业务数据
	settings.Protocol = NormalizeAIProtocol(settings.Protocol)
	// 2. 调用“domainai.NormalizeEndpointBaseURL”获取或更新“shared.normalizeAISettings”的业务数据
	settings.BaseURL = domainai.NormalizeEndpointBaseURL(settings.Protocol, settings.BaseURL)
	// 3. 调用“strings.TrimSpace”获取或更新“shared.normalizeAISettings”的业务数据
	settings.APIKey = strings.TrimSpace(settings.APIKey)
	// 4. 调用“strings.TrimSpace”获取或更新“shared.normalizeAISettings”的业务数据
	settings.Model = strings.TrimSpace(settings.Model)
	// 5. 调用“strings.TrimSpace”获取或更新“shared.normalizeAISettings”的业务数据
	settings.UpdatedBy = strings.TrimSpace(settings.UpdatedBy)
	// 6. 返回“shared.normalizeAISettings”的业务处理结果
	return settings
}

func mergeAISettings(defaults, current AISettings) AISettings {
	// 1. 调用“normalizeAISettings”获取或更新“shared.mergeAISettings”的业务数据
	current = normalizeAISettings(current)
	// 2. 调用“normalizeAISettings”获取或更新“shared.mergeAISettings”的业务数据
	defaults = normalizeAISettings(defaults)
	// 3. 在“shared.mergeAISettings”中校验业务分支条件
	if current.Protocol == "" {
		current.Protocol = defaults.Protocol
	}
	// 4. 在“shared.mergeAISettings”中校验业务分支条件
	if current.BaseURL == "" {
		current.BaseURL = defaults.BaseURL
	}
	// 5. 在“shared.mergeAISettings”中校验业务分支条件
	if current.APIKey == "" {
		current.APIKey = defaults.APIKey
	}
	// 6. 在“shared.mergeAISettings”中校验业务分支条件
	if current.Model == "" {
		current.Model = defaults.Model
	}
	// 7. 返回“shared.mergeAISettings”的业务处理结果
	return current
}

func isValidBaseURL(value string) bool {
	// 1. 调用“strings.TrimSpace”获取或更新“shared.isValidBaseURL”的业务数据
	value = strings.TrimSpace(value)
	// 2. 在“shared.isValidBaseURL”中校验业务分支条件
	if value == "" {
		return false
	}
	// 3. 调用“url.Parse”获取或更新“shared.isValidBaseURL”的业务数据
	parsed, err := url.Parse(value)
	// 4. 在“shared.isValidBaseURL”中校验业务分支条件
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return false
	}
	// 5. 返回“shared.isValidBaseURL”的业务处理结果
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}
