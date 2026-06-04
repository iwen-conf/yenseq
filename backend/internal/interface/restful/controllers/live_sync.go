package controllers

import (
	"net/http"
	"time"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"github.com/gin-gonic/gin"
)

const (
	scopeDashboard          = "dashboard"
	scopeInventory          = "inventory"
	scopeAudit              = "audit"
	scopeSettlement         = "settlement"
	scopePurchaseDocs       = "purchaseDocs"
	scopePurchaseReturnDocs = "purchaseReturnDocs"
	scopeSalesDocs          = "salesDocs"
	scopeSalesReturnDocs    = "salesReturnDocs"
	scopeCountDocs          = "countDocs"
	scopeAdjustDocs         = "adjustDocs"
	scopeMasterdata         = "masterdata"
	scopeTeam               = "team"
	scopeConsole            = "console"
)

func (c *Controllers) StreamLiveSync(ctx *gin.Context) {
	if c.liveSyncHub == nil {
		responses.InternalServerError(ctx, "LIVE_SYNC_UNAVAILABLE", "服务器内部错误")
		return
	}

	flusher, ok := ctx.Writer.(http.Flusher)
	if !ok {
		responses.InternalServerError(ctx, "STREAM_UNSUPPORTED", "服务器内部错误")
		return
	}

	ctx.Header("Content-Type", "text/event-stream")
	ctx.Header("Cache-Control", "no-cache, no-transform")
	ctx.Header("Connection", "keep-alive")
	ctx.Header("X-Accel-Buffering", "no")
	ctx.Status(http.StatusOK)

	_, _ = ctx.Writer.Write([]byte(": connected\n\n"))
	flusher.Flush()

	events, unsubscribe := c.liveSyncHub.Subscribe(ctx.Request.Context())
	defer unsubscribe()

	heartbeat := time.NewTicker(25 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-ctx.Request.Context().Done():
			return
		case event := <-events:
			ctx.SSEvent("sync", event)
			flusher.Flush()
		case <-heartbeat.C:
			ctx.SSEvent("ping", gin.H{"at": time.Now().UTC().UnixMilli()})
			flusher.Flush()
		}
	}
}

func (c *Controllers) publishLiveSync(scopes ...string) {
	if c == nil || c.liveSyncHub == nil {
		return
	}
	c.liveSyncHub.Publish(scopes...)
}

func buildDocumentSyncScopes(kind string, action string) []string {
	scopes := []string{scopeDashboard, scopeAudit}
	switch kind {
	case "purchase":
		scopes = append(scopes, scopePurchaseDocs)
	case "sales":
		scopes = append(scopes, scopeSalesDocs)
	case "count":
		scopes = append(scopes, scopeCountDocs)
	case "adjust":
		scopes = append(scopes, scopeAdjustDocs)
	}
	if action != "submit" {
		scopes = append(scopes, scopeInventory)
		if kind == "purchase" || kind == "sales" {
			scopes = append(scopes, scopeSettlement)
		}
	}
	return scopes
}

func buildReturnSyncScopes(kind string, action string) []string {
	scopes := []string{scopeDashboard, scopeAudit}
	switch kind {
	case "purchase":
		scopes = append(scopes, scopePurchaseReturnDocs)
	case "sales":
		scopes = append(scopes, scopeSalesReturnDocs)
	}
	if action != "submit" {
		scopes = append(scopes, scopeInventory, scopeSettlement)
	}
	return scopes
}

func buildConversationSyncScopes(docType string) []string {
	switch docType {
	case "purchase_inbound":
		return []string{scopePurchaseDocs, scopeDashboard, scopeAudit}
	case "purchase_return":
		return []string{scopePurchaseReturnDocs, scopeDashboard, scopeAudit}
	case "sales_outbound":
		return []string{scopeSalesDocs, scopeDashboard, scopeAudit}
	case "sales_return":
		return []string{scopeSalesReturnDocs, scopeDashboard, scopeAudit}
	case "stock_count":
		return []string{scopeCountDocs, scopeDashboard, scopeAudit}
	case "stock_adjust":
		return []string{scopeAdjustDocs, scopeDashboard, scopeAudit}
	default:
		return []string{scopeDashboard, scopeAudit}
	}
}
