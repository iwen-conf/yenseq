package controllers

import (
	"strings"
	"time"

	"cloudpsi-backend/internal/interface/restful/dto/responses"
	assetService "cloudpsi-backend/internal/usecase/asset"
	"github.com/gin-gonic/gin"
)

func (c *Controllers) ListAssetCategories(ctx *gin.Context) {
	items, err := c.assetService.ListCategories(ctx)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) CreateAssetCategory(ctx *gin.Context) {
	type body struct {
		ParentID string `json:"parent_id"`
		Code     string `json:"code"`
		Name     string `json:"name"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := c.assetService.CreateCategory(ctx, actorScopeFromGin(ctx), assetService.CategoryParams{
		ParentID: b.ParentID,
		Code:     b.Code,
		Name:     b.Name,
	})
	if err != nil {
		handleAssetError(ctx, err)
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeAudit)
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) UpdateAssetCategory(ctx *gin.Context) {
	type body struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := c.assetService.UpdateCategory(ctx, actorScopeFromGin(ctx), ctx.Param("id"), assetService.CategoryParams{
		Code: b.Code,
		Name: b.Name,
	})
	if err != nil {
		handleAssetError(ctx, err)
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeAudit)
	responses.Success(ctx, item)
}

func (c *Controllers) ReparentAssetCategory(ctx *gin.Context) {
	type body struct {
		ParentID string `json:"parent_id"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := c.assetService.ReparentCategory(ctx, actorScopeFromGin(ctx), ctx.Param("id"), b.ParentID)
	if err != nil {
		handleAssetError(ctx, err)
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeAudit)
	responses.Success(ctx, item)
}

func (c *Controllers) InactivateAssetCategory(ctx *gin.Context) {
	item, err := c.assetService.InactivateCategory(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		handleAssetError(ctx, err)
		return
	}
	c.publishLiveSync(scopeMasterdata, scopeInventory, scopeDashboard, scopeAudit)
	responses.Success(ctx, item)
}

func (c *Controllers) CreateAsset(ctx *gin.Context) {
	type body struct {
		Code              string         `json:"code"`
		Name              string         `json:"name"`
		CategoryID        string         `json:"category_id"`
		StoreID           string         `json:"store_id"`
		OrgNodeID         string         `json:"org_node_id"`
		PurchaseDate      *time.Time     `json:"purchase_date"`
		PurchaseCostCents int64          `json:"purchase_cost_cents"`
		SupplierID        string         `json:"supplier_id"`
		WarrantyUntil     *time.Time     `json:"warranty_until"`
		SpecJSON          map[string]any `json:"spec_json"`
		Remark            string         `json:"remark"`
		PhotoAttachments  []string       `json:"photo_attachments"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := c.assetService.CreateAsset(ctx, actorScopeFromGin(ctx), assetService.AssetParams{
		Code:              b.Code,
		Name:              b.Name,
		CategoryID:        b.CategoryID,
		StoreID:           b.StoreID,
		OrgNodeID:         b.OrgNodeID,
		PurchaseDate:      b.PurchaseDate,
		PurchaseCostCents: b.PurchaseCostCents,
		SupplierID:        b.SupplierID,
		WarrantyUntil:     b.WarrantyUntil,
		SpecJSON:          b.SpecJSON,
		Remark:            b.Remark,
		PhotoAttachments:  b.PhotoAttachments,
	})
	if err != nil {
		handleAssetError(ctx, err)
		return
	}
	c.publishLiveSync(scopeInventory, scopeDashboard, scopeAudit)
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) ListAssets(ctx *gin.Context) {
	items, err := c.assetService.ListAssets(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.Query("status")), parsePositiveInt(ctx.Query("limit"), 100, 500))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetAsset(ctx *gin.Context) {
	item, err := c.assetService.GetAsset(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "资产不存在")
		return
	}
	responses.Success(ctx, item)
}

func (c *Controllers) GetAssetByCode(ctx *gin.Context) {
	item, err := c.assetService.GetAssetByCode(ctx, actorScopeFromGin(ctx), ctx.Param("code"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "资产不存在")
		return
	}
	responses.Success(ctx, item)
}

func (c *Controllers) UpdateAsset(ctx *gin.Context) {
	type body struct {
		Name              string         `json:"name"`
		CategoryID        string         `json:"category_id"`
		StoreID           string         `json:"store_id"`
		PurchaseDate      *time.Time     `json:"purchase_date"`
		PurchaseCostCents int64          `json:"purchase_cost_cents"`
		SupplierID        string         `json:"supplier_id"`
		WarrantyUntil     *time.Time     `json:"warranty_until"`
		SpecJSON          map[string]any `json:"spec_json"`
		Remark            string         `json:"remark"`
		PhotoAttachments  []string       `json:"photo_attachments"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := c.assetService.UpdateAsset(ctx, actorScopeFromGin(ctx), ctx.Param("id"), assetService.AssetUpdateParams{
		Name:              b.Name,
		CategoryID:        b.CategoryID,
		StoreID:           b.StoreID,
		PurchaseDate:      b.PurchaseDate,
		PurchaseCostCents: b.PurchaseCostCents,
		SupplierID:        b.SupplierID,
		WarrantyUntil:     b.WarrantyUntil,
		SpecJSON:          b.SpecJSON,
		Remark:            b.Remark,
		PhotoAttachments:  b.PhotoAttachments,
	})
	if err != nil {
		handleAssetError(ctx, err)
		return
	}
	c.publishLiveSync(scopeInventory, scopeDashboard, scopeAudit)
	responses.Success(ctx, item)
}

func (c *Controllers) CreateAssetClaim(ctx *gin.Context) {
	type body struct {
		AssetID             string     `json:"asset_id"`
		RequesterID         string     `json:"requester_id"`
		ExpectedReturnDate  *time.Time `json:"expected_return_date"`
		Purpose             string     `json:"purpose"`
		EvidenceAttachments []string   `json:"evidence_attachments"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := c.assetService.CreateClaim(ctx, actorScopeFromGin(ctx), assetService.ClaimParams{
		AssetID:             b.AssetID,
		RequesterID:         b.RequesterID,
		ExpectedReturnDate:  b.ExpectedReturnDate,
		Purpose:             b.Purpose,
		EvidenceAttachments: b.EvidenceAttachments,
	})
	if err != nil {
		handleAssetError(ctx, err)
		return
	}
	c.publishLiveSync(scopeInventory, scopeDashboard, scopeAudit)
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) ListAssetClaims(ctx *gin.Context) {
	items, err := c.assetService.ListClaims(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.Query("status")), parsePositiveInt(ctx.Query("limit"), 100, 500))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetAssetClaim(ctx *gin.Context) {
	item, err := c.assetService.GetClaim(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "申请单不存在")
		return
	}
	responses.Success(ctx, item)
}

func (c *Controllers) ResubmitAssetClaim(ctx *gin.Context) {
	item, err := c.assetService.ResubmitClaim(ctx, actorScopeFromGin(ctx), ctx.Param("id"), ctx.GetString("user_id"))
	if err != nil {
		handleAssetError(ctx, err)
		return
	}
	c.publishLiveSync(scopeInventory, scopeDashboard, scopeAudit)
	responses.Success(ctx, item)
}

func (c *Controllers) ReturnAssetClaim(ctx *gin.Context) {
	item, err := c.assetService.ReturnClaim(ctx, actorScopeFromGin(ctx), ctx.Param("id"), ctx.GetString("user_id"))
	if err != nil {
		handleAssetError(ctx, err)
		return
	}
	c.publishLiveSync(scopeInventory, scopeDashboard, scopeAudit)
	responses.Success(ctx, item)
}

func (c *Controllers) CreateAssetRepair(ctx *gin.Context) {
	type body struct {
		AssetID             string   `json:"asset_id"`
		RequesterID         string   `json:"requester_id"`
		Problem             string   `json:"problem"`
		Vendor              string   `json:"vendor"`
		EstimatedCostCents  int64    `json:"estimated_cost_cents"`
		EvidenceAttachments []string `json:"evidence_attachments"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := c.assetService.CreateRepair(ctx, actorScopeFromGin(ctx), assetService.RepairParams{
		AssetID:             b.AssetID,
		RequesterID:         b.RequesterID,
		Problem:             b.Problem,
		Vendor:              b.Vendor,
		EstimatedCostCents:  b.EstimatedCostCents,
		EvidenceAttachments: b.EvidenceAttachments,
	})
	if err != nil {
		handleAssetError(ctx, err)
		return
	}
	c.publishLiveSync(scopeInventory, scopeDashboard, scopeAudit)
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) ListAssetRepairs(ctx *gin.Context) {
	items, err := c.assetService.ListRepairs(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.Query("status")), parsePositiveInt(ctx.Query("limit"), 100, 500))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetAssetRepair(ctx *gin.Context) {
	item, err := c.assetService.GetRepair(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "维修单不存在")
		return
	}
	responses.Success(ctx, item)
}

func (c *Controllers) ResubmitAssetRepair(ctx *gin.Context) {
	item, err := c.assetService.ResubmitRepair(ctx, actorScopeFromGin(ctx), ctx.Param("id"), ctx.GetString("user_id"))
	if err != nil {
		handleAssetError(ctx, err)
		return
	}
	c.publishLiveSync(scopeInventory, scopeDashboard, scopeAudit)
	responses.Success(ctx, item)
}

func (c *Controllers) CompleteAssetRepair(ctx *gin.Context) {
	type body struct {
		ActualCostCents int64 `json:"actual_cost_cents"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := c.assetService.CompleteRepair(ctx, actorScopeFromGin(ctx), ctx.Param("id"), ctx.GetString("user_id"), b.ActualCostCents)
	if err != nil {
		handleAssetError(ctx, err)
		return
	}
	c.publishLiveSync(scopeInventory, scopeDashboard, scopeAudit)
	responses.Success(ctx, item)
}

func (c *Controllers) CreateAssetScrap(ctx *gin.Context) {
	type body struct {
		AssetID             string   `json:"asset_id"`
		RequesterID         string   `json:"requester_id"`
		Reason              string   `json:"reason"`
		ResidualValueCents  int64    `json:"residual_value_cents"`
		EvidenceAttachments []string `json:"evidence_attachments"`
	}
	var b body
	if err := ctx.ShouldBindJSON(&b); err != nil {
		responses.BadRequest(ctx, "INVALID_REQUEST_BODY", "请求体格式错误")
		return
	}
	item, err := c.assetService.CreateScrap(ctx, actorScopeFromGin(ctx), assetService.ScrapParams{
		AssetID:             b.AssetID,
		RequesterID:         b.RequesterID,
		Reason:              b.Reason,
		ResidualValueCents:  b.ResidualValueCents,
		EvidenceAttachments: b.EvidenceAttachments,
	})
	if err != nil {
		handleAssetError(ctx, err)
		return
	}
	c.publishLiveSync(scopeInventory, scopeDashboard, scopeAudit)
	responses.SuccessCreated(ctx, item)
}

func (c *Controllers) ListAssetScraps(ctx *gin.Context) {
	items, err := c.assetService.ListScraps(ctx, actorScopeFromGin(ctx), strings.TrimSpace(ctx.Query("status")), parsePositiveInt(ctx.Query("limit"), 100, 500))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, gin.H{"items": items})
}

func (c *Controllers) GetAssetScrap(ctx *gin.Context) {
	item, err := c.assetService.GetScrap(ctx, actorScopeFromGin(ctx), ctx.Param("id"))
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	if item == nil {
		responses.NotFound(ctx, "NOT_FOUND", "报废单不存在")
		return
	}
	responses.Success(ctx, item)
}

func (c *Controllers) ResubmitAssetScrap(ctx *gin.Context) {
	item, err := c.assetService.ResubmitScrap(ctx, actorScopeFromGin(ctx), ctx.Param("id"), ctx.GetString("user_id"))
	if err != nil {
		handleAssetError(ctx, err)
		return
	}
	c.publishLiveSync(scopeInventory, scopeDashboard, scopeAudit)
	responses.Success(ctx, item)
}

func handleAssetError(ctx *gin.Context, err error) {
	switch err.Error() {
	case "FORBIDDEN", "ROLE_REQUIRED":
		responses.Forbidden(ctx, err.Error(), "当前账号没有执行该操作的权限")
	case "NOT_FOUND", "CATEGORY_NOT_FOUND", "PARENT_CATEGORY_NOT_FOUND", "STORE_NOT_FOUND", "SUPPLIER_NOT_FOUND", "ORG_NODE_NOT_FOUND":
		responses.NotFound(ctx, err.Error(), "资源不存在")
	case "INVALID_REQUEST", "STORE_REQUIRED", "ORG_NODE_REQUIRED":
		responses.BadRequest(ctx, err.Error(), "参数不合法")
	case "ASSET_CATEGORY_CODE_EXISTS", "ASSET_CATEGORY_DEPTH_EXCEEDED", "ASSET_CATEGORY_CYCLE", "asset_category_in_use":
		responses.Conflict(ctx, err.Error(), "资产分类操作冲突")
	case "INVALID_STATUS", "asset_retired":
		responses.Conflict(ctx, err.Error(), "当前资产状态不允许执行该操作")
	default:
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
	}
}
