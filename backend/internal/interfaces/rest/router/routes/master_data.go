package routes

import (
	"cloudpsi-backend/internal/interfaces/rest/controllers"
	"cloudpsi-backend/internal/interfaces/rest/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterMasterDataRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	reader := r.Group("")
	reader.GET("/warehouses", c.ListWarehouses)
	reader.GET("/products", c.ListProducts)
	reader.GET("/products/:id", c.GetProduct)
	reader.GET("/products/import-template", c.DownloadProductImportTemplate)
	reader.GET("/suppliers", c.ListSuppliers)
	reader.GET("/suppliers/:id", c.GetSupplier)
	reader.GET("/suppliers/import-template", c.DownloadSupplierImportTemplate)
	reader.GET("/customers", c.ListCustomers)
	reader.GET("/customers/:id", c.GetCustomer)
	reader.GET("/customers/import-template", c.DownloadCustomerImportTemplate)

	writer := r.Group("")
	writer.Use(middlewares.RequireRoles("owner", "admin", "buyer", "seller"))
	writer.POST("/products", c.CreateProduct)
	writer.POST("/products/import", c.ImportProducts)
	writer.PATCH("/products/:id", c.UpdateProduct)
	writer.POST("/suppliers", c.CreateSupplier)
	writer.POST("/suppliers/import", c.ImportSuppliers)
	writer.PATCH("/suppliers/:id", c.UpdateSupplier)
	writer.POST("/customers", c.CreateCustomer)
	writer.POST("/customers/import", c.ImportCustomers)
	writer.PATCH("/customers/:id", c.UpdateCustomer)
}
