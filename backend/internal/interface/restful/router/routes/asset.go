package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterAssetRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	assetCategories := r.Group("/asset-categories")
	assetCategories.GET("", c.ListAssetCategories)
	assetCategories.POST("", c.CreateAssetCategory)
	assetCategories.PATCH("/:id", c.UpdateAssetCategory)
	assetCategories.POST("/:id/reparent", c.ReparentAssetCategory)
	assetCategories.POST("/:id/inactivate", c.InactivateAssetCategory)

	assets := r.Group("/assets")
	assets.POST("", c.CreateAsset)
	assets.GET("", c.ListAssets)
	assets.GET("/by-code/:code", c.GetAssetByCode)
	assets.GET("/:id", c.GetAsset)
	assets.PATCH("/:id", c.UpdateAsset)

	claims := r.Group("/asset-claims")
	claims.POST("", c.CreateAssetClaim)
	claims.GET("", c.ListAssetClaims)
	claims.GET("/:id", c.GetAssetClaim)
	claims.POST("/:id/resubmit", c.ResubmitAssetClaim)
	claims.POST("/:id/return", c.ReturnAssetClaim)

	repairs := r.Group("/asset-repairs")
	repairs.POST("", c.CreateAssetRepair)
	repairs.GET("", c.ListAssetRepairs)
	repairs.GET("/:id", c.GetAssetRepair)
	repairs.POST("/:id/resubmit", c.ResubmitAssetRepair)
	repairs.POST("/:id/complete", c.CompleteAssetRepair)

	scraps := r.Group("/asset-scraps")
	scraps.POST("", c.CreateAssetScrap)
	scraps.GET("", c.ListAssetScraps)
	scraps.GET("/:id", c.GetAssetScrap)
	scraps.POST("/:id/resubmit", c.ResubmitAssetScrap)
}
