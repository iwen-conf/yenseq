package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterSupplyChainRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	orderRequests := r.Group("/order-requests")
	orderRequests.POST("", c.CreateOrderRequest)
	orderRequests.GET("", c.ListOrderRequests)
	orderRequests.GET("/:id", c.GetOrderRequest)
	orderRequests.POST("/:id/resubmit", c.ResubmitOrderRequest)

	storeTransfers := r.Group("/store-transfers")
	storeTransfers.POST("", c.CreateStoreTransfer)
	storeTransfers.GET("", c.ListStoreTransfers)
	storeTransfers.GET("/:id", c.GetStoreTransfer)
	storeTransfers.POST("/:id/resubmit", c.ResubmitStoreTransfer)

	stockDamages := r.Group("/stock-damages")
	stockDamages.POST("", c.CreateStockDamage)
	stockDamages.GET("", c.ListStockDamages)
	stockDamages.GET("/:id", c.GetStockDamage)
	stockDamages.POST("/:id/resubmit", c.ResubmitStockDamage)

	adHocPurchases := r.Group("/ad-hoc-purchases")
	adHocPurchases.POST("", c.CreateAdHocPurchase)
	adHocPurchases.GET("", c.ListAdHocPurchases)
	adHocPurchases.GET("/:id", c.GetAdHocPurchase)
	adHocPurchases.POST("/:id/resubmit", c.ResubmitAdHocPurchase)

	shipments := r.Group("/shipments")
	shipments.GET("", c.ListShipments)
	shipments.GET("/:id", c.GetShipment)
	shipments.POST("/:id/allocate", c.AllocateShipment)
	shipments.POST("/:id/ship", c.ShipShipment)
	shipments.POST("/:id/receive", c.ReceiveShipment)

	workflow := r.Group("/workflow")
	workflow.GET("/definitions", c.ListWorkflowDefinitions)
	workflow.GET("/instances/:bizType/:bizID", c.GetWorkflowInstance)
	workflow.GET("/instances/:bizType/:bizID/tasks", c.ListWorkflowInstanceTasks)
	workflow.GET("/tasks", c.ListMyWorkflowTasks)
	workflow.GET("/tasks/:id", c.GetMyWorkflowTask)
	workflow.POST("/tasks/:id/approve", c.ApproveWorkflowTask)
	workflow.POST("/tasks/:id/reject", c.RejectWorkflowTask)
}
