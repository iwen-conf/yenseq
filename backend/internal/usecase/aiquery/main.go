package aiquery

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	domainai "cloudpsi-backend/internal/domain/aiquery"
	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/repositories"
	"github.com/google/uuid"
)

const (
	statusOK       = "ok"
	statusRejected = "rejected"
	statusLLMError = "llm_error"
	statusExecErr  = "exec_error"

	defaultRowLimit = 100
	defaultTimeout  = 20 * time.Second
)

var (
	postgresMonthStartMinusOnePattern = regexp.MustCompile(`(?i)date_trunc\s*\(\s*'month'\s*,\s*current_date\s*\)\s*-\s*interval\s*'1\s+month'`)
	postgresMonthStartPattern         = regexp.MustCompile(`(?i)date_trunc\s*\(\s*'month'\s*,\s*current_date\s*\)`)
	postgresCurrentDateMinusDays      = regexp.MustCompile(`(?i)current_date\s*-\s*interval\s*'([0-9]+)\s+days?'`)
)

type Service struct {
	q           repositories.Querier
	llm         domainai.LLMClient
	llmResolver func(ctx context.Context) (domainai.LLMClient, error)
	guard       domainai.SQLGuard
	rowLimit    int
	timeout     time.Duration
	schemaHint  string
}

func New(q repositories.Querier, llm domainai.LLMClient, guard domainai.SQLGuard) Contract {
	// 1. 调用“defaultSchemaHint”生成并返回“aiquery.New”的业务处理结果
	return &Service{
		q:          q,
		llm:        llm,
		guard:      guard,
		rowLimit:   defaultRowLimit,
		timeout:    defaultTimeout,
		schemaHint: defaultSchemaHint(),
	}
}

func (s *Service) WithLLMResolver(resolver func(ctx context.Context) (domainai.LLMClient, error)) {
	// 1. 在“aiquery.WithLLMResolver”中校验业务分支条件
	if s == nil {
		return
	}
	// 2. 在“aiquery.WithLLMResolver”中计算并保存业务中间结果
	s.llmResolver = resolver
}

func (s *Service) Run(ctx context.Context, actor *authdomain.ActorScope, userID, question string) (*Result, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“aiquery.Run”的业务数据
	question = strings.TrimSpace(question)
	// 2. 调用“strings.TrimSpace”获取或更新“aiquery.Run”的业务数据
	userID = strings.TrimSpace(userID)
	// 3. 在“aiquery.Run”中校验业务分支条件
	if question == "" {
		return nil, ErrQuestionRequired
	}
	// 4. 调用“s.writeLog”校验“aiquery.Run”的业务前置条件或分支条件
	if s.guard == nil {
		s.writeLog(ctx, userID, question, "", "", statusRejected, ErrUnsafeSQL.Error(), 0, 0)
		return nil, ErrUnsafeSQL
	}

	// 5. 在“aiquery.Run”中计算并保存业务中间结果
	runCtx := ctx
	// 6. 调用“context.WithTimeout”校验“aiquery.Run”的业务前置条件或分支条件
	if s.timeout > 0 {
		var cancel context.CancelFunc
		runCtx, cancel = context.WithTimeout(ctx, s.timeout)
		defer cancel()
	}

	// 7. 调用“time.Now”获取或更新“aiquery.Run”的业务数据
	startedAt := time.Now()
	// 8. 调用“builtinSQLForQuestion”获取或更新“aiquery.Run”的业务数据
	generatedSQL, ok := builtinSQLForQuestion(question)
	// 9. 调用“s.resolveLLM”校验“aiquery.Run”的业务前置条件或分支条件
	if !ok {
		llm, err := s.resolveLLM(ctx)
		if err != nil {
			s.writeLog(ctx, userID, question, "", "", statusLLMError, err.Error(), 0, 0)
			return nil, err
		}
		if llm == nil {
			s.writeLog(ctx, userID, question, "", "", statusLLMError, ErrLLMNotConfigured.Error(), 0, 0)
			return nil, ErrLLMNotConfigured
		}
		generatedSQL, err = llm.GenerateSQL(runCtx, question, s.schemaHint)
		if err != nil {
			mappedErr := err
			if errors.Is(err, context.DeadlineExceeded) {
				mappedErr = ErrLLMTimeout
			}
			s.writeLog(ctx, userID, question, generatedSQL, "", statusLLMError, mappedErr.Error(), 0, time.Since(startedAt))
			return nil, mappedErr
		}
	}
	// 10. 调用“normalizeGeneratedSQLDialect”获取或更新“aiquery.Run”的业务数据
	normalizedSQL := normalizeGeneratedSQLDialect(generatedSQL)
	// 11. 调用“s.guard.Inject”获取或更新“aiquery.Run”的业务数据
	safeSQL, err := s.guard.Inject(runCtx, normalizedSQL, actor)
	// 12. 调用“mapGuardError”校验“aiquery.Run”的业务前置条件或分支条件
	if err != nil {
		rejectErr := mapGuardError(err)
		s.writeLog(ctx, userID, question, generatedSQL, "", statusRejected, rejectErr.Error(), 0, time.Since(startedAt))
		return nil, rejectErr
	}

	// 13. 调用“s.executeReadOnly”获取或更新“aiquery.Run”的业务数据
	result, err := s.executeReadOnly(runCtx, safeSQL)
	// 14. 调用“s.writeLog”校验“aiquery.Run”的业务前置条件或分支条件
	if err != nil {
		s.writeLog(ctx, userID, question, generatedSQL, safeSQL, statusExecErr, err.Error(), 0, time.Since(startedAt))
		return nil, err
	}
	// 15. 在“aiquery.Run”中计算并保存业务中间结果
	result.Question = question
	// 16. 在“aiquery.Run”中计算并保存业务中间结果
	result.SQL = safeSQL
	// 17. 调用“s.writeLog”获取或更新“aiquery.Run”的业务数据
	s.writeLog(ctx, userID, question, generatedSQL, safeSQL, statusOK, "", int64(result.RowCount), time.Since(startedAt))
	// 18. 返回“aiquery.Run”的业务处理结果
	return result, nil
}

func (s *Service) resolveLLM(ctx context.Context) (domainai.LLMClient, error) {
	// 1. 在“aiquery.resolveLLM”中校验业务分支条件
	if s == nil {
		return nil, nil
	}
	// 2. 调用“s.llmResolver”校验“aiquery.resolveLLM”的业务前置条件或分支条件
	if s.llmResolver != nil {
		llm, err := s.llmResolver(ctx)
		if err != nil || llm != nil {
			return llm, err
		}
	}
	// 3. 返回“aiquery.resolveLLM”的业务处理结果
	return s.llm, nil
}

func (s *Service) executeReadOnly(ctx context.Context, safeSQL string) (*Result, error) {
	// 1. 调用“errors.New”校验“aiquery.executeReadOnly”的业务前置条件或分支条件
	if s.q == nil {
		return nil, errors.New("nil querier")
	}
	// 2. 调用“strings.TrimSpace”获取或更新“aiquery.executeReadOnly”的业务数据
	query := strings.TrimSpace(safeSQL)
	// 3. 在“aiquery.executeReadOnly”中校验业务分支条件
	if query == "" {
		return nil, ErrUnsafeSQL
	}
	// 4. 调用“strings.TrimSuffix”获取或更新“aiquery.executeReadOnly”的业务数据
	query = strings.TrimSuffix(query, ";")
	// 5. 调用“fmt.Sprintf”获取或更新“aiquery.executeReadOnly”的业务数据
	limitedSQL := fmt.Sprintf("SELECT * FROM (%s) AS aiq LIMIT %d", query, positiveLimit(s.rowLimit, defaultRowLimit))

	// 6. 调用“s.q.Query”获取或更新“aiquery.executeReadOnly”的业务数据
	rows, err := s.q.Query(ctx, limitedSQL)
	// 7. 在“aiquery.executeReadOnly”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 8. 调用“rows.Close”获取或更新“aiquery.executeReadOnly”的业务数据
	defer rows.Close()

	// 9. 调用“rows.Columns”获取或更新“aiquery.executeReadOnly”的业务数据
	columns, err := rows.Columns()
	// 10. 在“aiquery.executeReadOnly”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 11. 调用“make”获取或更新“aiquery.executeReadOnly”的业务数据
	resultRows := make([]map[string]interface{}, 0)
	// 12. 调用“rows.Next”遍历并处理“aiquery.executeReadOnly”的业务数据
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valueRefs := make([]interface{}, len(columns))
		for i := range values {
			valueRefs[i] = &values[i]
		}
		if err := rows.Scan(valueRefs...); err != nil {
			return nil, err
		}
		row := make(map[string]interface{}, len(columns))
		for idx, col := range columns {
			row[col] = normalizeSQLValue(values[idx])
		}
		resultRows = append(resultRows, row)
	}
	// 13. 调用“rows.Err”校验“aiquery.executeReadOnly”的业务前置条件或分支条件
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 14. 调用“len”生成并返回“aiquery.executeReadOnly”的业务处理结果
	return &Result{
		Columns:  columns,
		Rows:     resultRows,
		RowCount: len(resultRows),
	}, nil
}

func normalizeSQLValue(value interface{}) interface{} {
	// 1. 调用“string”获取或更新“aiquery.normalizeSQLValue”的业务数据
	switch v := value.(type) {
	case []byte:
		return string(v)
	case time.Time:
		return v.UTC().Format(time.RFC3339)
	default:
		return v
	}
}

func (s *Service) writeLog(ctx context.Context, userID, question, generatedSQL, executedSQL, status, rejectReason string, rowCount int64, duration time.Duration) {
	// 1. 在“aiquery.writeLog”中校验业务分支条件
	if s.q == nil {
		return
	}
	// 2. 调用“s.q.Exec”获取或更新“aiquery.writeLog”的业务数据
	_ = s.q.Exec(ctx, `
		INSERT INTO ai_query_logs (
			id, user_id, question, generated_sql, executed_sql, status, reject_reason, row_count, duration_ms, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`,
		uuid.NewString(),
		userID,
		question,
		generatedSQL,
		executedSQL,
		status,
		strings.TrimSpace(rejectReason),
		rowCount,
		duration.Milliseconds(),
		time.Now().UTC(),
	)
}

func mapGuardError(err error) error {
	// 1. 在“aiquery.mapGuardError”中校验业务分支条件
	if err == nil {
		return nil
	}
	// 2. 调用“err.Error”获取或更新“aiquery.mapGuardError”的业务数据
	message := err.Error()
	// 3. 调用“strings.Contains”获取或更新“aiquery.mapGuardError”的业务数据
	switch {
	case strings.Contains(strings.ToUpper(message), "SENSITIVE_OPERATION"):
		return ErrSensitiveOperation
	case errors.Is(err, domainai.ErrSensitiveOperation):
		return ErrSensitiveOperation
	case strings.Contains(strings.ToUpper(message), "UNSAFE_SQL"):
		return ErrUnsafeSQL
	case errors.Is(err, domainai.ErrUnsafeSQL):
		return ErrUnsafeSQL
	default:
		return ErrUnsupportedQuery
	}
}

func positiveLimit(limit int, fallback int) int {
	// 1. 在“aiquery.positiveLimit”中校验业务分支条件
	if limit > 0 {
		return limit
	}
	// 2. 返回“aiquery.positiveLimit”的业务处理结果
	return fallback
}

func defaultSchemaHint() string {
	// 1. 调用“strings.TrimSpace”生成并返回“aiquery.defaultSchemaHint”的业务处理结果
	return strings.TrimSpace(`
	Use SQLite syntax only.

	Allowed tables:
	- order_requests(id, no, status, store_id, org_node_id, total_amount_cents, created_by, created_at, updated_at)
	- order_request_items(id, request_id, product_id, quantity, unit_price_cents, remark)
	- store_transfers(id, no, status, from_store_id, to_store_id, org_node_id, total_amount_cents, created_by, created_at, updated_at)
	- store_transfer_items(id, transfer_id, product_id, quantity, unit_price_cents, remark)
	- stock_damages(id, no, status, store_id, org_node_id, total_amount_cents, reason, created_by, created_at, updated_at)
	- stock_damage_items(id, damage_id, product_id, quantity, unit_price_cents, remark)
	- purchase_inbounds(id, no, status, store_id, org_node_id, supplier_id, supplier_name, amount_total_cents, occurred_at, created_at, updated_at)
	- purchase_inbound_lines(id, purchase_inbound_id, product_id, product_name, qty, unit_price_cents, line_total_cents)
	- sales_outbounds(id, no, status, store_id, org_node_id, customer_id, customer_name, amount_total_cents, occurred_at, created_at, updated_at)
	- sales_outbound_lines(id, sales_outbound_id, product_id, product_name, qty, unit_price_cents, line_total_cents, line_gross_profit_cents)
	- stock_movements(id, movement_type, store_id, org_node_id, warehouse_id, product_id, qty_delta, unit_cost_cents, doc_type, doc_id, doc_no, occurred_at)
	- shipments(id, no, biz_type, biz_id, from_store_id, to_store_id, status, carrier, tracking_no, created_at, updated_at)
	- products(id, name, sku_code, category_id, category_name, default_purchase_price_cents, default_sale_price_cents, low_stock_threshold, status)
	- product_categories(id, parent_id, code, name, path, depth, status)
	- stores(id, org_node_id, warehouse_id, contact, address, timezone, status, created_at, updated_at)

	Rules:
	- Output exactly one SQL SELECT statement.
	- JOINs are allowed only across the listed tables. Never use UNION, write statements, comments, markdown fences, or multiple statements.
	- For store-scoped facts, include the table with store_id/from_store_id/to_store_id so the guard can inject data scope.
	- Prefer aggregate analytics with WHERE / GROUP BY / ORDER BY / LIMIT.
	- Use SQLite date/time functions. For last month, use:
	  created_at >= date('now', 'start of month', '-1 month') AND created_at < date('now', 'start of month')
	- Do not use PostgreSQL functions such as date_trunc or interval.
	- Treat store_id/from_store_id/to_store_id as the store dimension. You may join stores for display names.
	`)
}

func builtinSQLForQuestion(question string) (string, bool) {
	// 1. 调用“strings.ReplaceAll”获取或更新“aiquery.builtinSQLForQuestion”的业务数据
	normalized := strings.ReplaceAll(strings.TrimSpace(question), " ", "")
	// 2. 调用“strings.Contains”校验“aiquery.builtinSQLForQuestion”的业务前置条件或分支条件
	if strings.Contains(normalized, "热销") || strings.Contains(normalized, "动销") || strings.Contains(normalized, "销售最高") {
		return `SELECT
  COALESCE(p.name, sol.product_name, sol.product_id) AS product_name,
  SUM(sol.qty) AS sold_qty,
  SUM(sol.line_total_cents) AS sales_amount_cents
FROM sales_outbounds so
JOIN sales_outbound_lines sol ON sol.sales_outbound_id = so.id
LEFT JOIN products p ON p.id = sol.product_id
WHERE so.status = 'COMPLETED'
GROUP BY COALESCE(p.name, sol.product_name, sol.product_id)
ORDER BY sales_amount_cents DESC
LIMIT 10`, true
	}
	// 3. 调用“strings.Contains”校验“aiquery.builtinSQLForQuestion”的业务前置条件或分支条件
	if strings.Contains(normalized, "库存") && (strings.Contains(normalized, "分类") || strings.Contains(normalized, "品类")) {
		return `SELECT
  COALESCE(pc.name, p.category_name, '未分类') AS category_name,
  SUM(sm.qty_delta) AS on_hand_qty,
  SUM(sm.qty_delta * sm.unit_cost_cents) AS inventory_value_cents
FROM stock_movements sm
LEFT JOIN products p ON p.id = sm.product_id
LEFT JOIN product_categories pc ON pc.id = p.category_id
GROUP BY COALESCE(pc.name, p.category_name, '未分类')
ORDER BY on_hand_qty DESC
LIMIT 20`, true
	}
	// 4. 调用“strings.Contains”校验“aiquery.builtinSQLForQuestion”的业务前置条件或分支条件
	if strings.Contains(normalized, "上个月") &&
		strings.Contains(normalized, "门店") &&
		strings.Contains(normalized, "报损") &&
		(strings.Contains(normalized, "最多") || strings.Contains(normalized, "最大")) {
		return `SELECT store_id, SUM(total_amount_cents) AS total_damage_cents
FROM stock_damages
WHERE created_at >= date('now', 'start of month', '-1 month')
  AND created_at < date('now', 'start of month')
GROUP BY store_id
ORDER BY total_damage_cents DESC
LIMIT 1`, true
	}
	// 5. 返回“aiquery.builtinSQLForQuestion”的业务处理结果
	return "", false
}

func normalizeGeneratedSQLDialect(sql string) string {
	// 1. 调用“stripSQLCodeFence”获取或更新“aiquery.normalizeGeneratedSQLDialect”的业务数据
	sql = stripSQLCodeFence(strings.TrimSpace(sql))
	// 2. 调用“postgresMonthStartMinusOnePattern.ReplaceAllString”获取或更新“aiquery.normalizeGeneratedSQLDialect”的业务数据
	sql = postgresMonthStartMinusOnePattern.ReplaceAllString(sql, "date('now', 'start of month', '-1 month')")
	// 3. 调用“postgresMonthStartPattern.ReplaceAllString”获取或更新“aiquery.normalizeGeneratedSQLDialect”的业务数据
	sql = postgresMonthStartPattern.ReplaceAllString(sql, "date('now', 'start of month')")
	// 4. 调用“postgresCurrentDateMinusDays.ReplaceAllString”获取或更新“aiquery.normalizeGeneratedSQLDialect”的业务数据
	sql = postgresCurrentDateMinusDays.ReplaceAllString(sql, "date('now', '-$1 days')")
	// 5. 返回“aiquery.normalizeGeneratedSQLDialect”的业务处理结果
	return sql
}

func stripSQLCodeFence(sql string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“aiquery.stripSQLCodeFence”的业务数据
	sql = strings.TrimSpace(sql)
	// 2. 调用“strings.HasPrefix”校验“aiquery.stripSQLCodeFence”的业务前置条件或分支条件
	if !strings.HasPrefix(sql, "```") {
		return sql
	}
	// 3. 调用“strings.TrimPrefix”获取或更新“aiquery.stripSQLCodeFence”的业务数据
	sql = strings.TrimPrefix(sql, "```")
	// 4. 调用“strings.TrimPrefix”获取或更新“aiquery.stripSQLCodeFence”的业务数据
	sql = strings.TrimPrefix(strings.TrimSpace(sql), "sql")
	// 5. 调用“strings.TrimSuffix”获取或更新“aiquery.stripSQLCodeFence”的业务数据
	sql = strings.TrimSuffix(strings.TrimSpace(sql), "```")
	// 6. 调用“strings.TrimSpace”生成并返回“aiquery.stripSQLCodeFence”的业务处理结果
	return strings.TrimSpace(sql)
}
