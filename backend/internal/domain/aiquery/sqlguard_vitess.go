package aiquery

import (
	"context"
	"errors"
	"fmt"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"vitess.io/vitess/go/vt/sqlparser"
)

var ErrUnsafeSQL = errors.New("UNSAFE_SQL")

type ScopeColumnResolver interface {
	ScopeColumn(table string) string
}

type StaticScopeColumnResolver map[string]string

func (r StaticScopeColumnResolver) ScopeColumn(table string) string {
	return r[strings.ToLower(strings.TrimSpace(table))]
}

type VitessSQLGuard struct {
	parser         *sqlparser.Parser
	columnResolver ScopeColumnResolver
}

func NewVitessSQLGuard(columnResolver ScopeColumnResolver) SQLGuard {
	if columnResolver == nil {
		columnResolver = StaticScopeColumnResolver{
			"order_requests":  "store_id",
			"store_transfers": "from_store_id",
			"stock_damages":   "store_id",
			"stores":          "id",
		}
	}
	return &VitessSQLGuard{
		parser:         sqlparser.NewTestParser(),
		columnResolver: columnResolver,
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
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return sqlparser.String(selectStmt), nil
	}
	if len(actor.StoreIDs) == 0 {
		return "", ErrUnsafeSQL
	}
	predicate, err := g.buildScopePredicate(selectStmt, actor)
	if err != nil {
		return "", err
	}
	if predicate == nil {
		return "", ErrUnsafeSQL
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

func (g *VitessSQLGuard) buildScopePredicate(stmt *sqlparser.Select, actor *authdomain.ActorScope) (sqlparser.Expr, error) {
	if len(stmt.From) != 1 {
		return nil, fmt.Errorf("%w: multi-table queries not supported", ErrUnsafeSQL)
	}
	aliased, ok := stmt.From[0].(*sqlparser.AliasedTableExpr)
	if !ok {
		return nil, fmt.Errorf("%w: unsupported table expression", ErrUnsafeSQL)
	}
	tableName, ok := aliased.Expr.(sqlparser.TableName)
	if !ok {
		return nil, fmt.Errorf("%w: unsupported table name", ErrUnsafeSQL)
	}
	table := strings.ToLower(strings.TrimSpace(tableName.Name.String()))
	scopeColumn := g.columnResolver.ScopeColumn(table)
	if scopeColumn == "" {
		return nil, fmt.Errorf("%w: no scope column for table %s", ErrUnsafeSQL, table)
	}
	values := make(sqlparser.ValTuple, 0, len(actor.StoreIDs))
	for _, storeID := range actor.StoreIDs {
		storeID = strings.TrimSpace(storeID)
		if storeID == "" {
			continue
		}
		values = append(values, sqlparser.NewStrLiteral(storeID))
	}
	if len(values) == 0 {
		return nil, ErrUnsafeSQL
	}
	return &sqlparser.ComparisonExpr{
		Operator: sqlparser.InOp,
		Left: &sqlparser.ColName{
			Name: sqlparser.NewIdentifierCI(scopeColumn),
		},
		Right: values,
	}, nil
}

func containsBlacklistedKeyword(rawSQL string) bool {
	upper := strings.ToUpper(rawSQL)
	for _, keyword := range []string{"DROP ", "UPDATE ", "DELETE ", "INSERT ", "ALTER ", "TRUNCATE "} {
		if strings.Contains(upper, keyword) {
			return true
		}
	}
	return false
}
