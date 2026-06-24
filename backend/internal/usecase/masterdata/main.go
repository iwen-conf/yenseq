package masterdata

import (
	"context"
	"strings"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/google/uuid"
)

type Service struct {
	products          repositories.Product
	productCategories repositories.ProductCategory
	suppliers         repositories.Supplier
	supplierProducts  repositories.SupplierProduct
	customers         repositories.Customer
}

func New(
	products repositories.Product,
	productCategories repositories.ProductCategory,
	suppliers repositories.Supplier,
	supplierProducts repositories.SupplierProduct,
	customers repositories.Customer,
) Contract {
	// 1. 返回“masterdata.New”的业务处理结果
	return &Service{
		products:          products,
		productCategories: productCategories,
		suppliers:         suppliers,
		supplierProducts:  supplierProducts,
		customers:         customers,
	}
}

func (s *Service) ListProducts(ctx context.Context, limit int, keyword string) ([]entities.Product, error) {
	// 1. 调用“s.products.List”生成并返回“masterdata.ListProducts”的业务处理结果
	return s.products.List(ctx, limit, strings.TrimSpace(keyword))
}

func (s *Service) GetProduct(ctx context.Context, id string) (*entities.Product, error) {
	// 1. 调用“s.products.GetByID”生成并返回“masterdata.GetProduct”的业务处理结果
	return s.products.GetByID(ctx, strings.TrimSpace(id))
}

func (s *Service) CreateProduct(ctx context.Context, params ProductParams) (*entities.Product, error) {
	// 1. 调用“s.buildProductEntity”获取或更新“masterdata.CreateProduct”的业务数据
	item, err := s.buildProductEntity(ctx, nil, params)
	// 2. 在“masterdata.CreateProduct”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“UTC”获取或更新“masterdata.CreateProduct”的业务数据
	now := time.Now().UTC()
	// 4. 调用“uuid.NewString”获取或更新“masterdata.CreateProduct”的业务数据
	item.ID = uuid.NewString()
	// 5. 在“masterdata.CreateProduct”中计算并保存业务中间结果
	item.CreatedAt = now
	// 6. 在“masterdata.CreateProduct”中计算并保存业务中间结果
	item.UpdatedAt = now
	// 7. 调用“s.products.Create”校验“masterdata.CreateProduct”的业务前置条件或分支条件
	if err := s.products.Create(ctx, item); err != nil {
		return nil, err
	}
	// 8. 返回“masterdata.CreateProduct”的业务处理结果
	return item, nil
}

func (s *Service) UpdateProduct(ctx context.Context, id string, params ProductParams) (*entities.Product, error) {
	// 1. 调用“s.products.GetByID”获取或更新“masterdata.UpdateProduct”的业务数据
	current, err := s.products.GetByID(ctx, strings.TrimSpace(id))
	// 2. 在“masterdata.UpdateProduct”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 在“masterdata.UpdateProduct”中校验业务分支条件
	if current == nil {
		return nil, nil
	}
	// 4. 调用“s.buildProductEntity”获取或更新“masterdata.UpdateProduct”的业务数据
	item, err := s.buildProductEntity(ctx, current, params)
	// 5. 在“masterdata.UpdateProduct”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 6. 调用“UTC”获取或更新“masterdata.UpdateProduct”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 7. 调用“s.products.Update”校验“masterdata.UpdateProduct”的业务前置条件或分支条件
	if err := s.products.Update(ctx, item); err != nil {
		return nil, err
	}
	// 8. 返回“masterdata.UpdateProduct”的业务处理结果
	return item, nil
}

func (s *Service) DeleteProduct(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	current, err := s.products.GetByID(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}
	usageCount, err := s.products.CountReferences(ctx, current.ID)
	if err != nil {
		return false, err
	}
	if usageCount > 0 {
		return false, fieldError("PRODUCT_IN_USE")
	}
	return s.products.Delete(ctx, current.ID)
}

func (s *Service) ListProductCategories(ctx context.Context) ([]entities.ProductCategory, error) {
	// 1. 调用“s.productCategories.List”生成并返回“masterdata.ListProductCategories”的业务处理结果
	return s.productCategories.List(ctx)
}

func (s *Service) CreateProductCategory(ctx context.Context, params ProductCategoryParams) (*entities.ProductCategory, error) {
	// 1. 调用“s.buildProductCategoryEntity”获取或更新“masterdata.CreateProductCategory”的业务数据
	item, err := s.buildProductCategoryEntity(ctx, nil, params)
	// 2. 在“masterdata.CreateProductCategory”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“UTC”获取或更新“masterdata.CreateProductCategory”的业务数据
	now := time.Now().UTC()
	// 4. 调用“uuid.NewString”获取或更新“masterdata.CreateProductCategory”的业务数据
	item.ID = uuid.NewString()
	// 5. 在“masterdata.CreateProductCategory”中计算并保存业务中间结果
	item.CreatedAt = now
	// 6. 在“masterdata.CreateProductCategory”中计算并保存业务中间结果
	item.UpdatedAt = now
	// 7. 调用“s.productCategories.Create”校验“masterdata.CreateProductCategory”的业务前置条件或分支条件
	if err := s.productCategories.Create(ctx, item); err != nil {
		return nil, err
	}
	// 8. 返回“masterdata.CreateProductCategory”的业务处理结果
	return item, nil
}

func (s *Service) UpdateProductCategory(ctx context.Context, id string, params ProductCategoryParams) (*entities.ProductCategory, error) {
	// 1. 调用“s.productCategories.GetByID”获取或更新“masterdata.UpdateProductCategory”的业务数据
	current, err := s.productCategories.GetByID(ctx, strings.TrimSpace(id))
	// 2. 在“masterdata.UpdateProductCategory”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 在“masterdata.UpdateProductCategory”中校验业务分支条件
	if current == nil {
		return nil, nil
	}
	// 4. 调用“s.buildProductCategoryEntity”获取或更新“masterdata.UpdateProductCategory”的业务数据
	item, err := s.buildProductCategoryEntity(ctx, current, params)
	// 5. 在“masterdata.UpdateProductCategory”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 6. 调用“UTC”获取或更新“masterdata.UpdateProductCategory”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 7. 调用“s.productCategories.Update”校验“masterdata.UpdateProductCategory”的业务前置条件或分支条件
	if err := s.productCategories.Update(ctx, item); err != nil {
		return nil, err
	}
	// 8. 返回“masterdata.UpdateProductCategory”的业务处理结果
	return item, nil
}

func (s *Service) DeleteProductCategory(ctx context.Context, id string) (bool, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“masterdata.DeleteProductCategory”的业务数据
	id = strings.TrimSpace(id)
	// 2. 调用“s.productCategories.GetByID”获取或更新“masterdata.DeleteProductCategory”的业务数据
	current, err := s.productCategories.GetByID(ctx, id)
	// 3. 在“masterdata.DeleteProductCategory”中校验业务分支条件
	if err != nil {
		return false, err
	}
	// 4. 在“masterdata.DeleteProductCategory”中校验业务分支条件
	if current == nil {
		return false, nil
	}
	// 5. 调用“s.productCategories.ListChildren”获取或更新“masterdata.DeleteProductCategory”的业务数据
	children, err := s.productCategories.ListChildren(ctx, &current.ID)
	// 6. 在“masterdata.DeleteProductCategory”中校验业务分支条件
	if err != nil {
		return false, err
	}
	// 7. 调用“len”校验“masterdata.DeleteProductCategory”的业务前置条件或分支条件
	if len(children) > 0 {
		return false, fieldError("CATEGORY_HAS_CHILDREN")
	}
	// 8. 调用“s.products.CountByCategoryID”获取或更新“masterdata.DeleteProductCategory”的业务数据
	usageCount, err := s.products.CountByCategoryID(ctx, current.ID)
	// 9. 在“masterdata.DeleteProductCategory”中校验业务分支条件
	if err != nil {
		return false, err
	}
	// 10. 调用“fieldError”校验“masterdata.DeleteProductCategory”的业务前置条件或分支条件
	if usageCount > 0 {
		return false, fieldError("PRODUCT_CATEGORY_IN_USE")
	}
	// 11. 调用“s.productCategories.Delete”校验“masterdata.DeleteProductCategory”的业务前置条件或分支条件
	if err := s.productCategories.Delete(ctx, current.ID); err != nil {
		return false, err
	}
	// 12. 返回“masterdata.DeleteProductCategory”的业务处理结果
	return true, nil
}

func (s *Service) PeekNextProductCategorySKU(ctx context.Context, id string) (string, error) {
	// 1. 调用“s.productCategories.PeekNextSKU”生成并返回“masterdata.PeekNextProductCategorySKU”的业务处理结果
	return s.productCategories.PeekNextSKU(ctx, strings.TrimSpace(id))
}

func (s *Service) ListSuppliers(ctx context.Context, limit int, keyword string) ([]entities.Supplier, error) {
	// 1. 调用“s.suppliers.List”生成并返回“masterdata.ListSuppliers”的业务处理结果
	return s.suppliers.List(ctx, limit, strings.TrimSpace(keyword))
}

func (s *Service) GetSupplier(ctx context.Context, id string) (*entities.Supplier, error) {
	// 1. 调用“s.suppliers.GetByID”生成并返回“masterdata.GetSupplier”的业务处理结果
	return s.suppliers.GetByID(ctx, strings.TrimSpace(id))
}

func (s *Service) CreateSupplier(ctx context.Context, params PartyParams) (*entities.Supplier, error) {
	// 1. 调用“buildSupplierEntity”获取或更新“masterdata.CreateSupplier”的业务数据
	item, err := buildSupplierEntity(nil, params)
	// 2. 在“masterdata.CreateSupplier”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“UTC”获取或更新“masterdata.CreateSupplier”的业务数据
	now := time.Now().UTC()
	// 4. 调用“uuid.NewString”获取或更新“masterdata.CreateSupplier”的业务数据
	item.ID = uuid.NewString()
	// 5. 在“masterdata.CreateSupplier”中计算并保存业务中间结果
	item.CreatedAt = now
	// 6. 在“masterdata.CreateSupplier”中计算并保存业务中间结果
	item.UpdatedAt = now
	// 7. 调用“s.suppliers.Create”校验“masterdata.CreateSupplier”的业务前置条件或分支条件
	if err := s.suppliers.Create(ctx, item); err != nil {
		return nil, err
	}
	// 8. 返回“masterdata.CreateSupplier”的业务处理结果
	return item, nil
}

func (s *Service) UpdateSupplier(ctx context.Context, id string, params PartyParams) (*entities.Supplier, error) {
	// 1. 调用“s.suppliers.GetByID”获取或更新“masterdata.UpdateSupplier”的业务数据
	current, err := s.suppliers.GetByID(ctx, strings.TrimSpace(id))
	// 2. 在“masterdata.UpdateSupplier”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 在“masterdata.UpdateSupplier”中校验业务分支条件
	if current == nil {
		return nil, nil
	}
	// 4. 调用“buildSupplierEntity”获取或更新“masterdata.UpdateSupplier”的业务数据
	item, err := buildSupplierEntity(current, params)
	// 5. 在“masterdata.UpdateSupplier”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 6. 调用“UTC”获取或更新“masterdata.UpdateSupplier”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 7. 调用“s.suppliers.Update”校验“masterdata.UpdateSupplier”的业务前置条件或分支条件
	if err := s.suppliers.Update(ctx, item); err != nil {
		return nil, err
	}
	// 8. 返回“masterdata.UpdateSupplier”的业务处理结果
	return item, nil
}

func (s *Service) DeleteSupplier(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	current, err := s.suppliers.GetByID(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}
	usageCount, err := s.suppliers.CountReferences(ctx, current.ID)
	if err != nil {
		return false, err
	}
	if usageCount > 0 {
		return false, fieldError("SUPPLIER_IN_USE")
	}
	return s.suppliers.Delete(ctx, current.ID)
}

func (s *Service) ListSupplierProducts(ctx context.Context, supplierID string, limit int) ([]entities.SupplierProduct, error) {
	// 1. 调用“s.supplierProducts.ListBySupplier”生成并返回“masterdata.ListSupplierProducts”的业务处理结果
	return s.supplierProducts.ListBySupplier(ctx, strings.TrimSpace(supplierID), limit)
}

func (s *Service) SaveSupplierProduct(ctx context.Context, supplierID string, params SupplierProductParams) (*entities.SupplierProduct, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“masterdata.SaveSupplierProduct”的业务数据
	supplierID = strings.TrimSpace(supplierID)
	// 2. 调用“s.suppliers.GetByID”获取或更新“masterdata.SaveSupplierProduct”的业务数据
	supplier, err := s.suppliers.GetByID(ctx, supplierID)
	// 3. 在“masterdata.SaveSupplierProduct”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“fieldError”校验“masterdata.SaveSupplierProduct”的业务前置条件或分支条件
	if supplier == nil {
		return nil, fieldError("SUPPLIER_NOT_FOUND")
	}
	// 5. 调用“s.resolveSupplierProductProduct”获取或更新“masterdata.SaveSupplierProduct”的业务数据
	product, err := s.resolveSupplierProductProduct(ctx, params)
	// 6. 在“masterdata.SaveSupplierProduct”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 调用“s.resolveSupplierProductCurrent”获取或更新“masterdata.SaveSupplierProduct”的业务数据
	current, err := s.resolveSupplierProductCurrent(ctx, supplierID, params.ID, product.ID)
	// 8. 在“masterdata.SaveSupplierProduct”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 9. 调用“buildSupplierProductEntity”获取或更新“masterdata.SaveSupplierProduct”的业务数据
	item, err := buildSupplierProductEntity(current, supplier, product, params)
	// 10. 在“masterdata.SaveSupplierProduct”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 11. 调用“UTC”获取或更新“masterdata.SaveSupplierProduct”的业务数据
	now := time.Now().UTC()
	// 12. 调用“uuid.NewString”校验“masterdata.SaveSupplierProduct”的业务前置条件或分支条件
	if item.ID == "" {
		item.ID = uuid.NewString()
		item.CreatedAt = now
	}
	// 13. 在“masterdata.SaveSupplierProduct”中计算并保存业务中间结果
	item.UpdatedAt = now
	// 14. 调用“s.supplierProducts.ClearPrimaryForProduct”校验“masterdata.SaveSupplierProduct”的业务前置条件或分支条件
	if item.IsPrimary {
		if err := s.supplierProducts.ClearPrimaryForProduct(ctx, item.ProductID, item.ID); err != nil {
			return nil, err
		}
	}
	// 15. 调用“s.supplierProducts.Create”校验“masterdata.SaveSupplierProduct”的业务前置条件或分支条件
	if current == nil {
		if err := s.supplierProducts.Create(ctx, item); err != nil {
			return nil, err
		}
		return item, nil
	}
	// 16. 调用“s.supplierProducts.Update”校验“masterdata.SaveSupplierProduct”的业务前置条件或分支条件
	if err := s.supplierProducts.Update(ctx, item); err != nil {
		return nil, err
	}
	// 17. 返回“masterdata.SaveSupplierProduct”的业务处理结果
	return item, nil
}

func (s *Service) DeleteSupplierProduct(ctx context.Context, supplierID, id string) (bool, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“masterdata.DeleteSupplierProduct”的业务数据
	supplierID = strings.TrimSpace(supplierID)
	// 2. 调用“strings.TrimSpace”获取或更新“masterdata.DeleteSupplierProduct”的业务数据
	id = strings.TrimSpace(id)
	// 3. 在“masterdata.DeleteSupplierProduct”中校验业务分支条件
	if supplierID == "" || id == "" {
		return false, nil
	}
	// 4. 调用“s.supplierProducts.GetByID”获取或更新“masterdata.DeleteSupplierProduct”的业务数据
	current, err := s.supplierProducts.GetByID(ctx, id)
	// 5. 在“masterdata.DeleteSupplierProduct”中校验业务分支条件
	if err != nil {
		return false, err
	}
	// 6. 在“masterdata.DeleteSupplierProduct”中校验业务分支条件
	if current == nil {
		return false, nil
	}
	// 7. 调用“fieldError”校验“masterdata.DeleteSupplierProduct”的业务前置条件或分支条件
	if current.SupplierID != supplierID {
		return false, fieldError("SUPPLIER_PRODUCT_NOT_FOUND")
	}
	// 8. 调用“s.supplierProducts.Delete”生成并返回“masterdata.DeleteSupplierProduct”的业务处理结果
	return s.supplierProducts.Delete(ctx, id)
}

func (s *Service) FindEffectiveSupplierProduct(ctx context.Context, supplierID, productID string, at time.Time) (*entities.SupplierProduct, error) {
	// 1. 调用“s.supplierProducts.FindEffective”生成并返回“masterdata.FindEffectiveSupplierProduct”的业务处理结果
	return s.supplierProducts.FindEffective(ctx, strings.TrimSpace(supplierID), strings.TrimSpace(productID), at)
}

func (s *Service) ListCustomers(ctx context.Context, limit int, keyword string) ([]entities.Customer, error) {
	// 1. 调用“s.customers.List”生成并返回“masterdata.ListCustomers”的业务处理结果
	return s.customers.List(ctx, limit, strings.TrimSpace(keyword))
}

func (s *Service) GetCustomer(ctx context.Context, id string) (*entities.Customer, error) {
	// 1. 调用“s.customers.GetByID”生成并返回“masterdata.GetCustomer”的业务处理结果
	return s.customers.GetByID(ctx, strings.TrimSpace(id))
}

func (s *Service) CreateCustomer(ctx context.Context, params PartyParams) (*entities.Customer, error) {
	// 1. 调用“buildCustomerEntity”获取或更新“masterdata.CreateCustomer”的业务数据
	item, err := buildCustomerEntity(nil, params)
	// 2. 在“masterdata.CreateCustomer”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“UTC”获取或更新“masterdata.CreateCustomer”的业务数据
	now := time.Now().UTC()
	// 4. 调用“uuid.NewString”获取或更新“masterdata.CreateCustomer”的业务数据
	item.ID = uuid.NewString()
	// 5. 在“masterdata.CreateCustomer”中计算并保存业务中间结果
	item.CreatedAt = now
	// 6. 在“masterdata.CreateCustomer”中计算并保存业务中间结果
	item.UpdatedAt = now
	// 7. 调用“s.customers.Create”校验“masterdata.CreateCustomer”的业务前置条件或分支条件
	if err := s.customers.Create(ctx, item); err != nil {
		return nil, err
	}
	// 8. 返回“masterdata.CreateCustomer”的业务处理结果
	return item, nil
}

func (s *Service) UpdateCustomer(ctx context.Context, id string, params PartyParams) (*entities.Customer, error) {
	// 1. 调用“s.customers.GetByID”获取或更新“masterdata.UpdateCustomer”的业务数据
	current, err := s.customers.GetByID(ctx, strings.TrimSpace(id))
	// 2. 在“masterdata.UpdateCustomer”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 在“masterdata.UpdateCustomer”中校验业务分支条件
	if current == nil {
		return nil, nil
	}
	// 4. 调用“buildCustomerEntity”获取或更新“masterdata.UpdateCustomer”的业务数据
	item, err := buildCustomerEntity(current, params)
	// 5. 在“masterdata.UpdateCustomer”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 6. 调用“UTC”获取或更新“masterdata.UpdateCustomer”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 7. 调用“s.customers.Update”校验“masterdata.UpdateCustomer”的业务前置条件或分支条件
	if err := s.customers.Update(ctx, item); err != nil {
		return nil, err
	}
	// 8. 返回“masterdata.UpdateCustomer”的业务处理结果
	return item, nil
}

func (s *Service) DeleteCustomer(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	current, err := s.customers.GetByID(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}
	usageCount, err := s.customers.CountReferences(ctx, current.ID)
	if err != nil {
		return false, err
	}
	if usageCount > 0 {
		return false, fieldError("CUSTOMER_IN_USE")
	}
	return s.customers.Delete(ctx, current.ID)
}

func (s *Service) ImportProducts(ctx context.Context, rows []ProductImportRow) (*ImportSummary, error) {
	// 1. 调用“UTC”获取或更新“masterdata.ImportProducts”的业务数据
	now := time.Now().UTC()
	// 2. 调用“newImportSummary”获取或更新“masterdata.ImportProducts”的业务数据
	summary := newImportSummary(len(rows))
	// 3. 调用“appendImportSkipped”遍历并处理“masterdata.ImportProducts”的业务数据
	for _, row := range rows {
		if row.Empty {
			appendImportSkipped(summary, row.RowNo, row.Cells)
			continue
		}
		if strings.TrimSpace(row.ParseError) != "" {
			appendImportFailure(summary, row.RowNo, row.Name, row.ParseError, row.Cells)
			continue
		}
		current, matchedBy, err := s.findProductForImport(ctx, row.Params)
		if err != nil {
			return nil, err
		}
		item, err := s.buildProductEntity(ctx, current, row.Params)
		if err != nil {
			appendImportFailure(summary, row.RowNo, row.Params.Name, err.Error(), row.Cells)
			continue
		}
		if current == nil {
			item.ID = uuid.NewString()
			item.CreatedAt = now
			item.UpdatedAt = now
			if err := s.products.Create(ctx, item); err != nil {
				if isUniqueConstraintText(err) {
					appendImportFailure(summary, row.RowNo, row.Params.Name, "名称或编码冲突", row.Cells)
					continue
				}
				return nil, err
			}
			summary.CreatedCount++
			summary.Items = append(summary.Items, ImportResultItem{RowNo: row.RowNo, Action: "CREATED", Name: row.Params.Name, Message: "新增成功", Cells: cloneImportCells(row.Cells)})
			continue
		}
		item.UpdatedAt = now
		if err := s.products.Update(ctx, item); err != nil {
			if isUniqueConstraintText(err) {
				appendImportFailure(summary, row.RowNo, row.Params.Name, "名称或编码冲突", row.Cells)
				continue
			}
			return nil, err
		}
		summary.UpdatedCount++
		summary.Items = append(summary.Items, ImportResultItem{RowNo: row.RowNo, Action: "UPDATED", Name: row.Params.Name, Message: updateMessageBy(matchedBy), Cells: cloneImportCells(row.Cells)})
	}
	// 4. 返回“masterdata.ImportProducts”的业务处理结果
	return summary, nil
}

func (s *Service) ImportSuppliers(ctx context.Context, rows []PartyImportRow) (*ImportSummary, error) {
	// 1. 调用“UTC”获取或更新“masterdata.ImportSuppliers”的业务数据
	now := time.Now().UTC()
	// 2. 调用“newImportSummary”获取或更新“masterdata.ImportSuppliers”的业务数据
	summary := newImportSummary(len(rows))
	// 3. 调用“appendImportSkipped”遍历并处理“masterdata.ImportSuppliers”的业务数据
	for _, row := range rows {
		if row.Empty {
			appendImportSkipped(summary, row.RowNo, row.Cells)
			continue
		}
		if strings.TrimSpace(row.ParseError) != "" {
			appendImportFailure(summary, row.RowNo, row.Name, row.ParseError, row.Cells)
			continue
		}
		current, err := s.suppliers.GetByName(ctx, strings.TrimSpace(row.Params.Name))
		if err != nil {
			return nil, err
		}
		item, err := buildSupplierEntity(current, row.Params)
		if err != nil {
			appendImportFailure(summary, row.RowNo, row.Params.Name, err.Error(), row.Cells)
			continue
		}
		if current == nil {
			item.ID = uuid.NewString()
			item.CreatedAt = now
			item.UpdatedAt = now
			if err := s.suppliers.Create(ctx, item); err != nil {
				if isUniqueConstraintText(err) {
					appendImportFailure(summary, row.RowNo, row.Params.Name, "名称冲突", row.Cells)
					continue
				}
				return nil, err
			}
			summary.CreatedCount++
			summary.Items = append(summary.Items, ImportResultItem{RowNo: row.RowNo, Action: "CREATED", Name: row.Params.Name, Message: "新增成功", Cells: cloneImportCells(row.Cells)})
			continue
		}
		item.UpdatedAt = now
		if err := s.suppliers.Update(ctx, item); err != nil {
			if isUniqueConstraintText(err) {
				appendImportFailure(summary, row.RowNo, row.Params.Name, "名称冲突", row.Cells)
				continue
			}
			return nil, err
		}
		summary.UpdatedCount++
		summary.Items = append(summary.Items, ImportResultItem{RowNo: row.RowNo, Action: "UPDATED", Name: row.Params.Name, Message: "按名称更新", Cells: cloneImportCells(row.Cells)})
	}
	// 4. 返回“masterdata.ImportSuppliers”的业务处理结果
	return summary, nil
}

func (s *Service) ImportCustomers(ctx context.Context, rows []PartyImportRow) (*ImportSummary, error) {
	// 1. 调用“UTC”获取或更新“masterdata.ImportCustomers”的业务数据
	now := time.Now().UTC()
	// 2. 调用“newImportSummary”获取或更新“masterdata.ImportCustomers”的业务数据
	summary := newImportSummary(len(rows))
	// 3. 调用“appendImportSkipped”遍历并处理“masterdata.ImportCustomers”的业务数据
	for _, row := range rows {
		if row.Empty {
			appendImportSkipped(summary, row.RowNo, row.Cells)
			continue
		}
		if strings.TrimSpace(row.ParseError) != "" {
			appendImportFailure(summary, row.RowNo, row.Name, row.ParseError, row.Cells)
			continue
		}
		current, err := s.customers.GetByName(ctx, strings.TrimSpace(row.Params.Name))
		if err != nil {
			return nil, err
		}
		item, err := buildCustomerEntity(current, row.Params)
		if err != nil {
			appendImportFailure(summary, row.RowNo, row.Params.Name, err.Error(), row.Cells)
			continue
		}
		if current == nil {
			item.ID = uuid.NewString()
			item.CreatedAt = now
			item.UpdatedAt = now
			if err := s.customers.Create(ctx, item); err != nil {
				if isUniqueConstraintText(err) {
					appendImportFailure(summary, row.RowNo, row.Params.Name, "名称冲突", row.Cells)
					continue
				}
				return nil, err
			}
			summary.CreatedCount++
			summary.Items = append(summary.Items, ImportResultItem{RowNo: row.RowNo, Action: "CREATED", Name: row.Params.Name, Message: "新增成功", Cells: cloneImportCells(row.Cells)})
			continue
		}
		item.UpdatedAt = now
		if err := s.customers.Update(ctx, item); err != nil {
			if isUniqueConstraintText(err) {
				appendImportFailure(summary, row.RowNo, row.Params.Name, "名称冲突", row.Cells)
				continue
			}
			return nil, err
		}
		summary.UpdatedCount++
		summary.Items = append(summary.Items, ImportResultItem{RowNo: row.RowNo, Action: "UPDATED", Name: row.Params.Name, Message: "按名称更新", Cells: cloneImportCells(row.Cells)})
	}
	// 4. 返回“masterdata.ImportCustomers”的业务处理结果
	return summary, nil
}

func (s *Service) buildProductEntity(ctx context.Context, current *entities.Product, params ProductParams) (*entities.Product, error) {
	// 1. 调用“strings.TrimSpace”校验“masterdata.buildProductEntity”的业务前置条件或分支条件
	if strings.TrimSpace(params.Name) == "" {
		return nil, fieldError("NAME_REQUIRED")
	}
	// 2. 调用“fieldError”校验“masterdata.buildProductEntity”的业务前置条件或分支条件
	if params.DefaultPurchasePriceCents < 0 || params.DefaultSalePriceCents < 0 || params.LowStockThreshold < 0 {
		return nil, fieldError("INVALID_AMOUNT")
	}
	// 3. 调用“fieldError”校验“masterdata.buildProductEntity”的业务前置条件或分支条件
	if params.DefaultTaxRateBps < 0 || params.DefaultTaxRateBps > 10000 {
		return nil, fieldError("INVALID_TAX_RATE")
	}
	// 4. 在“masterdata.buildProductEntity”中计算并保存业务中间结果
	item := &entities.Product{}
	// 5. 在“masterdata.buildProductEntity”中校验业务分支条件
	if current != nil {
		*item = *current
	}

	// 6. 在“masterdata.buildProductEntity”中声明业务处理所需数据
	var categoryID *string
	// 7. 调用“strings.TrimSpace”获取或更新“masterdata.buildProductEntity”的业务数据
	categoryName := strings.TrimSpace(params.CategoryName)
	// 8. 调用“strings.TrimSpace”校验“masterdata.buildProductEntity”的业务前置条件或分支条件
	if rawCategoryID := strings.TrimSpace(params.CategoryID); rawCategoryID != "" {
		category, err := s.productCategories.GetByID(ctx, rawCategoryID)
		if err != nil {
			return nil, err
		}
		if category == nil {
			return nil, fieldError("CATEGORY_NOT_FOUND")
		}
		categoryID = &category.ID
		categoryName = category.Name
	}

	// 9. 调用“strings.TrimSpace”获取或更新“masterdata.buildProductEntity”的业务数据
	item.Name = strings.TrimSpace(params.Name)
	// 10. 调用“strings.TrimSpace”获取或更新“masterdata.buildProductEntity”的业务数据
	item.SKUCode = strings.TrimSpace(params.SKUCode)
	// 11. 调用“strings.TrimSpace”获取或更新“masterdata.buildProductEntity”的业务数据
	item.Barcode = strings.TrimSpace(params.Barcode)
	// 12. 在“masterdata.buildProductEntity”中计算并保存业务中间结果
	item.CategoryID = categoryID
	// 13. 在“masterdata.buildProductEntity”中计算并保存业务中间结果
	item.CategoryName = categoryName
	// 14. 调用“strings.TrimSpace”获取或更新“masterdata.buildProductEntity”的业务数据
	item.UnitName = strings.TrimSpace(params.UnitName)
	// 15. 在“masterdata.buildProductEntity”中计算并保存业务中间结果
	item.DefaultPurchasePriceCents = params.DefaultPurchasePriceCents
	// 16. 在“masterdata.buildProductEntity”中计算并保存业务中间结果
	item.DefaultSalePriceCents = params.DefaultSalePriceCents
	// 17. 在“masterdata.buildProductEntity”中计算并保存业务中间结果
	item.DefaultTaxRateBps = params.DefaultTaxRateBps
	// 18. 在“masterdata.buildProductEntity”中计算并保存业务中间结果
	item.LowStockThreshold = params.LowStockThreshold
	// 19. 调用“normalizeTaxMode”获取或更新“masterdata.buildProductEntity”的业务数据
	item.TaxMode = normalizeTaxMode(params.TaxMode)
	// 20. 调用“normalizeStatus”获取或更新“masterdata.buildProductEntity”的业务数据
	item.Status = normalizeStatus(params.Status)
	// 21. 返回“masterdata.buildProductEntity”的业务处理结果
	return item, nil
}

func (s *Service) buildProductCategoryEntity(ctx context.Context, current *entities.ProductCategory, params ProductCategoryParams) (*entities.ProductCategory, error) {
	// 1. 调用“strings.TrimSpace”校验“masterdata.buildProductCategoryEntity”的业务前置条件或分支条件
	if strings.TrimSpace(params.Name) == "" {
		return nil, fieldError("NAME_REQUIRED")
	}

	// 2. 在“masterdata.buildProductCategoryEntity”中计算并保存业务中间结果
	item := &entities.ProductCategory{}
	// 3. 在“masterdata.buildProductCategoryEntity”中校验业务分支条件
	if current != nil {
		*item = *current
	}

	// 4. 在“masterdata.buildProductCategoryEntity”中声明业务处理所需数据
	var parent *entities.ProductCategory
	// 5. 在“masterdata.buildProductCategoryEntity”中声明业务处理所需数据
	var parentID *string
	// 6. 调用“strings.TrimSpace”获取或更新“masterdata.buildProductCategoryEntity”的业务数据
	rawParentID := strings.TrimSpace(params.ParentID)
	// 7. 调用“s.productCategories.GetByID”校验“masterdata.buildProductCategoryEntity”的业务前置条件或分支条件
	if rawParentID != "" {
		found, err := s.productCategories.GetByID(ctx, rawParentID)
		if err != nil {
			return nil, err
		}
		if found == nil {
			return nil, fieldError("PARENT_CATEGORY_NOT_FOUND")
		}
		parent = found
		parentID = &found.ID
	}

	// 8. 调用“strings.TrimSpace”获取或更新“masterdata.buildProductCategoryEntity”的业务数据
	code := strings.TrimSpace(strings.ToUpper(params.Code))
	// 9. 调用“slugifyCategoryCode”校验“masterdata.buildProductCategoryEntity”的业务前置条件或分支条件
	if code == "" {
		code = slugifyCategoryCode(params.Name)
	}
	// 10. 调用“strings.TrimSpace”获取或更新“masterdata.buildProductCategoryEntity”的业务数据
	codingPrefix := strings.TrimSpace(strings.ToUpper(params.CodingPrefix))
	// 11. 在“masterdata.buildProductCategoryEntity”中校验业务分支条件
	if codingPrefix == "" {
		codingPrefix = code
	}
	// 12. 在“masterdata.buildProductCategoryEntity”中计算并保存业务中间结果
	padding := params.SKUPadding
	// 13. 在“masterdata.buildProductCategoryEntity”中校验业务分支条件
	if padding <= 0 {
		padding = 4
	}
	// 14. 调用“strings.TrimSpace”获取或更新“masterdata.buildProductCategoryEntity”的业务数据
	separator := strings.TrimSpace(params.SKUSeparator)
	// 15. 在“masterdata.buildProductCategoryEntity”中校验业务分支条件
	if separator == "" {
		separator = "-"
	}

	// 16. 在“masterdata.buildProductCategoryEntity”中计算并保存业务中间结果
	item.ParentID = parentID
	// 17. 在“masterdata.buildProductCategoryEntity”中计算并保存业务中间结果
	item.Code = code
	// 18. 调用“strings.TrimSpace”获取或更新“masterdata.buildProductCategoryEntity”的业务数据
	item.Name = strings.TrimSpace(params.Name)
	// 19. 在“masterdata.buildProductCategoryEntity”中计算并保存业务中间结果
	item.CodingPrefix = codingPrefix
	// 20. 在“masterdata.buildProductCategoryEntity”中计算并保存业务中间结果
	item.SKUPadding = padding
	// 21. 在“masterdata.buildProductCategoryEntity”中计算并保存业务中间结果
	item.SKUSeparator = separator
	// 22. 调用“normalizeStatus”获取或更新“masterdata.buildProductCategoryEntity”的业务数据
	item.Status = normalizeStatus(params.Status)
	// 23. 调用“buildCategoryPath”获取或更新“masterdata.buildProductCategoryEntity”的业务数据
	item.Path = buildCategoryPath(parent, code)
	// 24. 调用“categoryDepth”获取或更新“masterdata.buildProductCategoryEntity”的业务数据
	item.Depth = categoryDepth(parent)
	// 25. 返回“masterdata.buildProductCategoryEntity”的业务处理结果
	return item, nil
}

func buildSupplierEntity(current *entities.Supplier, params PartyParams) (*entities.Supplier, error) {
	// 1. 调用“strings.TrimSpace”校验“masterdata.buildSupplierEntity”的业务前置条件或分支条件
	if strings.TrimSpace(params.Name) == "" {
		return nil, fieldError("NAME_REQUIRED")
	}
	// 2. 调用“fieldError”校验“masterdata.buildSupplierEntity”的业务前置条件或分支条件
	if params.PaymentTermDays < 0 {
		return nil, fieldError("INVALID_PAYMENT_TERM")
	}
	// 3. 在“masterdata.buildSupplierEntity”中计算并保存业务中间结果
	item := &entities.Supplier{}
	// 4. 在“masterdata.buildSupplierEntity”中校验业务分支条件
	if current != nil {
		*item = *current
	}
	// 5. 调用“strings.TrimSpace”获取或更新“masterdata.buildSupplierEntity”的业务数据
	item.Name = strings.TrimSpace(params.Name)
	// 6. 调用“strings.TrimSpace”获取或更新“masterdata.buildSupplierEntity”的业务数据
	item.ContactName = strings.TrimSpace(params.ContactName)
	// 7. 调用“strings.TrimSpace”获取或更新“masterdata.buildSupplierEntity”的业务数据
	item.Phone = strings.TrimSpace(params.Phone)
	// 8. 调用“strings.TrimSpace”获取或更新“masterdata.buildSupplierEntity”的业务数据
	item.Email = strings.TrimSpace(params.Email)
	// 9. 调用“strings.TrimSpace”获取或更新“masterdata.buildSupplierEntity”的业务数据
	item.Address = strings.TrimSpace(params.Address)
	// 10. 调用“strings.TrimSpace”获取或更新“masterdata.buildSupplierEntity”的业务数据
	item.TaxNo = strings.TrimSpace(params.TaxNo)
	// 11. 在“masterdata.buildSupplierEntity”中计算并保存业务中间结果
	item.PaymentTermDays = params.PaymentTermDays
	// 12. 调用“normalizeStatus”获取或更新“masterdata.buildSupplierEntity”的业务数据
	item.Status = normalizeStatus(params.Status)
	// 13. 返回“masterdata.buildSupplierEntity”的业务处理结果
	return item, nil
}

func (s *Service) resolveSupplierProductProduct(ctx context.Context, params SupplierProductParams) (*entities.Product, error) {
	// 1. 调用“strings.TrimSpace”校验“masterdata.resolveSupplierProductProduct”的业务前置条件或分支条件
	if productID := strings.TrimSpace(params.ProductID); productID != "" {
		product, err := s.products.GetByID(ctx, productID)
		if err != nil {
			return nil, err
		}
		if product == nil {
			return nil, fieldError("PRODUCT_NOT_FOUND")
		}
		return product, nil
	}
	// 2. 调用“strings.TrimSpace”校验“masterdata.resolveSupplierProductProduct”的业务前置条件或分支条件
	if productName := strings.TrimSpace(params.ProductName); productName != "" {
		product, err := s.products.GetByName(ctx, productName)
		if err != nil {
			return nil, err
		}
		if product == nil {
			return nil, fieldError("PRODUCT_NOT_FOUND")
		}
		return product, nil
	}
	// 3. 调用“fieldError”生成并返回“masterdata.resolveSupplierProductProduct”的业务处理结果
	return nil, fieldError("PRODUCT_REQUIRED")
}

func (s *Service) resolveSupplierProductCurrent(ctx context.Context, supplierID, id, productID string) (*entities.SupplierProduct, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“masterdata.resolveSupplierProductCurrent”的业务数据
	id = strings.TrimSpace(id)
	// 2. 调用“s.supplierProducts.GetByID”校验“masterdata.resolveSupplierProductCurrent”的业务前置条件或分支条件
	if id != "" {
		current, err := s.supplierProducts.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}
		if current == nil || current.SupplierID != supplierID {
			return nil, fieldError("SUPPLIER_PRODUCT_NOT_FOUND")
		}
		return current, nil
	}
	// 3. 调用“s.supplierProducts.GetBySupplierAndProduct”生成并返回“masterdata.resolveSupplierProductCurrent”的业务处理结果
	return s.supplierProducts.GetBySupplierAndProduct(ctx, supplierID, productID)
}

func buildSupplierProductEntity(current *entities.SupplierProduct, supplier *entities.Supplier, product *entities.Product, params SupplierProductParams) (*entities.SupplierProduct, error) {
	// 1. 调用“fieldError”校验“masterdata.buildSupplierProductEntity”的业务前置条件或分支条件
	if supplier == nil {
		return nil, fieldError("SUPPLIER_NOT_FOUND")
	}
	// 2. 调用“fieldError”校验“masterdata.buildSupplierProductEntity”的业务前置条件或分支条件
	if product == nil {
		return nil, fieldError("PRODUCT_NOT_FOUND")
	}
	// 3. 调用“fieldError”校验“masterdata.buildSupplierProductEntity”的业务前置条件或分支条件
	if params.PriceCents < 0 || params.MinOrderQty < 0 {
		return nil, fieldError("INVALID_AMOUNT")
	}
	// 4. 调用“fieldError”校验“masterdata.buildSupplierProductEntity”的业务前置条件或分支条件
	if params.TaxRateBps < 0 || params.TaxRateBps > 10000 {
		return nil, fieldError("INVALID_TAX_RATE")
	}
	// 5. 调用“fieldError”校验“masterdata.buildSupplierProductEntity”的业务前置条件或分支条件
	if params.LeadDays < 0 {
		return nil, fieldError("INVALID_LEAD_DAYS")
	}
	// 6. 调用“normalizeTimePtr”获取或更新“masterdata.buildSupplierProductEntity”的业务数据
	validFrom := normalizeTimePtr(params.ValidFrom)
	// 7. 调用“normalizeTimePtr”获取或更新“masterdata.buildSupplierProductEntity”的业务数据
	validTo := normalizeTimePtr(params.ValidTo)
	// 8. 调用“validTo.Before”校验“masterdata.buildSupplierProductEntity”的业务前置条件或分支条件
	if validFrom != nil && validTo != nil && validTo.Before(*validFrom) {
		return nil, fieldError("INVALID_VALID_RANGE")
	}

	// 9. 在“masterdata.buildSupplierProductEntity”中计算并保存业务中间结果
	item := &entities.SupplierProduct{}
	// 10. 在“masterdata.buildSupplierProductEntity”中校验业务分支条件
	if current != nil {
		*item = *current
	}
	// 11. 在“masterdata.buildSupplierProductEntity”中计算并保存业务中间结果
	item.SupplierID = supplier.ID
	// 12. 在“masterdata.buildSupplierProductEntity”中计算并保存业务中间结果
	item.SupplierName = supplier.Name
	// 13. 在“masterdata.buildSupplierProductEntity”中计算并保存业务中间结果
	item.ProductID = product.ID
	// 14. 在“masterdata.buildSupplierProductEntity”中计算并保存业务中间结果
	item.ProductName = product.Name
	// 15. 调用“strings.TrimSpace”获取或更新“masterdata.buildSupplierProductEntity”的业务数据
	item.SupplierSKU = strings.TrimSpace(params.SupplierSKU)
	// 16. 调用“normalizeStatus”获取或更新“masterdata.buildSupplierProductEntity”的业务数据
	item.Status = normalizeStatus(params.Status)
	// 17. 在“masterdata.buildSupplierProductEntity”中计算并保存业务中间结果
	item.IsPrimary = params.IsPrimary
	// 18. 在“masterdata.buildSupplierProductEntity”中计算并保存业务中间结果
	item.PriceCents = params.PriceCents
	// 19. 在“masterdata.buildSupplierProductEntity”中计算并保存业务中间结果
	item.TaxRateBps = params.TaxRateBps
	// 20. 在“masterdata.buildSupplierProductEntity”中计算并保存业务中间结果
	item.MinOrderQty = params.MinOrderQty
	// 21. 在“masterdata.buildSupplierProductEntity”中计算并保存业务中间结果
	item.LeadDays = params.LeadDays
	// 22. 调用“strings.TrimSpace”获取或更新“masterdata.buildSupplierProductEntity”的业务数据
	item.DeliveryWeekdays = strings.TrimSpace(params.DeliveryWeekdays)
	// 23. 调用“strings.TrimSpace”获取或更新“masterdata.buildSupplierProductEntity”的业务数据
	item.CutoffTime = strings.TrimSpace(params.CutoffTime)
	// 24. 在“masterdata.buildSupplierProductEntity”中计算并保存业务中间结果
	item.ValidFrom = validFrom
	// 25. 在“masterdata.buildSupplierProductEntity”中计算并保存业务中间结果
	item.ValidTo = validTo
	// 26. 返回“masterdata.buildSupplierProductEntity”的业务处理结果
	return item, nil
}

func normalizeTimePtr(value *time.Time) *time.Time {
	// 1. 调用“value.IsZero”校验“masterdata.normalizeTimePtr”的业务前置条件或分支条件
	if value == nil || value.IsZero() {
		return nil
	}
	// 2. 调用“value.UTC”获取或更新“masterdata.normalizeTimePtr”的业务数据
	normalized := value.UTC()
	// 3. 返回“masterdata.normalizeTimePtr”的业务处理结果
	return &normalized
}

func buildCustomerEntity(current *entities.Customer, params PartyParams) (*entities.Customer, error) {
	// 1. 调用“strings.TrimSpace”校验“masterdata.buildCustomerEntity”的业务前置条件或分支条件
	if strings.TrimSpace(params.Name) == "" {
		return nil, fieldError("NAME_REQUIRED")
	}
	// 2. 调用“fieldError”校验“masterdata.buildCustomerEntity”的业务前置条件或分支条件
	if params.PaymentTermDays < 0 {
		return nil, fieldError("INVALID_PAYMENT_TERM")
	}
	// 3. 在“masterdata.buildCustomerEntity”中计算并保存业务中间结果
	item := &entities.Customer{}
	// 4. 在“masterdata.buildCustomerEntity”中校验业务分支条件
	if current != nil {
		*item = *current
	}
	// 5. 调用“strings.TrimSpace”获取或更新“masterdata.buildCustomerEntity”的业务数据
	item.Name = strings.TrimSpace(params.Name)
	// 6. 调用“strings.TrimSpace”获取或更新“masterdata.buildCustomerEntity”的业务数据
	item.ContactName = strings.TrimSpace(params.ContactName)
	// 7. 调用“strings.TrimSpace”获取或更新“masterdata.buildCustomerEntity”的业务数据
	item.Phone = strings.TrimSpace(params.Phone)
	// 8. 调用“strings.TrimSpace”获取或更新“masterdata.buildCustomerEntity”的业务数据
	item.Email = strings.TrimSpace(params.Email)
	// 9. 调用“strings.TrimSpace”获取或更新“masterdata.buildCustomerEntity”的业务数据
	item.Address = strings.TrimSpace(params.Address)
	// 10. 调用“strings.TrimSpace”获取或更新“masterdata.buildCustomerEntity”的业务数据
	item.TaxNo = strings.TrimSpace(params.TaxNo)
	// 11. 在“masterdata.buildCustomerEntity”中计算并保存业务中间结果
	item.PaymentTermDays = params.PaymentTermDays
	// 12. 调用“normalizeStatus”获取或更新“masterdata.buildCustomerEntity”的业务数据
	item.Status = normalizeStatus(params.Status)
	// 13. 返回“masterdata.buildCustomerEntity”的业务处理结果
	return item, nil
}

func normalizeTaxMode(raw string) string {
	// 1. 调用“strings.ToUpper”获取或更新“masterdata.normalizeTaxMode”的业务数据
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "INCLUSIVE":
		return "INCLUSIVE"
	default:
		return "EXCLUSIVE"
	}
}

func normalizeStatus(raw string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“masterdata.normalizeStatus”的业务数据
	status := strings.TrimSpace(raw)
	// 2. 在“masterdata.normalizeStatus”中校验业务分支条件
	if status == "" {
		return "active"
	}
	// 3. 返回“masterdata.normalizeStatus”的业务处理结果
	return status
}

type fieldError string

func (e fieldError) Error() string {
	// 1. 调用“string”生成并返回“masterdata.Error”的业务处理结果
	return string(e)
}

func (s *Service) findProductForImport(ctx context.Context, params ProductParams) (*entities.Product, string, error) {
	// 1. 调用“strings.TrimSpace”校验“masterdata.findProductForImport”的业务前置条件或分支条件
	if sku := strings.TrimSpace(params.SKUCode); sku != "" {
		item, err := s.products.GetBySKUCode(ctx, sku)
		if err != nil {
			return nil, "", err
		}
		if item != nil {
			return item, "sku_code", nil
		}
	}
	// 2. 调用“s.products.GetByName”获取或更新“masterdata.findProductForImport”的业务数据
	item, err := s.products.GetByName(ctx, strings.TrimSpace(params.Name))
	// 3. 在“masterdata.findProductForImport”中校验业务分支条件
	if err != nil {
		return nil, "", err
	}
	// 4. 在“masterdata.findProductForImport”中校验业务分支条件
	if item != nil {
		return item, "name", nil
	}
	// 5. 返回“masterdata.findProductForImport”的业务处理结果
	return nil, "", nil
}

func newImportSummary(totalRows int) *ImportSummary {
	// 1. 调用“make”生成并返回“masterdata.newImportSummary”的业务处理结果
	return &ImportSummary{
		TotalRows: totalRows,
		Items:     make([]ImportResultItem, 0, totalRows),
	}
}

func appendImportSkipped(summary *ImportSummary, rowNo int, cells map[string]string) {
	// 1. 在“masterdata.appendImportSkipped”中校验业务分支条件
	if summary == nil {
		return
	}
	// 2. 执行“masterdata.appendImportSkipped”的下一步业务处理
	summary.SkippedCount++
	// 3. 调用“append”获取或更新“masterdata.appendImportSkipped”的业务数据
	summary.Items = append(summary.Items, ImportResultItem{
		RowNo:   rowNo,
		Action:  "SKIPPED",
		Message: "空行，已跳过",
		Cells:   cloneImportCells(cells),
	})
}

func appendImportFailure(summary *ImportSummary, rowNo int, name, message string, cells map[string]string) {
	// 1. 在“masterdata.appendImportFailure”中校验业务分支条件
	if summary == nil {
		return
	}
	// 2. 执行“masterdata.appendImportFailure”的下一步业务处理
	summary.FailedCount++
	// 3. 调用“append”获取或更新“masterdata.appendImportFailure”的业务数据
	summary.Items = append(summary.Items, ImportResultItem{
		RowNo:   rowNo,
		Action:  "FAILED",
		Name:    strings.TrimSpace(name),
		Message: strings.TrimSpace(message),
		Cells:   cloneImportCells(cells),
	})
}

func cloneImportCells(source map[string]string) map[string]string {
	// 1. 调用“len”校验“masterdata.cloneImportCells”的业务前置条件或分支条件
	if len(source) == 0 {
		return nil
	}
	// 2. 调用“make”获取或更新“masterdata.cloneImportCells”的业务数据
	result := make(map[string]string, len(source))
	// 3. 在“masterdata.cloneImportCells”中遍历业务数据并逐项处理
	for key, value := range source {
		result[key] = value
	}
	// 4. 返回“masterdata.cloneImportCells”的业务处理结果
	return result
}

func updateMessageBy(matchedBy string) string {
	// 1. 在“masterdata.updateMessageBy”中按业务条件选择处理分支
	switch matchedBy {
	case "sku_code":
		return "按 SKU 更新"
	case "name":
		return "按名称更新"
	default:
		return "已更新"
	}
}

func isUniqueConstraintText(err error) bool {
	// 1. 在“masterdata.isUniqueConstraintText”中校验业务分支条件
	if err == nil {
		return false
	}
	// 2. 调用“strings.ToLower”获取或更新“masterdata.isUniqueConstraintText”的业务数据
	msg := strings.ToLower(err.Error())
	// 3. 调用“strings.Contains”生成并返回“masterdata.isUniqueConstraintText”的业务处理结果
	return strings.Contains(msg, "unique constraint failed") || strings.Contains(msg, "duplicated key")
}

func buildCategoryPath(parent *entities.ProductCategory, code string) string {
	// 1. 在“masterdata.buildCategoryPath”中校验业务分支条件
	if parent == nil {
		return "/" + code
	}
	// 2. 调用“strings.TrimRight”生成并返回“masterdata.buildCategoryPath”的业务处理结果
	return strings.TrimRight(parent.Path, "/") + "/" + code
}

func categoryDepth(parent *entities.ProductCategory) int {
	// 1. 在“masterdata.categoryDepth”中校验业务分支条件
	if parent == nil {
		return 0
	}
	// 2. 返回“masterdata.categoryDepth”的业务处理结果
	return parent.Depth + 1
}

func slugifyCategoryCode(name string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“masterdata.slugifyCategoryCode”的业务数据
	name = strings.TrimSpace(strings.ToUpper(name))
	// 2. 在“masterdata.slugifyCategoryCode”中校验业务分支条件
	if name == "" {
		return "CATEGORY"
	}
	// 3. 在“masterdata.slugifyCategoryCode”中声明业务处理所需数据
	var b strings.Builder
	// 4. 在“masterdata.slugifyCategoryCode”中计算并保存业务中间结果
	lastDash := false
	// 5. 调用“b.WriteRune”遍历并处理“masterdata.slugifyCategoryCode”的业务数据
	for _, r := range name {
		switch {
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
			lastDash = false
		case r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash {
				b.WriteRune('-')
				lastDash = true
			}
		}
	}
	// 6. 调用“strings.Trim”获取或更新“masterdata.slugifyCategoryCode”的业务数据
	code := strings.Trim(b.String(), "-")
	// 7. 在“masterdata.slugifyCategoryCode”中校验业务分支条件
	if code == "" {
		return "CATEGORY"
	}
	// 8. 返回“masterdata.slugifyCategoryCode”的业务处理结果
	return code
}
