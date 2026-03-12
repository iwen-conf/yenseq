package controllers

import (
	"cloudpsi-backend/internal/interfaces/rest/dto/responses"
	piUC "cloudpsi-backend/internal/usecase/purchaseinbound"
	"github.com/gin-gonic/gin"
	"time"
)

func (c *Controllers) CreatePurchaseInbound(ctx *gin.Context) {
	type line struct {
		ProductName    string `json:"product_name"`
		Qty            int64  `json:"qty"`
		UnitPriceCents int64  `json:"unit_price_cents"`
	}
	type body struct {
		SupplierName string     `json:"supplier_name"`
		Remark       string     `json:"remark"`
		OccurredAt   *time.Time `json:"occurred_at"`
		Lines        []line     `json:"lines"`
	}

	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	if c.piService == nil {
		responses.InternalServerError(ctx, "PURCHASE_INBOUND_DISABLED", "服务未启用采购入库")
		return
	}

	lines := make([]piUC.LineParam, 0, len(b.Lines))
	for _, ln := range b.Lines {
		lines = append(lines, piUC.LineParam{
			ProductName:    ln.ProductName,
			Qty:            ln.Qty,
			UnitPriceCents: ln.UnitPriceCents,
		})
	}

	userID := ctx.GetString("user_id")
	res, err := c.piService.CreateCompleted(ctx, piUC.CreateCompletedParams{
		CreatedBy:    userID,
		SupplierName: b.SupplierName,
		Remark:       b.Remark,
		OccurredAt:   b.OccurredAt,
		Lines:        lines,
	})
	if err != nil {
		switch err.Error() {
		case "SUPPLIER_REQUIRED", "LINES_REQUIRED", "PRODUCT_REQUIRED", "INVALID_QTY", "INVALID_UNIT_PRICE":
			responses.BadRequest(ctx, err.Error(), "参数不合法")
		default:
			responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		}
		return
	}
	responses.SuccessCreated(ctx, res)
}

func (c *Controllers) ListPurchaseInbounds(ctx *gin.Context) {
	if c.repos.PurchaseInbounds == nil {
		responses.InternalServerError(ctx, "REPO_DISABLED", "服务未启用")
		return
	}
	items, err := c.repos.PurchaseInbounds.ListRecent(ctx, 50)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetPurchaseInbound(ctx *gin.Context) {
	if c.repos.PurchaseInbounds == nil {
		responses.InternalServerError(ctx, "REPO_DISABLED", "服务未启用")
		return
	}
	id := ctx.Param("id")
	doc, err := c.repos.PurchaseInbounds.GetByID(ctx, id)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if doc == nil {
		responses.NotFound(ctx, "NOT_FOUND", "单据不存在")
		return
	}
	responses.Success(ctx, doc)
}
