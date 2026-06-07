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
	return &Service{
		products:          products,
		productCategories: productCategories,
		suppliers:         suppliers,
		supplierProducts:  supplierProducts,
		customers:         customers,
	}
}

func (s *Service) ListProducts(ctx context.Context, limit int, keyword string) ([]entities.Product, error) {
	return s.products.List(ctx, limit, strings.TrimSpace(keyword))
}

func (s *Service) GetProduct(ctx context.Context, id string) (*entities.Product, error) {
	return s.products.GetByID(ctx, strings.TrimSpace(id))
}

func (s *Service) CreateProduct(ctx context.Context, params ProductParams) (*entities.Product, error) {
	item, err := s.buildProductEntity(ctx, nil, params)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	item.ID = uuid.NewString()
	item.CreatedAt = now
	item.UpdatedAt = now
	if err := s.products.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) UpdateProduct(ctx context.Context, id string, params ProductParams) (*entities.Product, error) {
	current, err := s.products.GetByID(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, nil
	}
	item, err := s.buildProductEntity(ctx, current, params)
	if err != nil {
		return nil, err
	}
	item.UpdatedAt = time.Now().UTC()
	if err := s.products.Update(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) ListProductCategories(ctx context.Context) ([]entities.ProductCategory, error) {
	return s.productCategories.List(ctx)
}

func (s *Service) CreateProductCategory(ctx context.Context, params ProductCategoryParams) (*entities.ProductCategory, error) {
	item, err := s.buildProductCategoryEntity(ctx, nil, params)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	item.ID = uuid.NewString()
	item.CreatedAt = now
	item.UpdatedAt = now
	if err := s.productCategories.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) UpdateProductCategory(ctx context.Context, id string, params ProductCategoryParams) (*entities.ProductCategory, error) {
	current, err := s.productCategories.GetByID(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, nil
	}
	item, err := s.buildProductCategoryEntity(ctx, current, params)
	if err != nil {
		return nil, err
	}
	item.UpdatedAt = time.Now().UTC()
	if err := s.productCategories.Update(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) DeleteProductCategory(ctx context.Context, id string) (bool, error) {
	id = strings.TrimSpace(id)
	current, err := s.productCategories.GetByID(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}
	children, err := s.productCategories.ListChildren(ctx, &current.ID)
	if err != nil {
		return false, err
	}
	if len(children) > 0 {
		return false, fieldError("CATEGORY_HAS_CHILDREN")
	}
	usageCount, err := s.products.CountByCategoryID(ctx, current.ID)
	if err != nil {
		return false, err
	}
	if usageCount > 0 {
		return false, fieldError("PRODUCT_CATEGORY_IN_USE")
	}
	if err := s.productCategories.Delete(ctx, current.ID); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Service) PeekNextProductCategorySKU(ctx context.Context, id string) (string, error) {
	return s.productCategories.PeekNextSKU(ctx, strings.TrimSpace(id))
}

func (s *Service) ListSuppliers(ctx context.Context, limit int, keyword string) ([]entities.Supplier, error) {
	return s.suppliers.List(ctx, limit, strings.TrimSpace(keyword))
}

func (s *Service) GetSupplier(ctx context.Context, id string) (*entities.Supplier, error) {
	return s.suppliers.GetByID(ctx, strings.TrimSpace(id))
}

func (s *Service) CreateSupplier(ctx context.Context, params PartyParams) (*entities.Supplier, error) {
	item, err := buildSupplierEntity(nil, params)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	item.ID = uuid.NewString()
	item.CreatedAt = now
	item.UpdatedAt = now
	if err := s.suppliers.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) UpdateSupplier(ctx context.Context, id string, params PartyParams) (*entities.Supplier, error) {
	current, err := s.suppliers.GetByID(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, nil
	}
	item, err := buildSupplierEntity(current, params)
	if err != nil {
		return nil, err
	}
	item.UpdatedAt = time.Now().UTC()
	if err := s.suppliers.Update(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) ListSupplierProducts(ctx context.Context, supplierID string, limit int) ([]entities.SupplierProduct, error) {
	return s.supplierProducts.ListBySupplier(ctx, strings.TrimSpace(supplierID), limit)
}

func (s *Service) SaveSupplierProduct(ctx context.Context, supplierID string, params SupplierProductParams) (*entities.SupplierProduct, error) {
	supplierID = strings.TrimSpace(supplierID)
	supplier, err := s.suppliers.GetByID(ctx, supplierID)
	if err != nil {
		return nil, err
	}
	if supplier == nil {
		return nil, fieldError("SUPPLIER_NOT_FOUND")
	}
	product, err := s.resolveSupplierProductProduct(ctx, params)
	if err != nil {
		return nil, err
	}
	current, err := s.resolveSupplierProductCurrent(ctx, supplierID, params.ID, product.ID)
	if err != nil {
		return nil, err
	}
	item, err := buildSupplierProductEntity(current, supplier, product, params)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if item.ID == "" {
		item.ID = uuid.NewString()
		item.CreatedAt = now
	}
	item.UpdatedAt = now
	if item.IsPrimary {
		if err := s.supplierProducts.ClearPrimaryForProduct(ctx, item.ProductID, item.ID); err != nil {
			return nil, err
		}
	}
	if current == nil {
		if err := s.supplierProducts.Create(ctx, item); err != nil {
			return nil, err
		}
		return item, nil
	}
	if err := s.supplierProducts.Update(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) DeleteSupplierProduct(ctx context.Context, supplierID, id string) (bool, error) {
	supplierID = strings.TrimSpace(supplierID)
	id = strings.TrimSpace(id)
	if supplierID == "" || id == "" {
		return false, nil
	}
	current, err := s.supplierProducts.GetByID(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}
	if current.SupplierID != supplierID {
		return false, fieldError("SUPPLIER_PRODUCT_NOT_FOUND")
	}
	return s.supplierProducts.Delete(ctx, id)
}

func (s *Service) FindEffectiveSupplierProduct(ctx context.Context, supplierID, productID string, at time.Time) (*entities.SupplierProduct, error) {
	return s.supplierProducts.FindEffective(ctx, strings.TrimSpace(supplierID), strings.TrimSpace(productID), at)
}

func (s *Service) ListCustomers(ctx context.Context, limit int, keyword string) ([]entities.Customer, error) {
	return s.customers.List(ctx, limit, strings.TrimSpace(keyword))
}

func (s *Service) GetCustomer(ctx context.Context, id string) (*entities.Customer, error) {
	return s.customers.GetByID(ctx, strings.TrimSpace(id))
}

func (s *Service) CreateCustomer(ctx context.Context, params PartyParams) (*entities.Customer, error) {
	item, err := buildCustomerEntity(nil, params)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	item.ID = uuid.NewString()
	item.CreatedAt = now
	item.UpdatedAt = now
	if err := s.customers.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) UpdateCustomer(ctx context.Context, id string, params PartyParams) (*entities.Customer, error) {
	current, err := s.customers.GetByID(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, nil
	}
	item, err := buildCustomerEntity(current, params)
	if err != nil {
		return nil, err
	}
	item.UpdatedAt = time.Now().UTC()
	if err := s.customers.Update(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) ImportProducts(ctx context.Context, rows []ProductImportRow) (*ImportSummary, error) {
	now := time.Now().UTC()
	summary := newImportSummary(len(rows))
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
	return summary, nil
}

func (s *Service) ImportSuppliers(ctx context.Context, rows []PartyImportRow) (*ImportSummary, error) {
	now := time.Now().UTC()
	summary := newImportSummary(len(rows))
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
	return summary, nil
}

func (s *Service) ImportCustomers(ctx context.Context, rows []PartyImportRow) (*ImportSummary, error) {
	now := time.Now().UTC()
	summary := newImportSummary(len(rows))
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
	return summary, nil
}

func (s *Service) buildProductEntity(ctx context.Context, current *entities.Product, params ProductParams) (*entities.Product, error) {
	if strings.TrimSpace(params.Name) == "" {
		return nil, fieldError("NAME_REQUIRED")
	}
	if params.DefaultPurchasePriceCents < 0 || params.DefaultSalePriceCents < 0 || params.LowStockThreshold < 0 {
		return nil, fieldError("INVALID_AMOUNT")
	}
	if params.DefaultTaxRateBps < 0 || params.DefaultTaxRateBps > 10000 {
		return nil, fieldError("INVALID_TAX_RATE")
	}
	item := &entities.Product{}
	if current != nil {
		*item = *current
	}

	var categoryID *string
	categoryName := strings.TrimSpace(params.CategoryName)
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

	item.Name = strings.TrimSpace(params.Name)
	item.SKUCode = strings.TrimSpace(params.SKUCode)
	item.Barcode = strings.TrimSpace(params.Barcode)
	item.CategoryID = categoryID
	item.CategoryName = categoryName
	item.UnitName = strings.TrimSpace(params.UnitName)
	item.DefaultPurchasePriceCents = params.DefaultPurchasePriceCents
	item.DefaultSalePriceCents = params.DefaultSalePriceCents
	item.DefaultTaxRateBps = params.DefaultTaxRateBps
	item.LowStockThreshold = params.LowStockThreshold
	item.TaxMode = normalizeTaxMode(params.TaxMode)
	item.Status = normalizeStatus(params.Status)
	return item, nil
}

func (s *Service) buildProductCategoryEntity(ctx context.Context, current *entities.ProductCategory, params ProductCategoryParams) (*entities.ProductCategory, error) {
	if strings.TrimSpace(params.Name) == "" {
		return nil, fieldError("NAME_REQUIRED")
	}

	item := &entities.ProductCategory{}
	if current != nil {
		*item = *current
	}

	var parent *entities.ProductCategory
	var parentID *string
	rawParentID := strings.TrimSpace(params.ParentID)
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

	code := strings.TrimSpace(strings.ToUpper(params.Code))
	if code == "" {
		code = slugifyCategoryCode(params.Name)
	}
	codingPrefix := strings.TrimSpace(strings.ToUpper(params.CodingPrefix))
	if codingPrefix == "" {
		codingPrefix = code
	}
	padding := params.SKUPadding
	if padding <= 0 {
		padding = 4
	}
	separator := strings.TrimSpace(params.SKUSeparator)
	if separator == "" {
		separator = "-"
	}

	item.ParentID = parentID
	item.Code = code
	item.Name = strings.TrimSpace(params.Name)
	item.CodingPrefix = codingPrefix
	item.SKUPadding = padding
	item.SKUSeparator = separator
	item.Status = normalizeStatus(params.Status)
	item.Path = buildCategoryPath(parent, code)
	item.Depth = categoryDepth(parent)
	return item, nil
}

func buildSupplierEntity(current *entities.Supplier, params PartyParams) (*entities.Supplier, error) {
	if strings.TrimSpace(params.Name) == "" {
		return nil, fieldError("NAME_REQUIRED")
	}
	if params.PaymentTermDays < 0 {
		return nil, fieldError("INVALID_PAYMENT_TERM")
	}
	item := &entities.Supplier{}
	if current != nil {
		*item = *current
	}
	item.Name = strings.TrimSpace(params.Name)
	item.ContactName = strings.TrimSpace(params.ContactName)
	item.Phone = strings.TrimSpace(params.Phone)
	item.Email = strings.TrimSpace(params.Email)
	item.Address = strings.TrimSpace(params.Address)
	item.TaxNo = strings.TrimSpace(params.TaxNo)
	item.PaymentTermDays = params.PaymentTermDays
	item.Status = normalizeStatus(params.Status)
	return item, nil
}

func (s *Service) resolveSupplierProductProduct(ctx context.Context, params SupplierProductParams) (*entities.Product, error) {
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
	return nil, fieldError("PRODUCT_REQUIRED")
}

func (s *Service) resolveSupplierProductCurrent(ctx context.Context, supplierID, id, productID string) (*entities.SupplierProduct, error) {
	id = strings.TrimSpace(id)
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
	return s.supplierProducts.GetBySupplierAndProduct(ctx, supplierID, productID)
}

func buildSupplierProductEntity(current *entities.SupplierProduct, supplier *entities.Supplier, product *entities.Product, params SupplierProductParams) (*entities.SupplierProduct, error) {
	if supplier == nil {
		return nil, fieldError("SUPPLIER_NOT_FOUND")
	}
	if product == nil {
		return nil, fieldError("PRODUCT_NOT_FOUND")
	}
	if params.PriceCents < 0 || params.MinOrderQty < 0 {
		return nil, fieldError("INVALID_AMOUNT")
	}
	if params.TaxRateBps < 0 || params.TaxRateBps > 10000 {
		return nil, fieldError("INVALID_TAX_RATE")
	}
	if params.LeadDays < 0 {
		return nil, fieldError("INVALID_LEAD_DAYS")
	}
	validFrom := normalizeTimePtr(params.ValidFrom)
	validTo := normalizeTimePtr(params.ValidTo)
	if validFrom != nil && validTo != nil && validTo.Before(*validFrom) {
		return nil, fieldError("INVALID_VALID_RANGE")
	}

	item := &entities.SupplierProduct{}
	if current != nil {
		*item = *current
	}
	item.SupplierID = supplier.ID
	item.SupplierName = supplier.Name
	item.ProductID = product.ID
	item.ProductName = product.Name
	item.SupplierSKU = strings.TrimSpace(params.SupplierSKU)
	item.Status = normalizeStatus(params.Status)
	item.IsPrimary = params.IsPrimary
	item.PriceCents = params.PriceCents
	item.TaxRateBps = params.TaxRateBps
	item.MinOrderQty = params.MinOrderQty
	item.LeadDays = params.LeadDays
	item.DeliveryWeekdays = strings.TrimSpace(params.DeliveryWeekdays)
	item.CutoffTime = strings.TrimSpace(params.CutoffTime)
	item.ValidFrom = validFrom
	item.ValidTo = validTo
	return item, nil
}

func normalizeTimePtr(value *time.Time) *time.Time {
	if value == nil || value.IsZero() {
		return nil
	}
	normalized := value.UTC()
	return &normalized
}

func buildCustomerEntity(current *entities.Customer, params PartyParams) (*entities.Customer, error) {
	if strings.TrimSpace(params.Name) == "" {
		return nil, fieldError("NAME_REQUIRED")
	}
	if params.PaymentTermDays < 0 {
		return nil, fieldError("INVALID_PAYMENT_TERM")
	}
	item := &entities.Customer{}
	if current != nil {
		*item = *current
	}
	item.Name = strings.TrimSpace(params.Name)
	item.ContactName = strings.TrimSpace(params.ContactName)
	item.Phone = strings.TrimSpace(params.Phone)
	item.Email = strings.TrimSpace(params.Email)
	item.Address = strings.TrimSpace(params.Address)
	item.TaxNo = strings.TrimSpace(params.TaxNo)
	item.PaymentTermDays = params.PaymentTermDays
	item.Status = normalizeStatus(params.Status)
	return item, nil
}

func normalizeTaxMode(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "INCLUSIVE":
		return "INCLUSIVE"
	default:
		return "EXCLUSIVE"
	}
}

func normalizeStatus(raw string) string {
	status := strings.TrimSpace(raw)
	if status == "" {
		return "active"
	}
	return status
}

type fieldError string

func (e fieldError) Error() string { return string(e) }

func (s *Service) findProductForImport(ctx context.Context, params ProductParams) (*entities.Product, string, error) {
	if sku := strings.TrimSpace(params.SKUCode); sku != "" {
		item, err := s.products.GetBySKUCode(ctx, sku)
		if err != nil {
			return nil, "", err
		}
		if item != nil {
			return item, "sku_code", nil
		}
	}
	item, err := s.products.GetByName(ctx, strings.TrimSpace(params.Name))
	if err != nil {
		return nil, "", err
	}
	if item != nil {
		return item, "name", nil
	}
	return nil, "", nil
}

func newImportSummary(totalRows int) *ImportSummary {
	return &ImportSummary{
		TotalRows: totalRows,
		Items:     make([]ImportResultItem, 0, totalRows),
	}
}

func appendImportSkipped(summary *ImportSummary, rowNo int, cells map[string]string) {
	if summary == nil {
		return
	}
	summary.SkippedCount++
	summary.Items = append(summary.Items, ImportResultItem{
		RowNo:   rowNo,
		Action:  "SKIPPED",
		Message: "空行，已跳过",
		Cells:   cloneImportCells(cells),
	})
}

func appendImportFailure(summary *ImportSummary, rowNo int, name, message string, cells map[string]string) {
	if summary == nil {
		return
	}
	summary.FailedCount++
	summary.Items = append(summary.Items, ImportResultItem{
		RowNo:   rowNo,
		Action:  "FAILED",
		Name:    strings.TrimSpace(name),
		Message: strings.TrimSpace(message),
		Cells:   cloneImportCells(cells),
	})
}

func cloneImportCells(source map[string]string) map[string]string {
	if len(source) == 0 {
		return nil
	}
	result := make(map[string]string, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}

func updateMessageBy(matchedBy string) string {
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
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed") || strings.Contains(msg, "duplicated key")
}

func buildCategoryPath(parent *entities.ProductCategory, code string) string {
	if parent == nil {
		return "/" + code
	}
	return strings.TrimRight(parent.Path, "/") + "/" + code
}

func categoryDepth(parent *entities.ProductCategory) int {
	if parent == nil {
		return 0
	}
	return parent.Depth + 1
}

func slugifyCategoryCode(name string) string {
	name = strings.TrimSpace(strings.ToUpper(name))
	if name == "" {
		return "CATEGORY"
	}
	var b strings.Builder
	lastDash := false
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
	code := strings.Trim(b.String(), "-")
	if code == "" {
		return "CATEGORY"
	}
	return code
}
