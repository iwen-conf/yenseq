package bi

import (
	"context"
	"fmt"
	"sort"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/infrastructure/support/scopes"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

type aggRow struct {
	Key        string
	Label      string
	Bucket     string
	ValueCents int64
	Qty        int64
	Count      int64
}

func NewService(db *gorm.DB) Contract {
	return &Service{db: db}
}

func (s *Service) Sales(ctx context.Context, actor *authdomain.ActorScope, params QueryParams) (*SeriesResponse, error) {
	base := s.db.WithContext(ctx).Table("sales_outbounds AS so").
		Joins("JOIN sales_outbound_lines sol ON sol.sales_outbound_id = so.id").
		Where("so.status = ?", "COMPLETED").
		Where("so.occurred_at >= ? AND so.occurred_at < ?", params.From, params.To)
	base = base.Scopes(scopes.ApplyStoreScope(actor, "so.store_id"))
	rows, err := s.runAggregation(base, "sales", params)
	if err != nil {
		return nil, err
	}
	return buildResponse(actor, params, rows), nil
}

func (s *Service) Purchase(ctx context.Context, actor *authdomain.ActorScope, params QueryParams) (*SeriesResponse, error) {
	base := s.db.WithContext(ctx).Table("purchase_inbounds AS pi").
		Joins("JOIN purchase_inbound_lines pil ON pil.purchase_inbound_id = pi.id").
		Where("pi.status = ?", "COMPLETED").
		Where("pi.occurred_at >= ? AND pi.occurred_at < ?", params.From, params.To)
	base = base.Scopes(scopes.ApplyStoreScope(actor, "pi.store_id"))
	rows, err := s.runAggregation(base, "purchase", params)
	if err != nil {
		return nil, err
	}
	return buildResponse(actor, params, rows), nil
}

func (s *Service) Inventory(ctx context.Context, actor *authdomain.ActorScope, params QueryParams) (*SeriesResponse, error) {
	base := s.db.WithContext(ctx).Table("stock_movements AS sm").
		Where("sm.occurred_at >= ? AND sm.occurred_at < ?", params.From, params.To)
	base = base.Scopes(scopes.ApplyStoreScope(actor, "sm.store_id"))
	rows, err := s.runInventoryAggregation(base, params)
	if err != nil {
		return nil, err
	}
	return buildResponse(actor, params, rows), nil
}

func (s *Service) runAggregation(base *gorm.DB, domain string, params QueryParams) ([]aggRow, error) {
	query := base
	selectSQL := ""
	groupSQL := ""
	orderSQL := ""

	switch params.GroupBy {
	case GroupByStore:
		query = query.Joins("LEFT JOIN stores s ON s.id = " + domainAlias(domain) + ".store_id")
		selectSQL = "COALESCE(" + domainAlias(domain) + ".store_id, '') AS key, COALESCE(s.contact, " + domainAlias(domain) + ".store_id, '未绑定门店') AS label, '' AS bucket, SUM(" + lineAlias(domain) + ".line_total_cents) AS value_cents, SUM(" + lineAlias(domain) + ".qty) AS qty, COUNT(DISTINCT " + domainAlias(domain) + ".id) AS count"
		groupSQL = domainAlias(domain) + ".store_id, s.contact"
		orderSQL = "value_cents DESC, key ASC"
	case GroupByRegion:
		query = query.Joins("LEFT JOIN org_nodes org ON org.id = " + domainAlias(domain) + ".org_node_id")
		selectSQL = "COALESCE(org.parent_id, " + domainAlias(domain) + ".org_node_id, '') AS key, COALESCE(org.name, '未绑定区域') AS label, '' AS bucket, SUM(" + lineAlias(domain) + ".line_total_cents) AS value_cents, SUM(" + lineAlias(domain) + ".qty) AS qty, COUNT(DISTINCT " + domainAlias(domain) + ".id) AS count"
		groupSQL = "COALESCE(org.parent_id, " + domainAlias(domain) + ".org_node_id, ''), org.name"
		orderSQL = "value_cents DESC, key ASC"
	case GroupByTime:
		bucketExpr := bucketExpression(domainAlias(domain)+".occurred_at", params.Bucket)
		selectSQL = bucketExpr + " AS key, " + bucketExpr + " AS label, " + bucketExpr + " AS bucket, SUM(" + lineAlias(domain) + ".line_total_cents) AS value_cents, SUM(" + lineAlias(domain) + ".qty) AS qty, COUNT(DISTINCT " + domainAlias(domain) + ".id) AS count"
		groupSQL = bucketExpr
		orderSQL = "bucket ASC"
	case GroupByProduct:
		query = query.Joins("LEFT JOIN products p ON p.id = " + lineAlias(domain) + ".product_id")
		selectSQL = lineAlias(domain) + ".product_id AS key, COALESCE(p.name, " + lineAlias(domain) + ".product_name, '未命名商品') AS label, '' AS bucket, SUM(" + lineAlias(domain) + ".line_total_cents) AS value_cents, SUM(" + lineAlias(domain) + ".qty) AS qty, COUNT(DISTINCT " + domainAlias(domain) + ".id) AS count"
		groupSQL = lineAlias(domain) + ".product_id, p.name, " + lineAlias(domain) + ".product_name"
		orderSQL = "value_cents DESC, key ASC"
	case GroupByCategory:
		query = query.Joins("LEFT JOIN products p ON p.id = " + lineAlias(domain) + ".product_id").
			Joins("LEFT JOIN product_categories pc ON pc.id = p.category_id")
		selectSQL = "COALESCE(pc.id, '') AS key, COALESCE(pc.name, p.category_name, '未分类') AS label, '' AS bucket, SUM(" + lineAlias(domain) + ".line_total_cents) AS value_cents, SUM(" + lineAlias(domain) + ".qty) AS qty, COUNT(DISTINCT " + domainAlias(domain) + ".id) AS count"
		groupSQL = "pc.id, pc.name, p.category_name"
		orderSQL = "value_cents DESC, label ASC"
	case GroupBySupplier:
		if domain != "purchase" {
			return nil, fmt.Errorf("UNSUPPORTED_DIMENSION")
		}
		selectSQL = domainAlias(domain) + ".supplier_id AS key, " + domainAlias(domain) + ".supplier_name AS label, '' AS bucket, SUM(" + lineAlias(domain) + ".line_total_cents) AS value_cents, SUM(" + lineAlias(domain) + ".qty) AS qty, COUNT(DISTINCT " + domainAlias(domain) + ".id) AS count"
		groupSQL = domainAlias(domain) + ".supplier_id, " + domainAlias(domain) + ".supplier_name"
		orderSQL = "value_cents DESC, key ASC"
	case GroupByCustomer:
		if domain != "sales" {
			return nil, fmt.Errorf("UNSUPPORTED_DIMENSION")
		}
		selectSQL = domainAlias(domain) + ".customer_id AS key, " + domainAlias(domain) + ".customer_name AS label, '' AS bucket, SUM(" + lineAlias(domain) + ".line_total_cents) AS value_cents, SUM(" + lineAlias(domain) + ".qty) AS qty, COUNT(DISTINCT " + domainAlias(domain) + ".id) AS count"
		groupSQL = domainAlias(domain) + ".customer_id, " + domainAlias(domain) + ".customer_name"
		orderSQL = "value_cents DESC, key ASC"
	default:
		return nil, fmt.Errorf("UNSUPPORTED_DIMENSION")
	}

	var rows []aggRow
	if err := query.Select(selectSQL).Group(groupSQL).Order(orderSQL).Scan(&rows).Error; err != nil {
		return nil, err
	}
	normalizeRows(rows)
	return rows, nil
}

func (s *Service) runInventoryAggregation(base *gorm.DB, params QueryParams) ([]aggRow, error) {
	query := base
	selectSQL := ""
	groupSQL := ""
	orderSQL := ""

	switch params.GroupBy {
	case GroupByStore:
		query = query.Joins("LEFT JOIN stores s ON s.id = sm.store_id")
		selectSQL = "COALESCE(sm.store_id, '') AS key, COALESCE(s.contact, sm.store_id, '未绑定门店') AS label, '' AS bucket, SUM(sm.qty_delta * sm.unit_cost_cents) AS value_cents, SUM(sm.qty_delta) AS qty, COUNT(*) AS count"
		groupSQL = "sm.store_id, s.contact"
		orderSQL = "qty DESC, key ASC"
	case GroupByRegion:
		query = query.Joins("LEFT JOIN org_nodes org ON org.id = sm.org_node_id")
		selectSQL = "COALESCE(org.parent_id, sm.org_node_id, '') AS key, COALESCE(org.name, '未绑定区域') AS label, '' AS bucket, SUM(sm.qty_delta * sm.unit_cost_cents) AS value_cents, SUM(sm.qty_delta) AS qty, COUNT(*) AS count"
		groupSQL = "COALESCE(org.parent_id, sm.org_node_id, ''), org.name"
		orderSQL = "qty DESC, key ASC"
	case GroupByProduct:
		query = query.Joins("LEFT JOIN products p ON p.id = sm.product_id")
		selectSQL = "sm.product_id AS key, COALESCE(p.name, '未命名商品') AS label, '' AS bucket, SUM(sm.qty_delta * sm.unit_cost_cents) AS value_cents, SUM(sm.qty_delta) AS qty, COUNT(*) AS count"
		groupSQL = "sm.product_id, p.name"
		orderSQL = "qty DESC, key ASC"
	case GroupByCategory:
		query = query.Joins("LEFT JOIN products p ON p.id = sm.product_id").
			Joins("LEFT JOIN product_categories pc ON pc.id = p.category_id")
		selectSQL = "COALESCE(pc.id, '') AS key, COALESCE(pc.name, p.category_name, '未分类') AS label, '' AS bucket, SUM(sm.qty_delta * sm.unit_cost_cents) AS value_cents, SUM(sm.qty_delta) AS qty, COUNT(*) AS count"
		groupSQL = "pc.id, pc.name, p.category_name"
		orderSQL = "qty DESC, label ASC"
	default:
		return nil, fmt.Errorf("UNSUPPORTED_DIMENSION")
	}

	var rows []aggRow
	if err := query.Select(selectSQL).Group(groupSQL).Order(orderSQL).Scan(&rows).Error; err != nil {
		return nil, err
	}
	normalizeRows(rows)
	return rows, nil
}

func buildResponse(actor *authdomain.ActorScope, params QueryParams, rows []aggRow) *SeriesResponse {
	response := &SeriesResponse{
		GroupBy: params.GroupBy,
		Bucket:  params.Bucket,
		From:    params.From,
		To:      params.To,
		Series:  make([]SeriesPoint, 0, len(rows)),
	}
	if actor != nil {
		response.ScopeMode = string(actor.Mode)
		response.StoreIDs = actor.StoreIDs
		response.OrgNodeIDs = actor.OrgNodeIDs
	}
	for _, row := range rows {
		point := SeriesPoint{
			Key:        row.Key,
			Label:      row.Label,
			ValueCents: row.ValueCents,
			Qty:        row.Qty,
			Count:      row.Count,
		}
		if row.Bucket != "" {
			if ts, err := time.Parse(time.RFC3339, row.Bucket); err == nil {
				point.Bucket = &ts
			}
		}
		response.Series = append(response.Series, point)
	}
	return response
}

func normalizeRows(rows []aggRow) {
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Bucket != rows[j].Bucket {
			return rows[i].Bucket < rows[j].Bucket
		}
		if rows[i].ValueCents != rows[j].ValueCents {
			return rows[i].ValueCents > rows[j].ValueCents
		}
		if rows[i].Qty != rows[j].Qty {
			return rows[i].Qty > rows[j].Qty
		}
		return rows[i].Key < rows[j].Key
	})
}

func bucketExpression(column string, bucket string) string {
	switch bucket {
	case BucketWeek:
		return "strftime('%Y-%m-%dT00:00:00Z', date(" + column + ", 'weekday 1', '-7 days'))"
	case BucketMonth:
		return "strftime('%Y-%m-01T00:00:00Z', " + column + ")"
	default:
		return "strftime('%Y-%m-%dT00:00:00Z', " + column + ")"
	}
}

func domainAlias(domain string) string {
	switch domain {
	case "purchase":
		return "pi"
	default:
		return "so"
	}
}

func lineAlias(domain string) string {
	switch domain {
	case "purchase":
		return "pil"
	default:
		return "sol"
	}
}
