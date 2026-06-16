package shared

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

const OnePassKeySettingsKey = "onepasskey_settings"

type OnePassKeyHeaderSettings struct {
	UserID   string `json:"user_id"`
	UserRole string `json:"user_role"`
	DeviceID string `json:"device_id"`
}

type OnePassKeyRoleMapping struct {
	Admin     string `json:"admin"`
	Normal    string `json:"normal"`
	FirstUser string `json:"first_user"`
}

type OnePassKeySettings struct {
	Enabled       bool                     `json:"enabled"`
	Headers       OnePassKeyHeaderSettings `json:"headers"`
	RoleMapping   OnePassKeyRoleMapping    `json:"role_mapping"`
	SubjectPrefix string                   `json:"subject_prefix"`
	EmailDomain   string                   `json:"email_domain"`
	UpdatedBy     string                   `json:"updated_by"`
	UpdatedAt     time.Time                `json:"updated_at"`
}

func DefaultOnePassKeySettings() OnePassKeySettings {
	// 1. 返回“shared.DefaultOnePassKeySettings”的业务处理结果
	return OnePassKeySettings{
		Enabled: true,
		Headers: OnePassKeyHeaderSettings{
			UserID:   "X-HC-User-ID",
			UserRole: "X-HC-User-Role",
			DeviceID: "X-HC-Device-ID",
		},
		RoleMapping: OnePassKeyRoleMapping{
			Admin:     "admin",
			Normal:    "warehouse_clerk",
			FirstUser: "owner",
		},
		SubjectPrefix: "onepasskey:",
		EmailDomain:   "onepasskey.local",
	}
}

func LoadOnePassKeySettings(ctx context.Context, q repositories.Querier) (*OnePassKeySettings, error) {
	// 1. 调用“normalizeOnePassKeySettings”获取或更新“shared.LoadOnePassKeySettings”的业务数据
	defaults := normalizeOnePassKeySettings(DefaultOnePassKeySettings())
	// 2. 在“shared.LoadOnePassKeySettings”中校验业务分支条件
	if q == nil {
		return &defaults, nil
	}
	// 3. 在“shared.LoadOnePassKeySettings”中声明业务处理所需数据
	var item entities.SystemSetting
	// 4. 调用“Scan”校验“shared.LoadOnePassKeySettings”的业务前置条件或分支条件
	if err := q.QueryRow(ctx, `
		SELECT key, value_json, updated_by, updated_at
		FROM system_settings
		WHERE key = $1
	`, OnePassKeySettingsKey).Scan(&item.Key, &item.ValueJSON, &item.UpdatedBy, &item.UpdatedAt); err != nil {
		if isNoRows(err) {
			return &defaults, nil
		}
		return nil, err
	}
	// 5. 在“shared.LoadOnePassKeySettings”中声明业务处理所需数据
	var rawMap map[string]any
	// 6. 调用“json.Unmarshal”获取或更新“shared.LoadOnePassKeySettings”的业务数据
	_ = json.Unmarshal([]byte(item.ValueJSON), &rawMap)
	// 7. 在“shared.LoadOnePassKeySettings”中声明业务处理所需数据
	var settings OnePassKeySettings
	// 8. 调用“json.Unmarshal”校验“shared.LoadOnePassKeySettings”的业务前置条件或分支条件
	if err := json.Unmarshal([]byte(item.ValueJSON), &settings); err != nil {
		return &defaults, nil
	}
	// 9. 调用“mergeOnePassKeySettings”获取或更新“shared.LoadOnePassKeySettings”的业务数据
	settings = mergeOnePassKeySettings(defaults, settings, rawMap)
	// 10. 在“shared.LoadOnePassKeySettings”中校验业务分支条件
	if item.UpdatedBy != "" {
		settings.UpdatedBy = item.UpdatedBy
	}
	// 11. 调用“item.UpdatedAt.IsZero”校验“shared.LoadOnePassKeySettings”的业务前置条件或分支条件
	if !item.UpdatedAt.IsZero() {
		settings.UpdatedAt = item.UpdatedAt
	}
	// 12. 返回“shared.LoadOnePassKeySettings”的业务处理结果
	return &settings, nil
}

func SaveOnePassKeySettings(ctx context.Context, q repositories.Querier, settings OnePassKeySettings) error {
	// 1. 调用“errors.New”校验“shared.SaveOnePassKeySettings”的业务前置条件或分支条件
	if q == nil {
		return errors.New("nil db")
	}
	// 2. 调用“normalizeOnePassKeySettings”获取或更新“shared.SaveOnePassKeySettings”的业务数据
	settings = normalizeOnePassKeySettings(settings)
	// 3. 调用“ValidateOnePassKeySettings”校验“shared.SaveOnePassKeySettings”的业务前置条件或分支条件
	if err := ValidateOnePassKeySettings(settings); err != nil {
		return err
	}
	// 4. 调用“json.Marshal”获取或更新“shared.SaveOnePassKeySettings”的业务数据
	value, err := json.Marshal(settings)
	// 5. 在“shared.SaveOnePassKeySettings”中校验业务分支条件
	if err != nil {
		return err
	}
	// 6. 调用“q.Exec”生成并返回“shared.SaveOnePassKeySettings”的业务处理结果
	return q.Exec(ctx, `
		INSERT INTO system_settings (key, value_json, updated_by, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (key) DO UPDATE
		SET value_json = EXCLUDED.value_json,
		    updated_by = EXCLUDED.updated_by,
		    updated_at = EXCLUDED.updated_at
	`, OnePassKeySettingsKey, string(value), settings.UpdatedBy, settings.UpdatedAt)
}

func ValidateOnePassKeySettings(settings OnePassKeySettings) error {
	// 1. 调用“strings.TrimSpace”校验“shared.ValidateOnePassKeySettings”的业务前置条件或分支条件
	if strings.TrimSpace(settings.Headers.UserID) == "" {
		return errors.New("ONEPASSKEY_USER_ID_HEADER_REQUIRED")
	}
	// 2. 调用“strings.TrimSpace”校验“shared.ValidateOnePassKeySettings”的业务前置条件或分支条件
	if strings.TrimSpace(settings.Headers.UserRole) == "" {
		return errors.New("ONEPASSKEY_USER_ROLE_HEADER_REQUIRED")
	}
	// 3. 调用“strings.TrimSpace”校验“shared.ValidateOnePassKeySettings”的业务前置条件或分支条件
	if strings.TrimSpace(settings.Headers.DeviceID) == "" {
		return errors.New("ONEPASSKEY_DEVICE_ID_HEADER_REQUIRED")
	}
	// 4. 调用“isValidUserRole”校验“shared.ValidateOnePassKeySettings”的业务前置条件或分支条件
	if !isValidUserRole(settings.RoleMapping.Admin) ||
		!isValidUserRole(settings.RoleMapping.Normal) ||
		!isValidUserRole(settings.RoleMapping.FirstUser) {
		return errors.New("INVALID_ONEPASSKEY_ROLE_MAPPING")
	}
	// 5. 调用“isValidOnePassKeyEmailDomain”校验“shared.ValidateOnePassKeySettings”的业务前置条件或分支条件
	if !isValidOnePassKeyEmailDomain(settings.EmailDomain) {
		return errors.New("INVALID_ONEPASSKEY_EMAIL_DOMAIN")
	}
	// 6. 返回“shared.ValidateOnePassKeySettings”的业务处理结果
	return nil
}

func normalizeOnePassKeySettings(settings OnePassKeySettings) OnePassKeySettings {
	// 1. 调用“DefaultOnePassKeySettings”获取或更新“shared.normalizeOnePassKeySettings”的业务数据
	defaults := DefaultOnePassKeySettings()
	// 2. 调用“strings.TrimSpace”获取或更新“shared.normalizeOnePassKeySettings”的业务数据
	settings.Headers.UserID = strings.TrimSpace(settings.Headers.UserID)
	// 3. 调用“strings.TrimSpace”获取或更新“shared.normalizeOnePassKeySettings”的业务数据
	settings.Headers.UserRole = strings.TrimSpace(settings.Headers.UserRole)
	// 4. 调用“strings.TrimSpace”获取或更新“shared.normalizeOnePassKeySettings”的业务数据
	settings.Headers.DeviceID = strings.TrimSpace(settings.Headers.DeviceID)
	// 5. 调用“strings.TrimSpace”获取或更新“shared.normalizeOnePassKeySettings”的业务数据
	settings.RoleMapping.Admin = strings.TrimSpace(settings.RoleMapping.Admin)
	// 6. 调用“strings.TrimSpace”获取或更新“shared.normalizeOnePassKeySettings”的业务数据
	settings.RoleMapping.Normal = strings.TrimSpace(settings.RoleMapping.Normal)
	// 7. 调用“strings.TrimSpace”获取或更新“shared.normalizeOnePassKeySettings”的业务数据
	settings.RoleMapping.FirstUser = strings.TrimSpace(settings.RoleMapping.FirstUser)
	// 8. 调用“strings.TrimSpace”获取或更新“shared.normalizeOnePassKeySettings”的业务数据
	settings.SubjectPrefix = strings.TrimSpace(settings.SubjectPrefix)
	// 9. 调用“strings.ToLower”获取或更新“shared.normalizeOnePassKeySettings”的业务数据
	settings.EmailDomain = strings.ToLower(strings.TrimSpace(settings.EmailDomain))
	// 10. 调用“strings.TrimSpace”获取或更新“shared.normalizeOnePassKeySettings”的业务数据
	settings.UpdatedBy = strings.TrimSpace(settings.UpdatedBy)
	// 11. 在“shared.normalizeOnePassKeySettings”中校验业务分支条件
	if settings.Headers.UserID == "" {
		settings.Headers.UserID = defaults.Headers.UserID
	}
	// 12. 在“shared.normalizeOnePassKeySettings”中校验业务分支条件
	if settings.Headers.UserRole == "" {
		settings.Headers.UserRole = defaults.Headers.UserRole
	}
	// 13. 在“shared.normalizeOnePassKeySettings”中校验业务分支条件
	if settings.Headers.DeviceID == "" {
		settings.Headers.DeviceID = defaults.Headers.DeviceID
	}
	// 14. 在“shared.normalizeOnePassKeySettings”中校验业务分支条件
	if settings.RoleMapping.Admin == "" {
		settings.RoleMapping.Admin = defaults.RoleMapping.Admin
	}
	// 15. 在“shared.normalizeOnePassKeySettings”中校验业务分支条件
	if settings.RoleMapping.Normal == "" {
		settings.RoleMapping.Normal = defaults.RoleMapping.Normal
	}
	// 16. 在“shared.normalizeOnePassKeySettings”中校验业务分支条件
	if settings.RoleMapping.FirstUser == "" {
		settings.RoleMapping.FirstUser = defaults.RoleMapping.FirstUser
	}
	// 17. 在“shared.normalizeOnePassKeySettings”中校验业务分支条件
	if settings.EmailDomain == "" {
		settings.EmailDomain = defaults.EmailDomain
	}
	// 18. 返回“shared.normalizeOnePassKeySettings”的业务处理结果
	return settings
}

func mergeOnePassKeySettings(defaults, current OnePassKeySettings, raw map[string]any) OnePassKeySettings {
	// 1. 调用“normalizeOnePassKeySettings”获取或更新“shared.mergeOnePassKeySettings”的业务数据
	current = normalizeOnePassKeySettings(current)
	// 2. 调用“hasNestedKey”校验“shared.mergeOnePassKeySettings”的业务前置条件或分支条件
	if !hasNestedKey(raw, "enabled") {
		current.Enabled = defaults.Enabled
	}
	// 3. 调用“hasNestedKey”校验“shared.mergeOnePassKeySettings”的业务前置条件或分支条件
	if !hasNestedKey(raw, "headers", "user_id") {
		current.Headers.UserID = defaults.Headers.UserID
	}
	// 4. 调用“hasNestedKey”校验“shared.mergeOnePassKeySettings”的业务前置条件或分支条件
	if !hasNestedKey(raw, "headers", "user_role") {
		current.Headers.UserRole = defaults.Headers.UserRole
	}
	// 5. 调用“hasNestedKey”校验“shared.mergeOnePassKeySettings”的业务前置条件或分支条件
	if !hasNestedKey(raw, "headers", "device_id") {
		current.Headers.DeviceID = defaults.Headers.DeviceID
	}
	// 6. 调用“hasNestedKey”校验“shared.mergeOnePassKeySettings”的业务前置条件或分支条件
	if !hasNestedKey(raw, "role_mapping", "admin") {
		current.RoleMapping.Admin = defaults.RoleMapping.Admin
	}
	// 7. 调用“hasNestedKey”校验“shared.mergeOnePassKeySettings”的业务前置条件或分支条件
	if !hasNestedKey(raw, "role_mapping", "normal") {
		current.RoleMapping.Normal = defaults.RoleMapping.Normal
	}
	// 8. 调用“hasNestedKey”校验“shared.mergeOnePassKeySettings”的业务前置条件或分支条件
	if !hasNestedKey(raw, "role_mapping", "first_user") {
		current.RoleMapping.FirstUser = defaults.RoleMapping.FirstUser
	}
	// 9. 调用“hasNestedKey”校验“shared.mergeOnePassKeySettings”的业务前置条件或分支条件
	if !hasNestedKey(raw, "subject_prefix") {
		current.SubjectPrefix = defaults.SubjectPrefix
	}
	// 10. 调用“hasNestedKey”校验“shared.mergeOnePassKeySettings”的业务前置条件或分支条件
	if !hasNestedKey(raw, "email_domain") {
		current.EmailDomain = defaults.EmailDomain
	}
	// 11. 调用“hasNestedKey”校验“shared.mergeOnePassKeySettings”的业务前置条件或分支条件
	if !hasNestedKey(raw, "updated_at") || current.UpdatedAt.IsZero() {
		current.UpdatedAt = defaults.UpdatedAt
	}
	// 12. 调用“hasNestedKey”校验“shared.mergeOnePassKeySettings”的业务前置条件或分支条件
	if !hasNestedKey(raw, "updated_by") || strings.TrimSpace(current.UpdatedBy) == "" {
		current.UpdatedBy = defaults.UpdatedBy
	}
	// 13. 返回“shared.mergeOnePassKeySettings”的业务处理结果
	return current
}

func isValidUserRole(role string) bool {
	// 1. 调用“strings.TrimSpace”获取或更新“shared.isValidUserRole”的业务数据
	switch strings.TrimSpace(role) {
	case "owner", "admin", "buyer", "seller", "warehouse_clerk", "auditor",
		"product_lead", "operations_lead", "supply_chain_lead", "store_manager", "store_clerk":
		return true
	default:
		return false
	}
}

func isValidOnePassKeyEmailDomain(domain string) bool {
	// 1. 调用“strings.TrimSpace”获取或更新“shared.isValidOnePassKeyEmailDomain”的业务数据
	domain = strings.TrimSpace(domain)
	// 2. 调用“strings.ContainsAny”生成并返回“shared.isValidOnePassKeyEmailDomain”的业务处理结果
	return domain != "" && !strings.ContainsAny(domain, " @/")
}
