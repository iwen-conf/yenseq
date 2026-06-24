package masterdata

import (
	"context"
	"time"

	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	ListProducts(ctx context.Context, limit int, keyword string) ([]entities.Product, error)
	GetProduct(ctx context.Context, id string) (*entities.Product, error)
	CreateProduct(ctx context.Context, params ProductParams) (*entities.Product, error)
	UpdateProduct(ctx context.Context, id string, params ProductParams) (*entities.Product, error)
	DeleteProduct(ctx context.Context, id string) (bool, error)

	ListProductCategories(ctx context.Context) ([]entities.ProductCategory, error)
	CreateProductCategory(ctx context.Context, params ProductCategoryParams) (*entities.ProductCategory, error)
	UpdateProductCategory(ctx context.Context, id string, params ProductCategoryParams) (*entities.ProductCategory, error)
	DeleteProductCategory(ctx context.Context, id string) (bool, error)
	PeekNextProductCategorySKU(ctx context.Context, id string) (string, error)

	ListSuppliers(ctx context.Context, limit int, keyword string) ([]entities.Supplier, error)
	GetSupplier(ctx context.Context, id string) (*entities.Supplier, error)
	CreateSupplier(ctx context.Context, params PartyParams) (*entities.Supplier, error)
	UpdateSupplier(ctx context.Context, id string, params PartyParams) (*entities.Supplier, error)
	DeleteSupplier(ctx context.Context, id string) (bool, error)
	ListSupplierProducts(ctx context.Context, supplierID string, limit int) ([]entities.SupplierProduct, error)
	SaveSupplierProduct(ctx context.Context, supplierID string, params SupplierProductParams) (*entities.SupplierProduct, error)
	DeleteSupplierProduct(ctx context.Context, supplierID, id string) (bool, error)
	FindEffectiveSupplierProduct(ctx context.Context, supplierID, productID string, at time.Time) (*entities.SupplierProduct, error)

	ListCustomers(ctx context.Context, limit int, keyword string) ([]entities.Customer, error)
	GetCustomer(ctx context.Context, id string) (*entities.Customer, error)
	CreateCustomer(ctx context.Context, params PartyParams) (*entities.Customer, error)
	UpdateCustomer(ctx context.Context, id string, params PartyParams) (*entities.Customer, error)
	DeleteCustomer(ctx context.Context, id string) (bool, error)

	ImportProducts(ctx context.Context, rows []ProductImportRow) (*ImportSummary, error)
	ImportSuppliers(ctx context.Context, rows []PartyImportRow) (*ImportSummary, error)
	ImportCustomers(ctx context.Context, rows []PartyImportRow) (*ImportSummary, error)
}

type ProductParams struct {
	Name                      string
	SKUCode                   string
	Barcode                   string
	CategoryID                string
	CategoryName              string
	UnitName                  string
	DefaultPurchasePriceCents int64
	DefaultSalePriceCents     int64
	DefaultTaxRateBps         int
	TaxMode                   string
	LowStockThreshold         int64
	Status                    string
}

type ProductCategoryParams struct {
	ParentID     string
	Code         string
	Name         string
	CodingPrefix string
	SKUPadding   int
	SKUSeparator string
	Status       string
}

type PartyParams struct {
	Name            string
	ContactName     string
	Phone           string
	Email           string
	Address         string
	TaxNo           string
	PaymentTermDays int
	Status          string
}

type SupplierProductParams struct {
	ID               string
	ProductID        string
	ProductName      string
	SupplierSKU      string
	Status           string
	IsPrimary        bool
	PriceCents       int64
	TaxRateBps       int
	MinOrderQty      int64
	LeadDays         int
	DeliveryWeekdays string
	CutoffTime       string
	ValidFrom        *time.Time
	ValidTo          *time.Time
}

type ProductImportRow struct {
	RowNo      int
	Empty      bool
	Name       string
	Params     ProductParams
	ParseError string
	Cells      map[string]string
}

type PartyImportRow struct {
	RowNo      int
	Empty      bool
	Name       string
	Params     PartyParams
	ParseError string
	Cells      map[string]string
}

type ImportSummary struct {
	CreatedCount int                `json:"created_count"`
	UpdatedCount int                `json:"updated_count"`
	FailedCount  int                `json:"failed_count"`
	SkippedCount int                `json:"skipped_count"`
	TotalRows    int                `json:"total_rows"`
	Items        []ImportResultItem `json:"items"`
}

type ImportResultItem struct {
	RowNo   int               `json:"row_no"`
	Action  string            `json:"action"`
	Name    string            `json:"name"`
	Message string            `json:"message"`
	Cells   map[string]string `json:"cells,omitempty"`
}
