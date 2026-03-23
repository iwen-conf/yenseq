package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/interfaces/rest/dto/responses"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const adminConsoleSettingKey = "admin_console"

type adminConsolePermissionProfile struct {
	ReviewDocuments  bool `json:"review_documents"`
	ManageMasterData bool `json:"manage_master_data"`
	ExportReports    bool `json:"export_reports"`
	ViewSettlement   bool `json:"view_settlement"`
	ManageSettlement bool `json:"manage_settlement"`
	ViewAudit        bool `json:"view_audit"`
	ManageUsers      bool `json:"manage_users"`
}

type adminConsolePermissionMatrix struct {
	Owner          adminConsolePermissionProfile `json:"owner"`
	Admin          adminConsolePermissionProfile `json:"admin"`
	Buyer          adminConsolePermissionProfile `json:"buyer"`
	Seller         adminConsolePermissionProfile `json:"seller"`
	WarehouseClerk adminConsolePermissionProfile `json:"warehouse_clerk"`
	Auditor        adminConsolePermissionProfile `json:"auditor"`
}

type adminConsoleAlertPolicy struct {
	LowStockEnabled            bool `json:"low_stock_enabled"`
	PendingReviewEnabled       bool `json:"pending_review_enabled"`
	SettlementOverdueEnabled   bool `json:"settlement_overdue_enabled"`
	SettlementOverdueGraceDays int  `json:"settlement_overdue_grace_days"`
}

type adminConsoleSettings struct {
	Permissions adminConsolePermissionMatrix `json:"permissions"`
	Alerts      adminConsoleAlertPolicy      `json:"alerts"`
	UpdatedBy   string                       `json:"updated_by"`
	UpdatedAt   time.Time                    `json:"updated_at"`
}

func defaultAdminConsoleSettings() adminConsoleSettings {
	return adminConsoleSettings{
		Permissions: adminConsolePermissionMatrix{
			Owner: adminConsolePermissionProfile{
				ReviewDocuments:  true,
				ManageMasterData: true,
				ExportReports:    true,
				ViewSettlement:   true,
				ManageSettlement: true,
				ViewAudit:        true,
				ManageUsers:      true,
			},
			Admin: adminConsolePermissionProfile{
				ReviewDocuments:  true,
				ManageMasterData: true,
				ExportReports:    true,
				ViewSettlement:   true,
				ManageSettlement: true,
				ViewAudit:        true,
				ManageUsers:      true,
			},
			Buyer: adminConsolePermissionProfile{
				ManageMasterData: true,
			},
			Seller: adminConsolePermissionProfile{
				ManageMasterData: true,
			},
			WarehouseClerk: adminConsolePermissionProfile{},
			Auditor: adminConsolePermissionProfile{
				ExportReports:  true,
				ViewSettlement: true,
				ViewAudit:      true,
			},
		},
		Alerts: adminConsoleAlertPolicy{
			LowStockEnabled:            true,
			PendingReviewEnabled:       true,
			SettlementOverdueEnabled:   true,
			SettlementOverdueGraceDays: 0,
		},
	}
}

func (c *Controllers) GetAdminConsoleSettings(ctx *gin.Context) {
	settings, err := c.loadAdminConsoleSettings(ctx.Request.Context())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, settings)
}

func (c *Controllers) UpdateAdminConsoleSettings(ctx *gin.Context) {
	var payload adminConsoleSettings
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	payload.UpdatedBy = strings.TrimSpace(ctx.GetString("user_id"))
	payload.UpdatedAt = time.Now().UTC()
	if err := validateAdminConsoleSettings(payload); err != nil {
		responses.BadRequest(ctx, err.Error(), validationMessageForAdminConsole(err))
		return
	}
	if err := c.saveAdminConsoleSettings(ctx, payload); err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, payload)
}

func (c *Controllers) loadAdminConsoleSettings(ctx context.Context) (*adminConsoleSettings, error) {
	defaults := defaultAdminConsoleSettings()
	if c.db == nil {
		return &defaults, nil
	}
	var item entities.SystemSetting
	if err := c.db.WithContext(ctx).First(&item, "key = ?", adminConsoleSettingKey).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &defaults, nil
		}
		return nil, err
	}
	var settings adminConsoleSettings
	if err := json.Unmarshal([]byte(item.ValueJSON), &settings); err != nil {
		return &defaults, nil
	}
	settings = mergeAdminConsoleSettings(defaults, settings)
	return &settings, nil
}

func (c *Controllers) saveAdminConsoleSettings(ctx *gin.Context, settings adminConsoleSettings) error {
	if c.db == nil {
		return errors.New("nil db")
	}
	value, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	item := entities.SystemSetting{
		Key:       adminConsoleSettingKey,
		ValueJSON: string(value),
		UpdatedBy: settings.UpdatedBy,
		UpdatedAt: settings.UpdatedAt,
	}
	return c.db.WithContext(ctx).Save(&item).Error
}

func mergeAdminConsoleSettings(defaults, current adminConsoleSettings) adminConsoleSettings {
	if current.UpdatedAt.IsZero() {
		current.UpdatedAt = defaults.UpdatedAt
	}
	if strings.TrimSpace(current.UpdatedBy) == "" {
		current.UpdatedBy = defaults.UpdatedBy
	}
	return current
}

func validateAdminConsoleSettings(settings adminConsoleSettings) error {
	if settings.Alerts.SettlementOverdueGraceDays < 0 || settings.Alerts.SettlementOverdueGraceDays > 60 {
		return errors.New("INVALID_SETTLEMENT_OVERDUE_GRACE_DAYS")
	}
	return nil
}

func validationMessageForAdminConsole(err error) string {
	switch err.Error() {
	case "INVALID_SETTLEMENT_OVERDUE_GRACE_DAYS":
		return "超期宽限天数必须在 0 到 60 之间"
	default:
		return "控制台配置不合法"
	}
}
