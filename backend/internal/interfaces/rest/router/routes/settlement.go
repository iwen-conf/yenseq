package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterSettlementRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	reader := r.Group("")
	reader.Use(middlewares.RequireRoles("owner", "admin", "auditor"))
	reader.GET("/receivables", c.ListReceivables)
	reader.GET("/payables", c.ListPayables)
	reader.GET("/ledgers/:id", c.GetSettlementLedger)
	reader.GET("/transactions", c.ListSettlementTransactions)
	reader.GET("/attachments/:file_name", c.DownloadSettlementAttachment)
	reader.GET("/reconciliations/customers", c.ListCustomerReconciliation)
	reader.GET("/reconciliations/customers/export", c.ExportCustomerReconciliation)
	reader.GET("/reconciliations/suppliers", c.ListSupplierReconciliation)
	reader.GET("/reconciliations/suppliers/export", c.ExportSupplierReconciliation)

	writer := r.Group("")
	writer.Use(middlewares.RequireRoles("owner", "admin"))
	writer.POST("/attachments", c.UploadSettlementAttachment)
	writer.POST("/receivables/:id/receipts", c.RegisterReceipt)
	writer.POST("/payables/:id/payments", c.RegisterPayment)
}
