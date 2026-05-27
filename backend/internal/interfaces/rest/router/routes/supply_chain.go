package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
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

	workflow := r.Group("/workflow")
	workflow.GET("/definitions", c.ListWorkflowDefinitions)
	workflow.GET("/tasks", c.ListMyWorkflowTasks)
	workflow.POST("/tasks/:id/approve", c.ApproveWorkflowTask)
	workflow.POST("/tasks/:id/reject", c.RejectWorkflowTask)
}
