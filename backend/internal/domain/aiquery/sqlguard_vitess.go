package aiquery

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"vitess.io/vitess/go/vt/sqlparser"
)

var (
	ErrUnsafeSQL          = errors.New("UNSAFE_SQL")
	ErrSensitiveOperation = errors.New("SENSITIVE_OPERATION")
)

type ScopeColumnResolver interface {
	ScopeColumn(table string) string
}

type StaticScopeColumnResolver map[string]string

func (r StaticScopeColumnResolver) ScopeColumn(table string) string {
	columns := r.ScopeColumns(table)
	if len(columns) == 0 {
		return ""
	}
	return columns[0]
}

func (r StaticScopeColumnResolver) ScopeColumns(table string) []string {
	raw := r[strings.ToLower(strings.TrimSpace(table))]
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

type VitessSQLGuard struct {
	parser         *sqlparser.Parser
	columnResolver ScopeColumnResolver
	allowedTables  map[string]struct{}
}

func NewVitessSQLGuard(columnResolver ScopeColumnResolver) SQLGuard {
	if columnResolver == nil {
		columnResolver = StaticScopeColumnResolver{
			"order_requests":    "store_id",
			"store_transfers":   "from_store_id,to_store_id",
			"stock_damages":     "store_id",
			"purchase_inbounds": "store_id",
			"sales_outbounds":   "store_id",
			"stock_counts":      "store_id",
			"stock_adjusts":     "store_id",
			"stock_movements":   "store_id",
			"shipments":         "from_store_id,to_store_id",
			"stores":            "id",
		}
	}
	return &VitessSQLGuard{
		parser:         sqlparser.NewTestParser(),
		columnResolver: columnResolver,
		allowedTables:  defaultAllowedTables(),
	}
}

func (g *VitessSQLGuard) Inject(ctx context.Context, rawSQL string, actor *authdomain.ActorScope) (string, error) {
	_ = ctx
	rawSQL = strings.TrimSpace(rawSQL)
	if rawSQL == "" {
		return "", ErrUnsafeSQL
	}
	if containsBlacklistedKeyword(rawSQL) {
		return "", ErrUnsafeSQL
	}
	stmt, err := g.parser.Parse(rawSQL)
	if err != nil {
		return "", err
	}
	selectStmt, ok := stmt.(*sqlparser.Select)
	if !ok {
		return "", ErrUnsafeSQL
	}
	refs, err := g.collectTableRefs(selectStmt.From)
	if err != nil {
		return "", err
	}
	if len(refs) == 0 {
		return "", ErrUnsafeSQL
	}
	for _, ref := range refs {
		if !g.isAllowedTable(ref.Table) {
			return "", fmt.Errorf("%w: table %s is not allowed", ErrUnsafeSQL, ref.Table)
		}
	}
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return sqlparser.String(selectStmt), nil
	}
	if len(actor.StoreIDs) == 0 {
		return "", ErrSensitiveOperation
	}
	predicate, err := g.buildScopePredicate(refs, actor)
	if err != nil {
		return "", err
	}
	if predicate == nil {
		return "", ErrSensitiveOperation
	}
	if selectStmt.Where == nil {
		selectStmt.Where = sqlparser.NewWhere(sqlparser.WhereClause, predicate)
	} else {
		selectStmt.Where = sqlparser.NewWhere(sqlparser.WhereClause, &sqlparser.AndExpr{
			Left:  selectStmt.Where.Expr,
			Right: predicate,
		})
	}
	return sqlparser.String(selectStmt), nil
}

type tableRef struct {
	Table string
	Alias string
}

func (g *VitessSQLGuard) buildScopePredicate(refs []tableRef, actor *authdomain.ActorScope) (sqlparser.Expr, error) {
	values := make(sqlparser.ValTuple, 0, len(actor.StoreIDs))
	for _, storeID := range actor.StoreIDs {
		storeID = strings.TrimSpace(storeID)
		if storeID == "" {
			continue
		}
		values = append(values, sqlparser.NewStrLiteral(storeID))
	}
	if len(values) == 0 {
		return nil, ErrSensitiveOperation
	}
	var predicate sqlparser.Expr
	for _, ref := range refs {
		tablePredicate := g.buildTableScopePredicate(ref, values)
		if tablePredicate == nil {
			continue
		}
		predicate = andExpr(predicate, tablePredicate)
	}
	if predicate == nil {
		return nil, ErrSensitiveOperation
	}
	return predicate, nil
}

func (g *VitessSQLGuard) buildTableScopePredicate(ref tableRef, values sqlparser.ValTuple) sqlparser.Expr {
	columns := scopeColumns(g.columnResolver, ref.Table)
	var predicate sqlparser.Expr
	for _, column := range columns {
		predicate = orExpr(predicate, &sqlparser.ComparisonExpr{
			Operator: sqlparser.InOp,
			Left: &sqlparser.ColName{
				Name:      sqlparser.NewIdentifierCI(column),
				Qualifier: qualifierForRef(ref),
			},
			Right: values,
		})
	}
	return predicate
}

func (g *VitessSQLGuard) collectTableRefs(exprs sqlparser.TableExprs) ([]tableRef, error) {
	refs := make([]tableRef, 0, len(exprs))
	for _, expr := range exprs {
		if err := g.collectTableRef(expr, &refs); err != nil {
			return nil, err
		}
	}
	return refs, nil
}

func (g *VitessSQLGuard) collectTableRef(expr sqlparser.TableExpr, refs *[]tableRef) error {
	switch item := expr.(type) {
	case *sqlparser.AliasedTableExpr:
		tableName, ok := item.Expr.(sqlparser.TableName)
		if !ok {
			return fmt.Errorf("%w: unsupported table expression", ErrUnsafeSQL)
		}
		table := strings.ToLower(strings.TrimSpace(tableName.Name.String()))
		alias := strings.TrimSpace(item.As.String())
		if alias == "" {
			alias = table
		}
		*refs = append(*refs, tableRef{Table: table, Alias: alias})
	case *sqlparser.JoinTableExpr:
		if err := g.collectTableRef(item.LeftExpr, refs); err != nil {
			return err
		}
		if err := g.collectTableRef(item.RightExpr, refs); err != nil {
			return err
		}
	case *sqlparser.ParenTableExpr:
		children, err := g.collectTableRefs(item.Exprs)
		if err != nil {
			return err
		}
		*refs = append(*refs, children...)
	default:
		return fmt.Errorf("%w: unsupported table expression", ErrUnsafeSQL)
	}
	return nil
}

func (g *VitessSQLGuard) isAllowedTable(table string) bool {
	_, ok := g.allowedTables[strings.ToLower(strings.TrimSpace(table))]
	return ok
}

func scopeColumns(resolver ScopeColumnResolver, table string) []string {
	type multiColumnResolver interface {
		ScopeColumns(table string) []string
	}
	if resolver == nil {
		return nil
	}
	if multi, ok := resolver.(multiColumnResolver); ok {
		return multi.ScopeColumns(table)
	}
	column := strings.TrimSpace(resolver.ScopeColumn(table))
	if column == "" {
		return nil
	}
	return []string{column}
}

func qualifierForRef(ref tableRef) sqlparser.TableName {
	alias := strings.TrimSpace(ref.Alias)
	if alias == "" {
		alias = strings.TrimSpace(ref.Table)
	}
	if alias == "" {
		return sqlparser.TableName{}
	}
	return sqlparser.TableName{Name: sqlparser.NewIdentifierCS(alias)}
}

func andExpr(left, right sqlparser.Expr) sqlparser.Expr {
	if left == nil {
		return right
	}
	return &sqlparser.AndExpr{Left: left, Right: right}
}

func orExpr(left, right sqlparser.Expr) sqlparser.Expr {
	if left == nil {
		return right
	}
	return &sqlparser.OrExpr{Left: left, Right: right}
}

func defaultAllowedTables() map[string]struct{} {
	tables := []string{
		"order_requests",
		"order_request_items",
		"store_transfers",
		"store_transfer_items",
		"stock_damages",
		"stock_damage_items",
		"purchase_inbounds",
		"purchase_inbound_lines",
		"sales_outbounds",
		"sales_outbound_lines",
		"stock_counts",
		"stock_count_lines",
		"stock_adjusts",
		"stock_adjust_lines",
		"stock_movements",
		"shipments",
		"freight_records",
		"assets",
		"asset_claims",
		"asset_repairs",
		"asset_scraps",
		"products",
		"product_categories",
		"stores",
		"warehouses",
		"suppliers",
		"customers",
	}
	sort.Strings(tables)
	out := make(map[string]struct{}, len(tables))
	for _, table := range tables {
		out[table] = struct{}{}
	}
	return out
}

var blacklistedKeywordPattern = regexp.MustCompile(`(?i)\b(drop|update|delete|insert|alter|truncate|create|replace)\b`)

func containsBlacklistedKeyword(rawSQL string) bool {
	return blacklistedKeywordPattern.MatchString(rawSQL)
}
