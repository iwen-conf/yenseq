package repository

import (
	"context"
	"errors"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AssetCategoryRepository struct {
	pool *pgxpool.Pool
}

func NewAssetCategoryRepository(pool *pgxpool.Pool) repositories.AssetCategory {
	return &AssetCategoryRepository{pool: pool}
}

func (r *AssetCategoryRepository) List(ctx context.Context) ([]entities.AssetCategory, error) {
	rows, err := r.pool.Query(ctx, assetCategorySelectSQL()+`
		ORDER BY depth ASC, path ASC, name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.AssetCategory, 0)
	for rows.Next() {
		var item entities.AssetCategory
		if err := scanAssetCategory(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *AssetCategoryRepository) GetByID(ctx context.Context, id string) (*entities.AssetCategory, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	var item entities.AssetCategory
	if err := scanAssetCategory(r.pool.QueryRow(ctx, assetCategorySelectSQL()+`
		WHERE id = $1
	`, id), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *AssetCategoryRepository) GetByParentAndCode(ctx context.Context, parentID *string, code string) (*entities.AssetCategory, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, nil
	}
	query := assetCategorySelectSQL()
	args := []any{code}
	if parentID == nil || strings.TrimSpace(*parentID) == "" {
		query += " WHERE code = $1 AND parent_id IS NULL"
	} else {
		args = append(args, strings.TrimSpace(*parentID))
		query += " WHERE code = $1 AND parent_id = $2"
	}

	var item entities.AssetCategory
	if err := scanAssetCategory(r.pool.QueryRow(ctx, query, args...), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *AssetCategoryRepository) ListChildren(ctx context.Context, parentID *string) ([]entities.AssetCategory, error) {
	query := assetCategorySelectSQL()
	args := make([]any, 0, 1)
	if parentID == nil || strings.TrimSpace(*parentID) == "" {
		query += " WHERE parent_id IS NULL"
	} else {
		args = append(args, strings.TrimSpace(*parentID))
		query += " WHERE parent_id = $1"
	}
	query += " ORDER BY name ASC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.AssetCategory, 0)
	for rows.Next() {
		var item entities.AssetCategory
		if err := scanAssetCategory(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *AssetCategoryRepository) ListSubtree(ctx context.Context, path string) ([]entities.AssetCategory, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("missing path")
	}
	pattern := path
	if !strings.HasSuffix(pattern, "/") {
		pattern += "/"
	}
	pattern += "%"

	rows, err := r.pool.Query(ctx, assetCategorySelectSQL()+`
		WHERE path = $1 OR path LIKE $2
		ORDER BY depth ASC, path ASC
	`, path, pattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.AssetCategory, 0)
	for rows.Next() {
		var item entities.AssetCategory
		if err := scanAssetCategory(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *AssetCategoryRepository) CountActiveAssetRefs(ctx context.Context, categoryID string) (int64, error) {
	categoryID = strings.TrimSpace(categoryID)
	if categoryID == "" {
		return 0, nil
	}
	var count int64
	if err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM assets
		WHERE category_id = $1 AND status <> $2
	`, categoryID, "retired").Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *AssetCategoryRepository) Create(ctx context.Context, category *entities.AssetCategory) error {
	if category == nil {
		return errors.New("nil asset category")
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO asset_categories (id, parent_id, code, name, path, depth, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, category.ID, category.ParentID, category.Code, category.Name, category.Path, category.Depth, category.Status, category.CreatedAt, category.UpdatedAt)
	return err
}

func (r *AssetCategoryRepository) Update(ctx context.Context, category *entities.AssetCategory) error {
	if category == nil {
		return errors.New("nil asset category")
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE asset_categories
		SET parent_id = $2,
		    code = $3,
		    name = $4,
		    path = $5,
		    depth = $6,
		    status = $7,
		    created_at = $8,
		    updated_at = $9
		WHERE id = $1
	`, category.ID, category.ParentID, category.Code, category.Name, category.Path, category.Depth, category.Status, category.CreatedAt, category.UpdatedAt)
	return err
}

type AssetRepository struct {
	pool *pgxpool.Pool
}

func NewAssetRepository(pool *pgxpool.Pool) repositories.Asset {
	return &AssetRepository{pool: pool}
}

func (r *AssetRepository) Create(ctx context.Context, asset *entities.Asset) error {
	if asset == nil {
		return errors.New("nil asset")
	}
	specJSON, err := jsonValue(asset.SpecJSON)
	if err != nil {
		return err
	}
	photoAttachments, err := documentAttachmentsValue(asset.PhotoAttachments)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO assets (
			id, code, name, category_id, org_node_id, store_id, holder_user_id,
			status, purchase_date, purchase_cost_cents, supplier_id, warranty_until,
			spec_json, remark, photo_attachments, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
	`, asset.ID, asset.Code, asset.Name, asset.CategoryID, asset.OrgNodeID, asset.StoreID, asset.HolderUserID, asset.Status, asset.PurchaseDate, asset.PurchaseCostCents, asset.SupplierID, asset.WarrantyUntil, specJSON, asset.Remark, photoAttachments, asset.CreatedAt, asset.UpdatedAt)
	return err
}

func (r *AssetRepository) Update(ctx context.Context, asset *entities.Asset) error {
	if asset == nil {
		return errors.New("nil asset")
	}
	specJSON, err := jsonValue(asset.SpecJSON)
	if err != nil {
		return err
	}
	photoAttachments, err := documentAttachmentsValue(asset.PhotoAttachments)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		UPDATE assets
		SET code = $2,
		    name = $3,
		    category_id = $4,
		    org_node_id = $5,
		    store_id = $6,
		    holder_user_id = $7,
		    status = $8,
		    purchase_date = $9,
		    purchase_cost_cents = $10,
		    supplier_id = $11,
		    warranty_until = $12,
		    spec_json = $13,
		    remark = $14,
		    photo_attachments = $15,
		    created_at = $16,
		    updated_at = $17
		WHERE id = $1
	`, asset.ID, asset.Code, asset.Name, asset.CategoryID, asset.OrgNodeID, asset.StoreID, asset.HolderUserID, asset.Status, asset.PurchaseDate, asset.PurchaseCostCents, asset.SupplierID, asset.WarrantyUntil, specJSON, asset.Remark, photoAttachments, asset.CreatedAt, asset.UpdatedAt)
	return err
}

func (r *AssetRepository) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.Asset, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	query := assetSelectSQL() + " WHERE assets.id = $1"
	args := []any{id}
	var blocked bool
	query, args, blocked = appendAssetScopeSQL(query, args, actor, "assets.store_id", "assets.org_node_id")
	if blocked {
		return nil, nil
	}

	var item entities.Asset
	if err := scanAsset(r.pool.QueryRow(ctx, query, args...), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *AssetRepository) GetByCode(ctx context.Context, actor *authdomain.ActorScope, code string) (*entities.Asset, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, nil
	}
	query := assetSelectSQL() + " WHERE assets.code = $1"
	args := []any{code}
	var blocked bool
	query, args, blocked = appendAssetScopeSQL(query, args, actor, "assets.store_id", "assets.org_node_id")
	if blocked {
		return nil, nil
	}

	var item entities.Asset
	if err := scanAsset(r.pool.QueryRow(ctx, query, args...), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *AssetRepository) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.Asset, error) {
	if limit <= 0 {
		limit = 100
	}
	query := assetSelectSQL() + " WHERE 1 = 1"
	args := make([]any, 0, 4)
	var blocked bool
	query, args, blocked = appendAssetScopeSQL(query, args, actor, "assets.store_id", "assets.org_node_id")
	if blocked {
		return []entities.Asset{}, nil
	}
	if status = strings.TrimSpace(status); status != "" {
		args = append(args, status)
		query += " AND assets.status = $" + itoa(len(args))
	}
	args = append(args, limit)
	query += " ORDER BY assets.updated_at DESC, assets.created_at DESC LIMIT $" + itoa(len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.Asset, 0)
	for rows.Next() {
		var item entities.Asset
		if err := scanAsset(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

type AssetEventRepository struct {
	pool *pgxpool.Pool
}

func NewAssetEventRepository(pool *pgxpool.Pool) repositories.AssetEvent {
	return &AssetEventRepository{pool: pool}
}

func (r *AssetEventRepository) Create(ctx context.Context, event *entities.AssetEvent) error {
	if event == nil {
		return errors.New("nil asset event")
	}
	payloadJSON, err := jsonValue(event.PayloadJSON)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO asset_events (
			id, asset_id, event_type, from_status, to_status, actor_user_id,
			biz_ref_type, biz_ref_id, payload_json, occurred_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, event.ID, event.AssetID, event.EventType, event.FromStatus, event.ToStatus, event.ActorUserID, event.BizRefType, event.BizRefID, payloadJSON, event.OccurredAt)
	return err
}

func (r *AssetEventRepository) ListByAssetID(ctx context.Context, actor *authdomain.ActorScope, assetID string) ([]entities.AssetEvent, error) {
	assetID = strings.TrimSpace(assetID)
	if assetID == "" {
		return []entities.AssetEvent{}, nil
	}
	query := assetEventSelectSQL() + `
		JOIN assets ON assets.id = asset_events.asset_id
		WHERE asset_events.asset_id = $1
	`
	args := []any{assetID}
	var blocked bool
	query, args, blocked = appendAssetScopeSQL(query, args, actor, "assets.store_id", "assets.org_node_id")
	if blocked {
		return []entities.AssetEvent{}, nil
	}
	query += " ORDER BY asset_events.occurred_at ASC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.AssetEvent, 0)
	for rows.Next() {
		var item entities.AssetEvent
		if err := scanAssetEvent(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

type AssetClaimRepository struct {
	pool *pgxpool.Pool
}

func NewAssetClaimRepository(pool *pgxpool.Pool) repositories.AssetClaim {
	return &AssetClaimRepository{pool: pool}
}

func (r *AssetClaimRepository) Create(ctx context.Context, claim *entities.AssetClaim) error {
	if claim == nil {
		return errors.New("nil asset claim")
	}
	attachments, err := documentAttachmentsValue(claim.EvidenceAttachments)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO asset_claims (
			id, no, asset_id, requester_id, org_node_id, expected_return_date,
			purpose, evidence_attachments, status, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, claim.ID, claim.No, claim.AssetID, claim.RequesterID, claim.OrgNodeID, claim.ExpectedReturnDate, claim.Purpose, attachments, claim.Status, claim.CreatedAt, claim.UpdatedAt)
	return err
}

func (r *AssetClaimRepository) Update(ctx context.Context, claim *entities.AssetClaim) error {
	if claim == nil {
		return errors.New("nil asset claim")
	}
	attachments, err := documentAttachmentsValue(claim.EvidenceAttachments)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		UPDATE asset_claims
		SET no = $2,
		    asset_id = $3,
		    requester_id = $4,
		    org_node_id = $5,
		    expected_return_date = $6,
		    purpose = $7,
		    evidence_attachments = $8,
		    status = $9,
		    created_at = $10,
		    updated_at = $11
		WHERE id = $1
	`, claim.ID, claim.No, claim.AssetID, claim.RequesterID, claim.OrgNodeID, claim.ExpectedReturnDate, claim.Purpose, attachments, claim.Status, claim.CreatedAt, claim.UpdatedAt)
	return err
}

func (r *AssetClaimRepository) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetClaim, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	query := assetClaimSelectSQL() + `
		JOIN assets ON assets.id = asset_claims.asset_id
		WHERE asset_claims.id = $1
	`
	args := []any{id}
	var blocked bool
	query, args, blocked = appendAssetScopeSQL(query, args, actor, "assets.store_id", "assets.org_node_id")
	if blocked {
		return nil, nil
	}

	var item entities.AssetClaim
	if err := scanAssetClaim(r.pool.QueryRow(ctx, query, args...), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *AssetClaimRepository) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetClaim, error) {
	if limit <= 0 {
		limit = 100
	}
	query := assetClaimSelectSQL() + `
		JOIN assets ON assets.id = asset_claims.asset_id
		WHERE 1 = 1
	`
	args := make([]any, 0, 4)
	var blocked bool
	query, args, blocked = appendAssetScopeSQL(query, args, actor, "assets.store_id", "assets.org_node_id")
	if blocked {
		return []entities.AssetClaim{}, nil
	}
	query, args = appendAssetStatusSQL(query, args, "asset_claims.status", status)
	args = append(args, limit)
	query += " ORDER BY asset_claims.created_at DESC LIMIT $" + itoa(len(args))
	return listAssetClaims(ctx, r.pool, query, args...)
}

type AssetRepairRepository struct {
	pool *pgxpool.Pool
}

func NewAssetRepairRepository(pool *pgxpool.Pool) repositories.AssetRepair {
	return &AssetRepairRepository{pool: pool}
}

func (r *AssetRepairRepository) Create(ctx context.Context, repair *entities.AssetRepair) error {
	if repair == nil {
		return errors.New("nil asset repair")
	}
	attachments, err := documentAttachmentsValue(repair.EvidenceAttachments)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO asset_repairs (
			id, no, asset_id, requester_id, org_node_id, problem, vendor,
			estimated_cost_cents, actual_cost_cents, evidence_attachments,
			status, prior_asset_status, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`, repair.ID, repair.No, repair.AssetID, repair.RequesterID, repair.OrgNodeID, repair.Problem, repair.Vendor, repair.EstimatedCostCents, repair.ActualCostCents, attachments, repair.Status, repair.PriorAssetStatus, repair.CreatedAt, repair.UpdatedAt)
	return err
}

func (r *AssetRepairRepository) Update(ctx context.Context, repair *entities.AssetRepair) error {
	if repair == nil {
		return errors.New("nil asset repair")
	}
	attachments, err := documentAttachmentsValue(repair.EvidenceAttachments)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		UPDATE asset_repairs
		SET no = $2,
		    asset_id = $3,
		    requester_id = $4,
		    org_node_id = $5,
		    problem = $6,
		    vendor = $7,
		    estimated_cost_cents = $8,
		    actual_cost_cents = $9,
		    evidence_attachments = $10,
		    status = $11,
		    prior_asset_status = $12,
		    created_at = $13,
		    updated_at = $14
		WHERE id = $1
	`, repair.ID, repair.No, repair.AssetID, repair.RequesterID, repair.OrgNodeID, repair.Problem, repair.Vendor, repair.EstimatedCostCents, repair.ActualCostCents, attachments, repair.Status, repair.PriorAssetStatus, repair.CreatedAt, repair.UpdatedAt)
	return err
}

func (r *AssetRepairRepository) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetRepair, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	query := assetRepairSelectSQL() + `
		JOIN assets ON assets.id = asset_repairs.asset_id
		WHERE asset_repairs.id = $1
	`
	args := []any{id}
	var blocked bool
	query, args, blocked = appendAssetScopeSQL(query, args, actor, "assets.store_id", "assets.org_node_id")
	if blocked {
		return nil, nil
	}

	var item entities.AssetRepair
	if err := scanAssetRepair(r.pool.QueryRow(ctx, query, args...), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *AssetRepairRepository) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetRepair, error) {
	if limit <= 0 {
		limit = 100
	}
	query := assetRepairSelectSQL() + `
		JOIN assets ON assets.id = asset_repairs.asset_id
		WHERE 1 = 1
	`
	args := make([]any, 0, 4)
	var blocked bool
	query, args, blocked = appendAssetScopeSQL(query, args, actor, "assets.store_id", "assets.org_node_id")
	if blocked {
		return []entities.AssetRepair{}, nil
	}
	query, args = appendAssetStatusSQL(query, args, "asset_repairs.status", status)
	args = append(args, limit)
	query += " ORDER BY asset_repairs.created_at DESC LIMIT $" + itoa(len(args))
	return listAssetRepairs(ctx, r.pool, query, args...)
}

type AssetScrapRepository struct {
	pool *pgxpool.Pool
}

func NewAssetScrapRepository(pool *pgxpool.Pool) repositories.AssetScrap {
	return &AssetScrapRepository{pool: pool}
}

func (r *AssetScrapRepository) Create(ctx context.Context, scrap *entities.AssetScrap) error {
	if scrap == nil {
		return errors.New("nil asset scrap")
	}
	attachments, err := documentAttachmentsValue(scrap.EvidenceAttachments)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO asset_scraps (
			id, no, asset_id, requester_id, org_node_id, reason,
			residual_value_cents, evidence_attachments, status, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, scrap.ID, scrap.No, scrap.AssetID, scrap.RequesterID, scrap.OrgNodeID, scrap.Reason, scrap.ResidualValueCents, attachments, scrap.Status, scrap.CreatedAt, scrap.UpdatedAt)
	return err
}

func (r *AssetScrapRepository) Update(ctx context.Context, scrap *entities.AssetScrap) error {
	if scrap == nil {
		return errors.New("nil asset scrap")
	}
	attachments, err := documentAttachmentsValue(scrap.EvidenceAttachments)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		UPDATE asset_scraps
		SET no = $2,
		    asset_id = $3,
		    requester_id = $4,
		    org_node_id = $5,
		    reason = $6,
		    residual_value_cents = $7,
		    evidence_attachments = $8,
		    status = $9,
		    created_at = $10,
		    updated_at = $11
		WHERE id = $1
	`, scrap.ID, scrap.No, scrap.AssetID, scrap.RequesterID, scrap.OrgNodeID, scrap.Reason, scrap.ResidualValueCents, attachments, scrap.Status, scrap.CreatedAt, scrap.UpdatedAt)
	return err
}

func (r *AssetScrapRepository) GetByID(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.AssetScrap, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	query := assetScrapSelectSQL() + `
		JOIN assets ON assets.id = asset_scraps.asset_id
		WHERE asset_scraps.id = $1
	`
	args := []any{id}
	var blocked bool
	query, args, blocked = appendAssetScopeSQL(query, args, actor, "assets.store_id", "assets.org_node_id")
	if blocked {
		return nil, nil
	}

	var item entities.AssetScrap
	if err := scanAssetScrap(r.pool.QueryRow(ctx, query, args...), &item); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *AssetScrapRepository) List(ctx context.Context, actor *authdomain.ActorScope, status string, limit int) ([]entities.AssetScrap, error) {
	if limit <= 0 {
		limit = 100
	}
	query := assetScrapSelectSQL() + `
		JOIN assets ON assets.id = asset_scraps.asset_id
		WHERE 1 = 1
	`
	args := make([]any, 0, 4)
	var blocked bool
	query, args, blocked = appendAssetScopeSQL(query, args, actor, "assets.store_id", "assets.org_node_id")
	if blocked {
		return []entities.AssetScrap{}, nil
	}
	query, args = appendAssetStatusSQL(query, args, "asset_scraps.status", status)
	args = append(args, limit)
	query += " ORDER BY asset_scraps.created_at DESC LIMIT $" + itoa(len(args))
	return listAssetScraps(ctx, r.pool, query, args...)
}

func assetCategorySelectSQL() string {
	return `
		SELECT id, parent_id, code, name, path, depth, status, created_at, updated_at
		FROM asset_categories
	`
}

func assetSelectSQL() string {
	return `
		SELECT id, code, name, category_id, org_node_id, store_id, holder_user_id,
		       status, purchase_date, purchase_cost_cents, supplier_id, warranty_until,
		       spec_json, remark, photo_attachments, created_at, updated_at
		FROM assets
	`
}

func assetEventSelectSQL() string {
	return `
		SELECT asset_events.id, asset_events.asset_id, asset_events.event_type,
		       asset_events.from_status, asset_events.to_status, asset_events.actor_user_id,
		       asset_events.biz_ref_type, asset_events.biz_ref_id, asset_events.payload_json,
		       asset_events.occurred_at
		FROM asset_events
	`
}

func assetClaimSelectSQL() string {
	return `
		SELECT asset_claims.id, asset_claims.no, asset_claims.asset_id,
		       asset_claims.requester_id, asset_claims.org_node_id,
		       asset_claims.expected_return_date, asset_claims.purpose,
		       asset_claims.evidence_attachments, asset_claims.status,
		       asset_claims.created_at, asset_claims.updated_at
		FROM asset_claims
	`
}

func assetRepairSelectSQL() string {
	return `
		SELECT asset_repairs.id, asset_repairs.no, asset_repairs.asset_id,
		       asset_repairs.requester_id, asset_repairs.org_node_id,
		       asset_repairs.problem, asset_repairs.vendor,
		       asset_repairs.estimated_cost_cents, asset_repairs.actual_cost_cents,
		       asset_repairs.evidence_attachments, asset_repairs.status,
		       asset_repairs.prior_asset_status, asset_repairs.created_at,
		       asset_repairs.updated_at
		FROM asset_repairs
	`
}

func assetScrapSelectSQL() string {
	return `
		SELECT asset_scraps.id, asset_scraps.no, asset_scraps.asset_id,
		       asset_scraps.requester_id, asset_scraps.org_node_id,
		       asset_scraps.reason, asset_scraps.residual_value_cents,
		       asset_scraps.evidence_attachments, asset_scraps.status,
		       asset_scraps.created_at, asset_scraps.updated_at
		FROM asset_scraps
	`
}

func scanAssetCategory(row repositories.Row, item *entities.AssetCategory) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&item.ID,
		&item.ParentID,
		&item.Code,
		&item.Name,
		&item.Path,
		&item.Depth,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
}

func scanAsset(row repositories.Row, item *entities.Asset) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&item.ID,
		&item.Code,
		&item.Name,
		&item.CategoryID,
		&item.OrgNodeID,
		&item.StoreID,
		&item.HolderUserID,
		&item.Status,
		&item.PurchaseDate,
		&item.PurchaseCostCents,
		&item.SupplierID,
		&item.WarrantyUntil,
		&item.SpecJSON,
		&item.Remark,
		&item.PhotoAttachments,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
}

func scanAssetEvent(row repositories.Row, item *entities.AssetEvent) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&item.ID,
		&item.AssetID,
		&item.EventType,
		&item.FromStatus,
		&item.ToStatus,
		&item.ActorUserID,
		&item.BizRefType,
		&item.BizRefID,
		&item.PayloadJSON,
		&item.OccurredAt,
	)
}

func scanAssetClaim(row repositories.Row, item *entities.AssetClaim) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&item.ID,
		&item.No,
		&item.AssetID,
		&item.RequesterID,
		&item.OrgNodeID,
		&item.ExpectedReturnDate,
		&item.Purpose,
		&item.EvidenceAttachments,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
}

func scanAssetRepair(row repositories.Row, item *entities.AssetRepair) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&item.ID,
		&item.No,
		&item.AssetID,
		&item.RequesterID,
		&item.OrgNodeID,
		&item.Problem,
		&item.Vendor,
		&item.EstimatedCostCents,
		&item.ActualCostCents,
		&item.EvidenceAttachments,
		&item.Status,
		&item.PriorAssetStatus,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
}

func scanAssetScrap(row repositories.Row, item *entities.AssetScrap) error {
	if row == nil {
		return errors.New("nil row")
	}
	return row.Scan(
		&item.ID,
		&item.No,
		&item.AssetID,
		&item.RequesterID,
		&item.OrgNodeID,
		&item.Reason,
		&item.ResidualValueCents,
		&item.EvidenceAttachments,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
}

func listAssetClaims(ctx context.Context, pool *pgxpool.Pool, query string, args ...any) ([]entities.AssetClaim, error) {
	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.AssetClaim, 0)
	for rows.Next() {
		var item entities.AssetClaim
		if err := scanAssetClaim(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func listAssetRepairs(ctx context.Context, pool *pgxpool.Pool, query string, args ...any) ([]entities.AssetRepair, error) {
	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.AssetRepair, 0)
	for rows.Next() {
		var item entities.AssetRepair
		if err := scanAssetRepair(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func listAssetScraps(ctx context.Context, pool *pgxpool.Pool, query string, args ...any) ([]entities.AssetScrap, error) {
	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.AssetScrap, 0)
	for rows.Next() {
		var item entities.AssetScrap
		if err := scanAssetScrap(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func appendAssetStatusSQL(query string, args []any, column string, status string) (string, []any) {
	if status = strings.TrimSpace(status); status == "" {
		return query, args
	}
	args = append(args, status)
	query += " AND " + strings.TrimSpace(column) + " = $" + itoa(len(args))
	return query, args
}

func appendAssetScopeSQL(query string, args []any, actor *authdomain.ActorScope, storeColumn, orgColumn string) (string, []any, bool) {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return query, args, false
	}
	storeColumn = strings.TrimSpace(storeColumn)
	orgColumn = strings.TrimSpace(orgColumn)
	storeIDs := trimmedStrings(actor.StoreIDs)
	orgNodeIDs := trimmedStrings(actor.OrgNodeIDs)
	hasStores := len(storeIDs) > 0 && storeColumn != ""
	hasOrgs := len(orgNodeIDs) > 0 && orgColumn != ""

	switch {
	case hasStores && hasOrgs:
		args = append(args, storeIDs)
		storePlaceholder := "$" + itoa(len(args))
		args = append(args, orgNodeIDs)
		orgPlaceholder := "$" + itoa(len(args))
		query += " AND (" + storeColumn + " = ANY(" + storePlaceholder + "::text[]) OR ((" + storeColumn + " IS NULL OR " + storeColumn + " = '') AND " + orgColumn + " = ANY(" + orgPlaceholder + "::text[])))"
	case hasStores:
		args = append(args, storeIDs)
		query += " AND " + storeColumn + " = ANY($" + itoa(len(args)) + "::text[])"
	case hasOrgs:
		args = append(args, orgNodeIDs)
		query += " AND " + orgColumn + " = ANY($" + itoa(len(args)) + "::text[])"
	default:
		return query, args, true
	}
	return query, args, false
}
