package controllers

import (
	"fmt"
	"sort"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/infrastructure/persistence/scopes"
	"cloudpsi-backend/internal/interfaces/rest/dto/responses"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	biGroupByStore    = "store"
	biGroupByRegion   = "region"
	biGroupByTime     = "time"
	biGroupByProduct  = "product"
	biGroupByCategory = "category"
	biGroupBySupplier = "supplier"
	biGroupByCustomer = "customer"

	biBucketDay   = "day"
	biBucketWeek  = "week"
	biBucketMonth = "month"
)

type biSeriesPoint struct {
	Key        string     `json:"key"`
	Label      string     `json:"label"`
	Bucket     *time.Time `json:"bucket,omitempty"`
	ValueCents int64      `json:"value_cents,omitempty"`
	Qty        int64      `json:"qty,omitempty"`
	Count      int64      `json:"count,omitempty"`
}

type biSeriesResponse struct {
	GroupBy    string          `json:"group_by"`
	Bucket     string          `json:"bucket,omitempty"`
	From       time.Time       `json:"from"`
	To         time.Time       `json:"to"`
	Series     []biSeriesPoint `json:"series"`
	ScopeMode  string          `json:"scope_mode"`
	StoreIDs   []string        `json:"store_ids,omitempty"`
	OrgNodeIDs []string        `json:"org_node_ids,omitempty"`
}

type biQueryParams struct {
	GroupBy string
	Bucket  string
	From    time.Time
	To      time.Time
}

type biAggRow struct {
	Key        string
	Label      string
	Bucket     string
	ValueCents int64
	Qty        int64
	Count      int64
}

func (c *Controllers) GetBISales(ctx *gin.Context) {
	actor := actorScopeFromGin(ctx)
	params, err := parseBIQueryParams(ctx, true, []string{
		biGroupByStore,
		biGroupByRegion,
		biGroupByTime,
		biGroupByProduct,
		biGroupByCategory,
		biGroupByCustomer,
	})
	if err != nil {
		responses.BadRequest(ctx, err.Error(), "参数不合法")
		return
	}

	rows, err := c.queryBISales(ctx, actor, params)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, buildBIResponse(actor, params, rows))
}

func (c *Controllers) GetBIPurchase(ctx *gin.Context) {
	actor := actorScopeFromGin(ctx)
	params, err := parseBIQueryParams(ctx, true, []string{
		biGroupByStore,
		biGroupByRegion,
		biGroupByTime,
		biGroupByProduct,
		biGroupByCategory,
		biGroupBySupplier,
	})
	if err != nil {
		responses.BadRequest(ctx, err.Error(), "参数不合法")
		return
	}

	rows, err := c.queryBIPurchase(ctx, actor, params)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, buildBIResponse(actor, params, rows))
}

func (c *Controllers) GetBIInventory(ctx *gin.Context) {
	actor := actorScopeFromGin(ctx)
	params, err := parseBIQueryParams(ctx, false, []string{
		biGroupByStore,
		biGroupByRegion,
		biGroupByProduct,
		biGroupByCategory,
	})
	if err != nil {
		responses.BadRequest(ctx, err.Error(), "参数不合法")
		return
	}

	rows, err := c.queryBIInventory(ctx, actor, params)
	if err != nil {
		responses.InternalServerError(ctx, "INTERNAL_SERVER_ERROR", "服务器内部错误")
		return
	}
	responses.Success(ctx, buildBIResponse(actor, params, rows))
}

func parseBIQueryParams(ctx *gin.Context, allowBucket bool, supported []string) (*biQueryParams, error) {
	groupBy := strings.TrimSpace(ctx.Query("group_by"))
	if groupBy == "" {
		groupBy = biGroupByTime
	}
	if !containsString(supported, groupBy) {
		return nil, fmt.Errorf("UNSUPPORTED_DIMENSION")
	}

	bucket := strings.TrimSpace(ctx.Query("bucket"))
	if allowBucket {
		if groupBy == biGroupByTime {
			if bucket == "" {
				bucket = biBucketDay
			}
			if bucket != biBucketDay && bucket != biBucketWeek && bucket != biBucketMonth {
				return nil, fmt.Errorf("UNSUPPORTED_BUCKET")
			}
		} else {
			bucket = ""
		}
	}

	now := time.Now().UTC()
	from := parseTimeQuery(ctx.Query("from"))
	to := parseTimeQuery(ctx.Query("to"))
	if from.IsZero() {
		from = now.AddDate(0, 0, -30)
	}
	if to.IsZero() {
		to = now
	}
	from = from.UTC()
	to = to.UTC()
	if !to.After(from) {
		return nil, fmt.Errorf("INVALID_TIME_RANGE")
	}

	return &biQueryParams{
		GroupBy: groupBy,
		Bucket:  bucket,
		From:    from,
		To:      to,
	}, nil
}

func parseTimeQuery(raw string) time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}
	}
	if ts, err := time.Parse(time.RFC3339, raw); err == nil {
		return ts
	}
	if ts, err := time.Parse("2006-01-02", raw); err == nil {
		return ts
	}
	return time.Time{}
}

func buildBIResponse(actor *authdomain.ActorScope, params *biQueryParams, rows []biAggRow) biSeriesResponse {
	response := biSeriesResponse{
		GroupBy: params.GroupBy,
		Bucket:  params.Bucket,
		From:    params.From,
		To:      params.To,
		Series:  make([]biSeriesPoint, 0, len(rows)),
	}
	if actor != nil {
		response.ScopeMode = string(actor.Mode)
		response.StoreIDs = actor.StoreIDs
		response.OrgNodeIDs = actor.OrgNodeIDs
	}
	for _, row := range rows {
		point := biSeriesPoint{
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

func (c *Controllers) queryBISales(ctx *gin.Context, actor *authdomain.ActorScope, params *biQueryParams) ([]biAggRow, error) {
	base := c.db.WithContext(ctx).Table("sales_outbounds AS so").
		Joins("JOIN sales_outbound_lines sol ON sol.sales_outbound_id = so.id").
		Where("so.status = ?", "COMPLETED").
		Where("so.occurred_at >= ? AND so.occurred_at < ?", params.From, params.To)
	base = base.Scopes(scopes.ApplyStoreScope(actor, "so.store_id"))
	return c.runBIAggregation(base, "sales", params)
}

func (c *Controllers) queryBIPurchase(ctx *gin.Context, actor *authdomain.ActorScope, params *biQueryParams) ([]biAggRow, error) {
	base := c.db.WithContext(ctx).Table("purchase_inbounds AS pi").
		Joins("JOIN purchase_inbound_lines pil ON pil.purchase_inbound_id = pi.id").
		Where("pi.status = ?", "COMPLETED").
		Where("pi.occurred_at >= ? AND pi.occurred_at < ?", params.From, params.To)
	base = base.Scopes(scopes.ApplyStoreScope(actor, "pi.store_id"))
	return c.runBIAggregation(base, "purchase", params)
}

func (c *Controllers) queryBIInventory(ctx *gin.Context, actor *authdomain.ActorScope, params *biQueryParams) ([]biAggRow, error) {
	base := c.db.WithContext(ctx).Table("stock_movements AS sm").
		Where("sm.occurred_at >= ? AND sm.occurred_at < ?", params.From, params.To)
	base = base.Scopes(scopes.ApplyStoreScope(actor, "sm.store_id"))
	return c.runBIInventoryAggregation(base, params)
}

func (c *Controllers) runBIAggregation(base *gorm.DB, domain string, params *biQueryParams) ([]biAggRow, error) {
	query := base
	selectSQL := ""
	groupSQL := ""
	orderSQL := ""

	switch params.GroupBy {
	case biGroupByStore:
		query = query.Joins("LEFT JOIN stores s ON s.id = " + domainAlias(domain) + ".store_id")
		selectSQL = "COALESCE(" + domainAlias(domain) + ".store_id, '') AS key, COALESCE(s.contact, " + domainAlias(domain) + ".store_id, '未绑定门店') AS label, '' AS bucket, SUM(" + lineAlias(domain) + ".line_total_cents) AS value_cents, SUM(" + lineAlias(domain) + ".qty) AS qty, COUNT(DISTINCT " + domainAlias(domain) + ".id) AS count"
		groupSQL = domainAlias(domain) + ".store_id, s.contact"
		orderSQL = "value_cents DESC, key ASC"
	case biGroupByRegion:
		query = query.Joins("LEFT JOIN org_nodes org ON org.id = " + domainAlias(domain) + ".org_node_id")
		selectSQL = "COALESCE(org.parent_id, " + domainAlias(domain) + ".org_node_id, '') AS key, COALESCE(org.name, '未绑定区域') AS label, '' AS bucket, SUM(" + lineAlias(domain) + ".line_total_cents) AS value_cents, SUM(" + lineAlias(domain) + ".qty) AS qty, COUNT(DISTINCT " + domainAlias(domain) + ".id) AS count"
		groupSQL = "COALESCE(org.parent_id, " + domainAlias(domain) + ".org_node_id, ''), org.name"
		orderSQL = "value_cents DESC, key ASC"
	case biGroupByTime:
		bucketExpr := bucketExpression(domainAlias(domain)+".occurred_at", params.Bucket)
		selectSQL = bucketExpr + " AS key, " + bucketExpr + " AS label, " + bucketExpr + " AS bucket, SUM(" + lineAlias(domain) + ".line_total_cents) AS value_cents, SUM(" + lineAlias(domain) + ".qty) AS qty, COUNT(DISTINCT " + domainAlias(domain) + ".id) AS count"
		groupSQL = bucketExpr
		orderSQL = "bucket ASC"
	case biGroupByProduct:
		query = query.Joins("LEFT JOIN products p ON p.id = " + lineAlias(domain) + ".product_id")
		selectSQL = lineAlias(domain) + ".product_id AS key, COALESCE(p.name, " + lineAlias(domain) + ".product_name, '未命名商品') AS label, '' AS bucket, SUM(" + lineAlias(domain) + ".line_total_cents) AS value_cents, SUM(" + lineAlias(domain) + ".qty) AS qty, COUNT(DISTINCT " + domainAlias(domain) + ".id) AS count"
		groupSQL = lineAlias(domain) + ".product_id, p.name, " + lineAlias(domain) + ".product_name"
		orderSQL = "value_cents DESC, key ASC"
	case biGroupByCategory:
		query = query.Joins("LEFT JOIN products p ON p.id = " + lineAlias(domain) + ".product_id").
			Joins("LEFT JOIN product_categories pc ON pc.id = p.category_id")
		selectSQL = "COALESCE(pc.id, '') AS key, COALESCE(pc.name, p.category_name, '未分类') AS label, '' AS bucket, SUM(" + lineAlias(domain) + ".line_total_cents) AS value_cents, SUM(" + lineAlias(domain) + ".qty) AS qty, COUNT(DISTINCT " + domainAlias(domain) + ".id) AS count"
		groupSQL = "pc.id, pc.name, p.category_name"
		orderSQL = "value_cents DESC, label ASC"
	case biGroupBySupplier:
		if domain != "purchase" {
			return nil, fmt.Errorf("UNSUPPORTED_DIMENSION")
		}
		selectSQL = domainAlias(domain) + ".supplier_id AS key, " + domainAlias(domain) + ".supplier_name AS label, '' AS bucket, SUM(" + lineAlias(domain) + ".line_total_cents) AS value_cents, SUM(" + lineAlias(domain) + ".qty) AS qty, COUNT(DISTINCT " + domainAlias(domain) + ".id) AS count"
		groupSQL = domainAlias(domain) + ".supplier_id, " + domainAlias(domain) + ".supplier_name"
		orderSQL = "value_cents DESC, key ASC"
	case biGroupByCustomer:
		if domain != "sales" {
			return nil, fmt.Errorf("UNSUPPORTED_DIMENSION")
		}
		selectSQL = domainAlias(domain) + ".customer_id AS key, " + domainAlias(domain) + ".customer_name AS label, '' AS bucket, SUM(" + lineAlias(domain) + ".line_total_cents) AS value_cents, SUM(" + lineAlias(domain) + ".qty) AS qty, COUNT(DISTINCT " + domainAlias(domain) + ".id) AS count"
		groupSQL = domainAlias(domain) + ".customer_id, " + domainAlias(domain) + ".customer_name"
		orderSQL = "value_cents DESC, key ASC"
	default:
		return nil, fmt.Errorf("UNSUPPORTED_DIMENSION")
	}

	var rows []biAggRow
	if err := query.Select(selectSQL).Group(groupSQL).Order(orderSQL).Scan(&rows).Error; err != nil {
		return nil, err
	}
	normalizeBIRows(rows)
	return rows, nil
}

func (c *Controllers) runBIInventoryAggregation(base *gorm.DB, params *biQueryParams) ([]biAggRow, error) {
	query := base
	selectSQL := ""
	groupSQL := ""
	orderSQL := ""

	switch params.GroupBy {
	case biGroupByStore:
		query = query.Joins("LEFT JOIN stores s ON s.id = sm.store_id")
		selectSQL = "COALESCE(sm.store_id, '') AS key, COALESCE(s.contact, sm.store_id, '未绑定门店') AS label, '' AS bucket, SUM(sm.qty_delta * sm.unit_cost_cents) AS value_cents, SUM(sm.qty_delta) AS qty, COUNT(*) AS count"
		groupSQL = "sm.store_id, s.contact"
		orderSQL = "qty DESC, key ASC"
	case biGroupByRegion:
		query = query.Joins("LEFT JOIN org_nodes org ON org.id = sm.org_node_id")
		selectSQL = "COALESCE(org.parent_id, sm.org_node_id, '') AS key, COALESCE(org.name, '未绑定区域') AS label, '' AS bucket, SUM(sm.qty_delta * sm.unit_cost_cents) AS value_cents, SUM(sm.qty_delta) AS qty, COUNT(*) AS count"
		groupSQL = "COALESCE(org.parent_id, sm.org_node_id, ''), org.name"
		orderSQL = "qty DESC, key ASC"
	case biGroupByProduct:
		query = query.Joins("LEFT JOIN products p ON p.id = sm.product_id")
		selectSQL = "sm.product_id AS key, COALESCE(p.name, '未命名商品') AS label, '' AS bucket, SUM(sm.qty_delta * sm.unit_cost_cents) AS value_cents, SUM(sm.qty_delta) AS qty, COUNT(*) AS count"
		groupSQL = "sm.product_id, p.name"
		orderSQL = "qty DESC, key ASC"
	case biGroupByCategory:
		query = query.Joins("LEFT JOIN products p ON p.id = sm.product_id").
			Joins("LEFT JOIN product_categories pc ON pc.id = p.category_id")
		selectSQL = "COALESCE(pc.id, '') AS key, COALESCE(pc.name, p.category_name, '未分类') AS label, '' AS bucket, SUM(sm.qty_delta * sm.unit_cost_cents) AS value_cents, SUM(sm.qty_delta) AS qty, COUNT(*) AS count"
		groupSQL = "pc.id, pc.name, p.category_name"
		orderSQL = "qty DESC, label ASC"
	default:
		return nil, fmt.Errorf("UNSUPPORTED_DIMENSION")
	}

	var rows []biAggRow
	if err := query.Select(selectSQL).Group(groupSQL).Order(orderSQL).Scan(&rows).Error; err != nil {
		return nil, err
	}
	normalizeBIRows(rows)
	return rows, nil
}

func normalizeBIRows(rows []biAggRow) {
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
	case biBucketWeek:
		return "strftime('%Y-%m-%dT00:00:00Z', date(" + column + ", 'weekday 1', '-7 days'))"
	case biBucketMonth:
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

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
