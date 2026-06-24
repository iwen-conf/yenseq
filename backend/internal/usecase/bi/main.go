package bi

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/repositories"
)

type Service struct {
	q repositories.Querier
}

type aggRow struct {
	Key        string
	Label      string
	Bucket     string
	ValueCents int64
	Qty        int64
	Count      int64
}

type aggregationSpec struct {
	selectSQL string
	joinSQL   string
	groupSQL  string
	orderSQL  string
}

func New(q repositories.Querier) Contract {
	// 1. 返回“bi.New”的业务处理结果
	return &Service{q: q}
}

func (s *Service) Sales(ctx context.Context, actor *authdomain.ActorScope, params QueryParams) (*SeriesResponse, error) {
	// 1. 调用“fmt.Errorf”校验“bi.Sales”的业务前置条件或分支条件
	if s == nil || s.q == nil {
		return nil, fmt.Errorf("missing bi database")
	}
	// 2. 调用“s.aggregationSpec”获取或更新“bi.Sales”的业务数据
	spec, err := s.aggregationSpec("sales", params)
	// 3. 在“bi.Sales”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 在“bi.Sales”中计算并保存业务中间结果
	args := sqlArgs{}
	// 5. 调用“args.add”获取或更新“bi.Sales”的业务数据
	fromArg := args.add(params.From)
	// 6. 调用“args.add”获取或更新“bi.Sales”的业务数据
	toArg := args.add(params.To)
	// 7. 调用“fmt.Sprintf”获取或更新“bi.Sales”的业务数据
	query := fmt.Sprintf(`
		SELECT %s
		FROM sales_outbounds AS so
		JOIN sales_outbound_lines sol ON sol.sales_outbound_id = so.id
		%s
		WHERE so.status = 'COMPLETED'
		  AND so.occurred_at >= %s
		  AND so.occurred_at < %s
		  %s
		GROUP BY %s
		ORDER BY %s
	`, spec.selectSQL, spec.joinSQL, fromArg, toArg, args.locationScope(actor, "so.warehouse_id", "so.store_id"), spec.groupSQL, spec.orderSQL)

	// 8. 调用“s.queryAggRows”获取或更新“bi.Sales”的业务数据
	rows, err := s.queryAggRows(ctx, query, args.values...)
	// 9. 在“bi.Sales”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 10. 调用“buildResponse”生成并返回“bi.Sales”的业务处理结果
	return buildResponse(actor, params, rows), nil
}

func (s *Service) Purchase(ctx context.Context, actor *authdomain.ActorScope, params QueryParams) (*SeriesResponse, error) {
	// 1. 调用“fmt.Errorf”校验“bi.Purchase”的业务前置条件或分支条件
	if s == nil || s.q == nil {
		return nil, fmt.Errorf("missing bi database")
	}
	// 2. 调用“s.aggregationSpec”获取或更新“bi.Purchase”的业务数据
	spec, err := s.aggregationSpec("purchase", params)
	// 3. 在“bi.Purchase”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 在“bi.Purchase”中计算并保存业务中间结果
	args := sqlArgs{}
	// 5. 调用“args.add”获取或更新“bi.Purchase”的业务数据
	fromArg := args.add(params.From)
	// 6. 调用“args.add”获取或更新“bi.Purchase”的业务数据
	toArg := args.add(params.To)
	// 7. 调用“fmt.Sprintf”获取或更新“bi.Purchase”的业务数据
	query := fmt.Sprintf(`
		SELECT %s
		FROM purchase_inbounds AS pi
		JOIN purchase_inbound_lines pil ON pil.purchase_inbound_id = pi.id
		%s
		WHERE pi.status = 'COMPLETED'
		  AND pi.occurred_at >= %s
		  AND pi.occurred_at < %s
		  %s
		GROUP BY %s
		ORDER BY %s
	`, spec.selectSQL, spec.joinSQL, fromArg, toArg, args.locationScope(actor, "pi.warehouse_id", "pi.store_id"), spec.groupSQL, spec.orderSQL)

	// 8. 调用“s.queryAggRows”获取或更新“bi.Purchase”的业务数据
	rows, err := s.queryAggRows(ctx, query, args.values...)
	// 9. 在“bi.Purchase”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 10. 调用“buildResponse”生成并返回“bi.Purchase”的业务处理结果
	return buildResponse(actor, params, rows), nil
}

func (s *Service) Inventory(ctx context.Context, actor *authdomain.ActorScope, params QueryParams) (*SeriesResponse, error) {
	// 1. 调用“fmt.Errorf”校验“bi.Inventory”的业务前置条件或分支条件
	if s == nil || s.q == nil {
		return nil, fmt.Errorf("missing bi database")
	}
	// 2. 调用“s.inventoryAggregationSpec”获取或更新“bi.Inventory”的业务数据
	spec, err := s.inventoryAggregationSpec(params)
	// 3. 在“bi.Inventory”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 在“bi.Inventory”中计算并保存业务中间结果
	args := sqlArgs{}
	// 5. 调用“args.add”获取或更新“bi.Inventory”的业务数据
	fromArg := args.add(params.From)
	// 6. 调用“args.add”获取或更新“bi.Inventory”的业务数据
	toArg := args.add(params.To)
	// 7. 调用“fmt.Sprintf”获取或更新“bi.Inventory”的业务数据
	query := fmt.Sprintf(`
		SELECT %s
		FROM stock_movements AS sm
		%s
		WHERE sm.occurred_at >= %s
		  AND sm.occurred_at < %s
		  %s
		GROUP BY %s
		ORDER BY %s
	`, spec.selectSQL, spec.joinSQL, fromArg, toArg, args.locationScope(actor, "sm.warehouse_id", "sm.store_id"), spec.groupSQL, spec.orderSQL)

	// 8. 调用“s.queryAggRows”获取或更新“bi.Inventory”的业务数据
	rows, err := s.queryAggRows(ctx, query, args.values...)
	// 9. 在“bi.Inventory”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 10. 调用“buildResponse”生成并返回“bi.Inventory”的业务处理结果
	return buildResponse(actor, params, rows), nil
}

func (s *Service) aggregationSpec(domain string, params QueryParams) (aggregationSpec, error) {
	// 1. 调用“domainAlias”获取或更新“bi.aggregationSpec”的业务数据
	domainAlias := domainAlias(domain)
	// 2. 调用“lineAlias”获取或更新“bi.aggregationSpec”的业务数据
	lineAlias := lineAlias(domain)
	// 3. 调用“fmt.Sprintf”获取或更新“bi.aggregationSpec”的业务数据
	switch params.GroupBy {
	case GroupByStore:
		return aggregationSpec{
			selectSQL: fmt.Sprintf("COALESCE(%s.store_id, '') AS key, COALESCE(s.contact, %s.store_id, '未绑定门店') AS label, '' AS bucket, SUM(%s.line_total_cents) AS value_cents, SUM(%s.qty) AS qty, COUNT(DISTINCT %s.id) AS count", domainAlias, domainAlias, lineAlias, lineAlias, domainAlias),
			joinSQL:   fmt.Sprintf("LEFT JOIN stores s ON s.id = %s.store_id", domainAlias),
			groupSQL:  fmt.Sprintf("%s.store_id, s.contact", domainAlias),
			orderSQL:  "value_cents DESC, key ASC",
		}, nil
	case GroupByRegion:
		return aggregationSpec{
			selectSQL: fmt.Sprintf("COALESCE(org.parent_id, %s.org_node_id, '') AS key, COALESCE(org.name, '未绑定区域') AS label, '' AS bucket, SUM(%s.line_total_cents) AS value_cents, SUM(%s.qty) AS qty, COUNT(DISTINCT %s.id) AS count", domainAlias, lineAlias, lineAlias, domainAlias),
			joinSQL:   fmt.Sprintf("LEFT JOIN org_nodes org ON org.id = %s.org_node_id", domainAlias),
			groupSQL:  fmt.Sprintf("COALESCE(org.parent_id, %s.org_node_id, ''), org.name", domainAlias),
			orderSQL:  "value_cents DESC, key ASC",
		}, nil
	case GroupByTime:
		bucketExpr := s.bucketExpression(domainAlias+".occurred_at", params.Bucket)
		return aggregationSpec{
			selectSQL: fmt.Sprintf("%s AS key, %s AS label, %s AS bucket, SUM(%s.line_total_cents) AS value_cents, SUM(%s.qty) AS qty, COUNT(DISTINCT %s.id) AS count", bucketExpr, bucketExpr, bucketExpr, lineAlias, lineAlias, domainAlias),
			groupSQL:  bucketExpr,
			orderSQL:  "bucket ASC",
		}, nil
	case GroupByProduct:
		return aggregationSpec{
			selectSQL: fmt.Sprintf("COALESCE(%s.product_id, '') AS key, COALESCE(p.name, %s.product_name, '未命名商品') AS label, '' AS bucket, SUM(%s.line_total_cents) AS value_cents, SUM(%s.qty) AS qty, COUNT(DISTINCT %s.id) AS count", lineAlias, lineAlias, lineAlias, lineAlias, domainAlias),
			joinSQL:   fmt.Sprintf("LEFT JOIN products p ON p.id = %s.product_id", lineAlias),
			groupSQL:  fmt.Sprintf("%s.product_id, p.name, %s.product_name", lineAlias, lineAlias),
			orderSQL:  "value_cents DESC, key ASC",
		}, nil
	case GroupByCategory:
		return aggregationSpec{
			selectSQL: fmt.Sprintf("COALESCE(pc.id, '') AS key, COALESCE(pc.name, p.category_name, '未分类') AS label, '' AS bucket, SUM(%s.line_total_cents) AS value_cents, SUM(%s.qty) AS qty, COUNT(DISTINCT %s.id) AS count", lineAlias, lineAlias, domainAlias),
			joinSQL:   fmt.Sprintf("LEFT JOIN products p ON p.id = %s.product_id LEFT JOIN product_categories pc ON pc.id = p.category_id", lineAlias),
			groupSQL:  "pc.id, pc.name, p.category_name",
			orderSQL:  "value_cents DESC, label ASC",
		}, nil
	case GroupBySupplier:
		if domain != "purchase" {
			return aggregationSpec{}, fmt.Errorf("UNSUPPORTED_DIMENSION")
		}
		return aggregationSpec{
			selectSQL: "COALESCE(pi.supplier_id, '') AS key, COALESCE(pi.supplier_name, '未绑定供应商') AS label, '' AS bucket, SUM(pil.line_total_cents) AS value_cents, SUM(pil.qty) AS qty, COUNT(DISTINCT pi.id) AS count",
			groupSQL:  "pi.supplier_id, pi.supplier_name",
			orderSQL:  "value_cents DESC, key ASC",
		}, nil
	case GroupByCustomer:
		if domain != "sales" {
			return aggregationSpec{}, fmt.Errorf("UNSUPPORTED_DIMENSION")
		}
		return aggregationSpec{
			selectSQL: "COALESCE(so.customer_id, '') AS key, COALESCE(so.customer_name, '未绑定客户') AS label, '' AS bucket, SUM(sol.line_total_cents) AS value_cents, SUM(sol.qty) AS qty, COUNT(DISTINCT so.id) AS count",
			groupSQL:  "so.customer_id, so.customer_name",
			orderSQL:  "value_cents DESC, key ASC",
		}, nil
	default:
		return aggregationSpec{}, fmt.Errorf("UNSUPPORTED_DIMENSION")
	}
}

func (s *Service) inventoryAggregationSpec(params QueryParams) (aggregationSpec, error) {
	// 1. 调用“fmt.Errorf”获取或更新“bi.inventoryAggregationSpec”的业务数据
	switch params.GroupBy {
	case GroupByStore:
		return aggregationSpec{
			selectSQL: "COALESCE(sm.store_id, '') AS key, COALESCE(s.contact, sm.store_id, '未绑定门店') AS label, '' AS bucket, SUM(sm.qty_delta * sm.unit_cost_cents) AS value_cents, SUM(sm.qty_delta) AS qty, COUNT(*) AS count",
			joinSQL:   "LEFT JOIN stores s ON s.id = sm.store_id",
			groupSQL:  "sm.store_id, s.contact",
			orderSQL:  "qty DESC, key ASC",
		}, nil
	case GroupByRegion:
		return aggregationSpec{
			selectSQL: "COALESCE(org.parent_id, sm.org_node_id, '') AS key, COALESCE(org.name, '未绑定区域') AS label, '' AS bucket, SUM(sm.qty_delta * sm.unit_cost_cents) AS value_cents, SUM(sm.qty_delta) AS qty, COUNT(*) AS count",
			joinSQL:   "LEFT JOIN org_nodes org ON org.id = sm.org_node_id",
			groupSQL:  "COALESCE(org.parent_id, sm.org_node_id, ''), org.name",
			orderSQL:  "qty DESC, key ASC",
		}, nil
	case GroupByProduct:
		return aggregationSpec{
			selectSQL: "COALESCE(sm.product_id, '') AS key, COALESCE(p.name, '未命名商品') AS label, '' AS bucket, SUM(sm.qty_delta * sm.unit_cost_cents) AS value_cents, SUM(sm.qty_delta) AS qty, COUNT(*) AS count",
			joinSQL:   "LEFT JOIN products p ON p.id = sm.product_id",
			groupSQL:  "sm.product_id, p.name",
			orderSQL:  "qty DESC, key ASC",
		}, nil
	case GroupByCategory:
		return aggregationSpec{
			selectSQL: "COALESCE(pc.id, '') AS key, COALESCE(pc.name, p.category_name, '未分类') AS label, '' AS bucket, SUM(sm.qty_delta * sm.unit_cost_cents) AS value_cents, SUM(sm.qty_delta) AS qty, COUNT(*) AS count",
			joinSQL:   "LEFT JOIN products p ON p.id = sm.product_id LEFT JOIN product_categories pc ON pc.id = p.category_id",
			groupSQL:  "pc.id, pc.name, p.category_name",
			orderSQL:  "qty DESC, label ASC",
		}, nil
	default:
		return aggregationSpec{}, fmt.Errorf("UNSUPPORTED_DIMENSION")
	}
}

func (s *Service) queryAggRows(ctx context.Context, query string, args ...any) ([]aggRow, error) {
	// 1. 调用“s.q.Query”获取或更新“bi.queryAggRows”的业务数据
	rows, err := s.q.Query(ctx, query, args...)
	// 2. 在“bi.queryAggRows”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“rows.Close”获取或更新“bi.queryAggRows”的业务数据
	defer rows.Close()

	// 4. 调用“make”获取或更新“bi.queryAggRows”的业务数据
	items := make([]aggRow, 0)
	// 5. 调用“rows.Next”遍历并处理“bi.queryAggRows”的业务数据
	for rows.Next() {
		var item aggRow
		if err := rows.Scan(&item.Key, &item.Label, &item.Bucket, &item.ValueCents, &item.Qty, &item.Count); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	// 6. 调用“rows.Err”校验“bi.queryAggRows”的业务前置条件或分支条件
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 7. 调用“normalizeRows”获取或更新“bi.queryAggRows”的业务数据
	normalizeRows(items)
	// 8. 返回“bi.queryAggRows”的业务处理结果
	return items, nil
}

func buildResponse(actor *authdomain.ActorScope, params QueryParams, rows []aggRow) *SeriesResponse {
	// 1. 调用“make”获取或更新“bi.buildResponse”的业务数据
	response := &SeriesResponse{
		GroupBy: params.GroupBy,
		Bucket:  params.Bucket,
		From:    params.From,
		To:      params.To,
		Series:  make([]SeriesPoint, 0, len(rows)),
	}
	// 2. 调用“string”校验“bi.buildResponse”的业务前置条件或分支条件
	if actor != nil {
		response.ScopeMode = string(actor.Mode)
		response.StoreIDs = actor.StoreIDs
		response.WarehouseIDs = actor.WarehouseIDs
		response.OrgNodeIDs = actor.OrgNodeIDs
	}
	// 3. 调用“time.Parse”遍历并处理“bi.buildResponse”的业务数据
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
	// 4. 返回“bi.buildResponse”的业务处理结果
	return response
}

func normalizeRows(rows []aggRow) {
	// 1. 调用“sort.SliceStable”获取或更新“bi.normalizeRows”的业务数据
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

func (s *Service) bucketExpression(column string, bucket string) string {
	// 1. 调用“s.q.Dialect”校验“bi.bucketExpression”的业务前置条件或分支条件
	if s != nil && s.q != nil && s.q.Dialect() == repositories.DialectPostgres {
		unit := "day"
		switch bucket {
		case BucketWeek:
			unit = "week"
		case BucketMonth:
			unit = "month"
		}
		return fmt.Sprintf("to_char(date_trunc('%s', %s), 'YYYY-MM-DD\"T\"HH24:MI:SS\"Z\"')", unit, column)
	}
	// 2. 在“bi.bucketExpression”中按业务条件选择处理分支
	switch bucket {
	case BucketWeek:
		return "strftime('%Y-%m-%dT00:00:00Z', date(" + column + ", 'weekday 1', '-7 days'))"
	case BucketMonth:
		return "strftime('%Y-%m-01T00:00:00Z', " + column + ")"
	default:
		return "strftime('%Y-%m-%dT00:00:00Z', " + column + ")"
	}
}

type sqlArgs struct {
	values []any
}

func (a *sqlArgs) add(value any) string {
	// 1. 调用“append”获取或更新“bi.add”的业务数据
	a.values = append(a.values, value)
	// 2. 调用“strconv.Itoa”生成并返回“bi.add”的业务处理结果
	return "$" + strconv.Itoa(len(a.values))
}

func (a *sqlArgs) storeScope(actor *authdomain.ActorScope, column string) string {
	// 1. 在“bi.storeScope”中校验业务分支条件
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return ""
	}
	// 2. 调用“len”校验“bi.storeScope”的业务前置条件或分支条件
	if len(actor.StoreIDs) == 0 {
		return "AND 1 = 0"
	}
	// 3. 调用“make”获取或更新“bi.storeScope”的业务数据
	placeholders := make([]string, 0, len(actor.StoreIDs))
	// 4. 调用“append”遍历并处理“bi.storeScope”的业务数据
	for _, id := range actor.StoreIDs {
		placeholders = append(placeholders, a.add(id))
	}
	// 5. 调用“fmt.Sprintf”生成并返回“bi.storeScope”的业务处理结果
	return fmt.Sprintf("AND %s IN (%s)", column, strings.Join(placeholders, ", "))
}

func (a *sqlArgs) locationScope(actor *authdomain.ActorScope, warehouseColumn string, storeColumn string) string {
	// 1. 在“bi.locationScope”中校验业务分支条件
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return ""
	}
	// 2. 调用“len”按业务条件选择处理分支
	if len(actor.WarehouseIDs) > 0 {
		placeholders := make([]string, 0, len(actor.WarehouseIDs))
		for _, id := range actor.WarehouseIDs {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			placeholders = append(placeholders, a.add(id))
		}
		if len(placeholders) == 0 {
			return "AND 1 = 0"
		}
		return fmt.Sprintf("AND %s IN (%s)", warehouseColumn, strings.Join(placeholders, ", "))
	}
	// 3. 返回“bi.storeScope”的业务处理结果
	return a.storeScope(actor, storeColumn)
}

func domainAlias(domain string) string {
	// 1. 在“bi.domainAlias”中按业务条件选择处理分支
	switch domain {
	case "purchase":
		return "pi"
	default:
		return "so"
	}
}

func lineAlias(domain string) string {
	// 1. 在“bi.lineAlias”中按业务条件选择处理分支
	switch domain {
	case "purchase":
		return "pil"
	default:
		return "sol"
	}
}
