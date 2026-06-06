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
	defaults := normalizeOnePassKeySettings(DefaultOnePassKeySettings())
	if q == nil {
		return &defaults, nil
	}
	var item entities.SystemSetting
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
	var rawMap map[string]any
	_ = json.Unmarshal([]byte(item.ValueJSON), &rawMap)
	var settings OnePassKeySettings
	if err := json.Unmarshal([]byte(item.ValueJSON), &settings); err != nil {
		return &defaults, nil
	}
	settings = mergeOnePassKeySettings(defaults, settings, rawMap)
	if item.UpdatedBy != "" {
		settings.UpdatedBy = item.UpdatedBy
	}
	if !item.UpdatedAt.IsZero() {
		settings.UpdatedAt = item.UpdatedAt
	}
	return &settings, nil
}

func SaveOnePassKeySettings(ctx context.Context, q repositories.Querier, settings OnePassKeySettings) error {
	if q == nil {
		return errors.New("nil db")
	}
	settings = normalizeOnePassKeySettings(settings)
	if err := ValidateOnePassKeySettings(settings); err != nil {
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
	`, OnePassKeySettingsKey, string(value), settings.UpdatedBy, settings.UpdatedAt)
}

func ValidateOnePassKeySettings(settings OnePassKeySettings) error {
	if strings.TrimSpace(settings.Headers.UserID) == "" {
		return errors.New("ONEPASSKEY_USER_ID_HEADER_REQUIRED")
	}
	if strings.TrimSpace(settings.Headers.UserRole) == "" {
		return errors.New("ONEPASSKEY_USER_ROLE_HEADER_REQUIRED")
	}
	if strings.TrimSpace(settings.Headers.DeviceID) == "" {
		return errors.New("ONEPASSKEY_DEVICE_ID_HEADER_REQUIRED")
	}
	if !isValidUserRole(settings.RoleMapping.Admin) ||
		!isValidUserRole(settings.RoleMapping.Normal) ||
		!isValidUserRole(settings.RoleMapping.FirstUser) {
		return errors.New("INVALID_ONEPASSKEY_ROLE_MAPPING")
	}
	if !isValidOnePassKeyEmailDomain(settings.EmailDomain) {
		return errors.New("INVALID_ONEPASSKEY_EMAIL_DOMAIN")
	}
	return nil
}

func normalizeOnePassKeySettings(settings OnePassKeySettings) OnePassKeySettings {
	defaults := DefaultOnePassKeySettings()
	settings.Headers.UserID = strings.TrimSpace(settings.Headers.UserID)
	settings.Headers.UserRole = strings.TrimSpace(settings.Headers.UserRole)
	settings.Headers.DeviceID = strings.TrimSpace(settings.Headers.DeviceID)
	settings.RoleMapping.Admin = strings.TrimSpace(settings.RoleMapping.Admin)
	settings.RoleMapping.Normal = strings.TrimSpace(settings.RoleMapping.Normal)
	settings.RoleMapping.FirstUser = strings.TrimSpace(settings.RoleMapping.FirstUser)
	settings.SubjectPrefix = strings.TrimSpace(settings.SubjectPrefix)
	settings.EmailDomain = strings.ToLower(strings.TrimSpace(settings.EmailDomain))
	settings.UpdatedBy = strings.TrimSpace(settings.UpdatedBy)
	if settings.Headers.UserID == "" {
		settings.Headers.UserID = defaults.Headers.UserID
	}
	if settings.Headers.UserRole == "" {
		settings.Headers.UserRole = defaults.Headers.UserRole
	}
	if settings.Headers.DeviceID == "" {
		settings.Headers.DeviceID = defaults.Headers.DeviceID
	}
	if settings.RoleMapping.Admin == "" {
		settings.RoleMapping.Admin = defaults.RoleMapping.Admin
	}
	if settings.RoleMapping.Normal == "" {
		settings.RoleMapping.Normal = defaults.RoleMapping.Normal
	}
	if settings.RoleMapping.FirstUser == "" {
		settings.RoleMapping.FirstUser = defaults.RoleMapping.FirstUser
	}
	if settings.EmailDomain == "" {
		settings.EmailDomain = defaults.EmailDomain
	}
	return settings
}

func mergeOnePassKeySettings(defaults, current OnePassKeySettings, raw map[string]any) OnePassKeySettings {
	current = normalizeOnePassKeySettings(current)
	if !hasNestedKey(raw, "enabled") {
		current.Enabled = defaults.Enabled
	}
	if !hasNestedKey(raw, "headers", "user_id") {
		current.Headers.UserID = defaults.Headers.UserID
	}
	if !hasNestedKey(raw, "headers", "user_role") {
		current.Headers.UserRole = defaults.Headers.UserRole
	}
	if !hasNestedKey(raw, "headers", "device_id") {
		current.Headers.DeviceID = defaults.Headers.DeviceID
	}
	if !hasNestedKey(raw, "role_mapping", "admin") {
		current.RoleMapping.Admin = defaults.RoleMapping.Admin
	}
	if !hasNestedKey(raw, "role_mapping", "normal") {
		current.RoleMapping.Normal = defaults.RoleMapping.Normal
	}
	if !hasNestedKey(raw, "role_mapping", "first_user") {
		current.RoleMapping.FirstUser = defaults.RoleMapping.FirstUser
	}
	if !hasNestedKey(raw, "subject_prefix") {
		current.SubjectPrefix = defaults.SubjectPrefix
	}
	if !hasNestedKey(raw, "email_domain") {
		current.EmailDomain = defaults.EmailDomain
	}
	if !hasNestedKey(raw, "updated_at") || current.UpdatedAt.IsZero() {
		current.UpdatedAt = defaults.UpdatedAt
	}
	if !hasNestedKey(raw, "updated_by") || strings.TrimSpace(current.UpdatedBy) == "" {
		current.UpdatedBy = defaults.UpdatedBy
	}
	return current
}

func isValidUserRole(role string) bool {
	switch strings.TrimSpace(role) {
	case "owner", "admin", "buyer", "seller", "warehouse_clerk", "auditor",
		"product_lead", "operations_lead", "supply_chain_lead", "store_manager", "store_clerk":
		return true
	default:
		return false
	}
}

func isValidOnePassKeyEmailDomain(domain string) bool {
	domain = strings.TrimSpace(domain)
	return domain != "" && !strings.ContainsAny(domain, " @/")
}
