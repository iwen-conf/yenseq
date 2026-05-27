# Brief 04 — Backend: Product category tree + SKU coding rule (v2)

**Assignee:** Codex
**Type:** Backend refactor + new module
**Estimated scope:** 1 new category table + product backfill + SKU coding service
**Prereqs:** None

## Why this rewrite exists

The old text over-promised in three places:
- it referenced a nonexistent `product_service.Create`
- it invented a `migrations/0001_*.go` pattern that this repo does not use
- it only protected `POST /products`, while the real repo also writes products through import flows and `shared.GetOrCreateProduct(...)`

This brief is self-contained. Do **not** depend on a shared category-tree appendix.

## Verified current write surfaces

Products are currently written through:
- `CreateProduct` / `UpdateProduct` in `backend/internal/interfaces/rest/controllers/master_data.go`
- `ImportProducts` in `backend/internal/interfaces/rest/controllers/master_data_import.go`
- `shared.GetOrCreateProduct(...)` in `backend/internal/usecase/shared/documents.go`
- chat/document usecases that call `shared.GetOrCreateProduct(...)`

Schema/bootstrap currently flows through `sqlite.InitSchema` plus idempotent helpers in `backend/wire.go`.

## Goal (1 sentence)

Products are categorized via a multi-level tree, and creating a product without an explicit `sku_code` auto-generates one from the category branch according to a stable coding rule without breaking legacy `category_name` paths.

## In-scope changes

### New table

```sql
CREATE TABLE product_categories (
    id             VARCHAR(64) PRIMARY KEY,
    parent_id      VARCHAR(64) REFERENCES product_categories(id),
    code           VARCHAR(64) NOT NULL,
    name           VARCHAR(128) NOT NULL,
    path           VARCHAR(512) NOT NULL,
    depth          INT NOT NULL,
    coding_prefix  VARCHAR(32),
    sku_sequence   INT NOT NULL DEFAULT 0,
    sku_padding    INT NOT NULL DEFAULT 4,
    sku_separator  VARCHAR(4) NOT NULL DEFAULT '-',
    status         VARCHAR(32) NOT NULL DEFAULT 'active',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (parent_id, code)
);
CREATE INDEX idx_product_cat_parent ON product_categories(parent_id);
CREATE INDEX idx_product_cat_path   ON product_categories(path varchar_pattern_ops);
```

`path` is category-local. This brief may choose its own code/path semantics; do not assume Brief 02 asset categories are identical.

### Products table change

Add `category_id VARCHAR(64) REFERENCES product_categories(id)` and keep `category_name` for backward compatibility during the migration window.

Backfill pattern:
1. Add the new schema through the existing `sqlite.InitSchema` model set.
2. Run an idempotent helper from `backend/wire.go` after `InitSchema`.
3. For each distinct legacy `products.category_name`, create or reuse a root-level `product_categories` row and backfill `products.category_id`.

Do **not** introduce a `migrations/` package unless that is spun out as a separate brief.

### SKU coding service

```go
package sku

type Coder interface {
    NextCode(ctx context.Context, categoryID string) (string, error)
}
```

The generated SKU concatenates category prefixes from root -> leaf and a zero-padded sequence, transactionally bumping `product_categories.sku_sequence` on the leaf.

### Hook points (use the real repo, not imaginary services)

Hook category + SKU behavior into the current write surfaces:
- `CreateProduct` / `UpdateProduct`
- repository create/update paths where validation belongs
- `ImportProducts`
- `shared.GetOrCreateProduct(...)` for chat/document-driven product creation

Do not reference a nonexistent `product_service.Create`.

### REST surface

```
GET    /api/v1/product-categories
POST   /api/v1/product-categories
PATCH  /api/v1/product-categories/:id
DELETE /api/v1/product-categories/:id
POST   /api/v1/product-categories/:id/peek-next
```

Existing `POST /api/v1/products` accepts optional `category_id` alongside legacy `category_name`.
- If both are present, `category_id` wins and `category_name` is derived from the category row.
- If only `category_name` is present, keep legacy behavior and do not auto-break chat/import paths.
- If `category_id` is present and `sku_code` is omitted, generate `sku_code`.

## Hard constraints

1. Use the current backend layout: `sqlite.InitSchema` + `backend/wire.go`. Do not assume a `migrations/0001_*.go` convention that is not already present.
2. Hook SKU/category behavior into the current write surfaces: `CreateProduct` / `UpdateProduct`, repository create/update, and `shared.GetOrCreateProduct(...)` for chat-driven product creation. Do not reference a nonexistent `product_service.Create`.
3. Backward compatibility must explicitly cover `CreateProduct`, `UpdateProduct`, product import/template flows, list/search behavior, and `shared.GetOrCreateProduct(...)` in conversation + document usecases. `category_name` must remain functional across that whole surface during the migration window.
4. Sequence allocation and product insert must be concurrency-safe inside one transaction.
5. Category tree is global; do not add `org_node_id` to it.
6. Do not silently add a shared convention dependency with Brief 02.

## Don't touch

- Frontend code
- `org_nodes`
- Existing supply-chain entities

## Acceptance checklist

1. ✅ `AutoMigrate` creates `product_categories`, and the idempotent boot helper backfills `category_id` for legacy rows.
2. ✅ Boot can run twice without duplicate categories or failed backfills.
3. ✅ Creating nested categories computes `path` + `depth` correctly.
4. ✅ `POST /products` with `category_id` and no `sku_code` returns a generated SKU in the configured pattern.
5. ✅ Two concurrent product creations in the same category receive sequential non-colliding SKUs.
6. ✅ `POST /product-categories/:id/peek-next` previews without consuming sequence.
7. ✅ Deleting/inactivating a category in use returns a domain conflict.
8. ✅ `CreateProduct`, `UpdateProduct`, `ImportProducts`, and `shared.GetOrCreateProduct(...)` all keep legacy `category_name` behavior working during migration.
9. ✅ Product list/search and import/template flows still behave correctly after the backfill.
10. ✅ `go test ./...` passes, including concurrency and migration-idempotency coverage.

## Deliverable format

`unified diff patch`. End with `Open Questions`, especially around how long legacy `category_name` should remain writable.

## Reference docs

- `backend/internal/interfaces/rest/controllers/master_data.go`
- `backend/internal/interfaces/rest/controllers/master_data_import.go`
- `backend/internal/usecase/shared/documents.go`
- `backend/internal/infrastructure/persistence/sqlite/schema.go`
- `backend/wire.go`
