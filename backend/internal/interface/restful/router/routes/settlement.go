package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterSettlementRoutes(r *gin.RouterGroup, c *controllers.Controllers, db *gorm.DB) {
	reader := r.Group("")
	reader.Use(middlewares.RequireConsolePermission(db, shared.PermissionViewSettlement, "owner", "admin", "auditor"))
	reader.GET("/receivables", c.ListReceivables)
	reader.GET("/payables", c.ListPayables)
	reader.GET("/ledgers/:id", c.GetSettlementLedger)
	reader.GET("/transactions", c.ListSettlementTransactions)
	reader.GET("/attachments/:file_name", c.DownloadSettlementAttachment)
	reader.GET("/reconciliations/customers", c.ListCustomerReconciliation)
	reader.GET("/reconciliations/suppliers", c.ListSupplierReconciliation)

	exporter := r.Group("")
	exporter.Use(middlewares.RequireConsolePermission(db, shared.PermissionExportReports, "owner", "admin", "auditor"))
	exporter.GET("/reconciliations/customers/export", c.ExportCustomerReconciliation)
	exporter.GET("/reconciliations/suppliers/export", c.ExportSupplierReconciliation)

	writer := r.Group("")
	writer.Use(middlewares.RequireConsolePermission(db, shared.PermissionManageSettlement, "owner", "admin"))
	writer.POST("/attachments", c.UploadSettlementAttachment)
	writer.POST("/receivables/:id/receipts", c.RegisterReceipt)
	writer.POST("/payables/:id/payments", c.RegisterPayment)
}
