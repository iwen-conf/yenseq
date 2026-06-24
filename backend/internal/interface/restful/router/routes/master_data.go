package routes

import (
	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/interface/restful/controllers"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/gin-gonic/gin"
)

func RegisterMasterDataRoutes(r *gin.RouterGroup, c *controllers.Controllers, q repositories.Querier) {
	reader := r.Group("")
	reader.GET("/warehouses", c.ListWarehouses)
	reader.GET("/stores", c.ListStores)
	reader.GET("/stores/:id", c.GetStore)
	reader.GET("/product-categories", c.ListProductCategories)
	reader.GET("/products", c.ListProducts)
	reader.GET("/products/:id", c.GetProduct)
	reader.GET("/products/import-template", c.DownloadProductImportTemplate)
	reader.GET("/suppliers", c.ListSuppliers)
	reader.GET("/suppliers/:id", c.GetSupplier)
	reader.GET("/suppliers/:id/products", c.ListSupplierProducts)
	reader.GET("/suppliers/:id/products/quote", c.GetSupplierProductQuote)
	reader.GET("/suppliers/import-template", c.DownloadSupplierImportTemplate)
	reader.GET("/customers", c.ListCustomers)
	reader.GET("/customers/:id", c.GetCustomer)
	reader.GET("/customers/import-template", c.DownloadCustomerImportTemplate)

	writer := r.Group("")
	writer.Use(middlewares.RequireConsolePermission(q, shared.PermissionManageMasterData, "owner", "admin", "buyer", "seller"))
	writer.POST("/warehouses", c.CreateWarehouse)
	writer.PATCH("/warehouses/:id", c.UpdateWarehouse)
	writer.DELETE("/warehouses/:id", c.DeleteWarehouse)
	writer.POST("/stores", c.CreateStore)
	writer.PATCH("/stores/:id", c.UpdateStore)
	writer.DELETE("/stores/:id", c.DeleteStore)
	writer.POST("/product-categories", c.CreateProductCategory)
	writer.PATCH("/product-categories/:id", c.UpdateProductCategory)
	writer.DELETE("/product-categories/:id", c.DeleteProductCategory)
	writer.POST("/product-categories/:id/peek-next", c.PeekNextProductCategorySKU)
	writer.POST("/products", c.CreateProduct)
	writer.POST("/products/import", c.ImportProducts)
	writer.PATCH("/products/:id", c.UpdateProduct)
	writer.DELETE("/products/:id", c.DeleteProduct)
	writer.POST("/suppliers", c.CreateSupplier)
	writer.POST("/suppliers/import", c.ImportSuppliers)
	writer.PATCH("/suppliers/:id", c.UpdateSupplier)
	writer.DELETE("/suppliers/:id", c.DeleteSupplier)
	writer.POST("/suppliers/:id/products", c.SaveSupplierProduct)
	writer.PATCH("/suppliers/:id/products/:productRelationID", c.SaveSupplierProduct)
	writer.DELETE("/suppliers/:id/products/:productRelationID", c.DeleteSupplierProduct)
	writer.POST("/customers", c.CreateCustomer)
	writer.POST("/customers/import", c.ImportCustomers)
	writer.PATCH("/customers/:id", c.UpdateCustomer)
	writer.DELETE("/customers/:id", c.DeleteCustomer)
}
