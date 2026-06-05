package controllers

import (
	"context"
	"errors"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	dashboardUC "cloudpsi-backend/internal/usecase/dashboard"
	"github.com/gin-gonic/gin"
)

type dashboardMetrics = dashboardUC.Metrics
type dashboardHotProduct = dashboardUC.HotProduct
type dashboardRecentDocument = dashboardUC.RecentDocument
type dashboardTrendPoint = dashboardUC.TrendPoint
type dashboardAlert = dashboardUC.Alert

func (c *Controllers) GetDashboardOverview(ctx *gin.Context) {
	overview, err := c.loadDashboardOverview(ctx.Request.Context())
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{
		"metrics":          overview.Metrics,
		"hot_products":     overview.HotProducts,
		"recent_documents": overview.RecentDocuments,
	})
}

func (c *Controllers) GetDashboardTrends(ctx *gin.Context) {
	days := parsePositiveInt(ctx.Query("days"), 14, 90)
	result, err := c.loadDashboardTrendsContext(ctx.Request.Context(), days)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": result})
}

func (c *Controllers) GetDashboardAlerts(ctx *gin.Context) {
	alerts, err := c.loadDashboardAlertsContext(ctx.Request.Context(), parsePositiveInt(ctx.Query("limit"), 12, 50))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": alerts})
}

func (c *Controllers) loadDashboardOverview(ctx context.Context) (*dashboardUC.Overview, error) {
	service, err := c.dashboardServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.Overview(ctx)
}

func (c *Controllers) loadDashboardMetrics() (*dashboardMetrics, error) {
	return c.loadDashboardMetricsContext(context.Background())
}

func (c *Controllers) loadDashboardMetricsContext(ctx context.Context) (*dashboardMetrics, error) {
	service, err := c.dashboardServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.Metrics(ctx)
}

func (c *Controllers) loadDashboardTrends(days int) ([]dashboardTrendPoint, error) {
	return c.loadDashboardTrendsContext(context.Background(), days)
}

func (c *Controllers) loadDashboardTrendsContext(ctx context.Context, days int) ([]dashboardTrendPoint, error) {
	service, err := c.dashboardServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.Trends(ctx, days)
}

func (c *Controllers) loadDashboardHotProducts() ([]dashboardHotProduct, error) {
	return c.loadDashboardHotProductsContext(context.Background())
}

func (c *Controllers) loadDashboardHotProductsContext(ctx context.Context) ([]dashboardHotProduct, error) {
	service, err := c.dashboardServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.HotProducts(ctx)
}

func (c *Controllers) loadDashboardRecentDocuments() ([]dashboardRecentDocument, error) {
	return c.loadDashboardRecentDocumentsContext(context.Background())
}

func (c *Controllers) loadDashboardRecentDocumentsContext(ctx context.Context) ([]dashboardRecentDocument, error) {
	service, err := c.dashboardServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.RecentDocuments(ctx)
}

func (c *Controllers) loadDashboardAlerts(limit int) ([]dashboardAlert, error) {
	return c.loadDashboardAlertsContext(context.Background(), limit)
}

func (c *Controllers) loadDashboardAlertsContext(ctx context.Context, limit int) ([]dashboardAlert, error) {
	service, err := c.dashboardServiceOrError()
	if err != nil {
		return nil, err
	}
	return service.Alerts(ctx, limit)
}

func (c *Controllers) dashboardServiceOrError() (dashboardUC.Contract, error) {
	if c.dashboardService == nil {
		return nil, errors.New("missing dashboard service")
	}
	return c.dashboardService, nil
}
