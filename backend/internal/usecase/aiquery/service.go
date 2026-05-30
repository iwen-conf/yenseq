package aiquery

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	domainai "cloudpsi-backend/internal/domain/aiquery"
	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	statusOK       = "ok"
	statusRejected = "rejected"
	statusLLMError = "llm_error"
	statusExecErr  = "exec_error"

	defaultRowLimit = 100
	defaultTimeout  = 3 * time.Second
)

var (
	ErrLLMNotConfigured      = errors.New("LLM_NOT_CONFIGURED")
	ErrQuestionRequired      = errors.New("QUESTION_REQUIRED")
	ErrUnsupportedQuery      = errors.New("UNSUPPORTED_QUERY")
	ErrUnsafeSQL             = errors.New("UNSAFE_SQL")
	ErrMultiTableUnsupported = errors.New("MULTI_TABLE_UNSUPPORTED")
)

type Service struct {
	db         *gorm.DB
	llm        domainai.LLMClient
	guard      domainai.SQLGuard
	rowLimit   int
	timeout    time.Duration
	schemaHint string
}

func NewService(db *gorm.DB, llm domainai.LLMClient, guard domainai.SQLGuard) Contract {
	return &Service{
		db:         db,
		llm:        llm,
		guard:      guard,
		rowLimit:   defaultRowLimit,
		timeout:    defaultTimeout,
		schemaHint: defaultSchemaHint(),
	}
}

func (s *Service) Run(ctx context.Context, actor *authdomain.ActorScope, userID, question string) (*Result, error) {
	question = strings.TrimSpace(question)
	userID = strings.TrimSpace(userID)
	if question == "" {
		return nil, ErrQuestionRequired
	}
	if s.llm == nil {
		s.writeLog(ctx, userID, question, "", "", statusLLMError, ErrLLMNotConfigured.Error(), 0, 0)
		return nil, ErrLLMNotConfigured
	}
	if s.guard == nil {
		s.writeLog(ctx, userID, question, "", "", statusRejected, ErrUnsafeSQL.Error(), 0, 0)
		return nil, ErrUnsafeSQL
	}

	runCtx := ctx
	if s.timeout > 0 {
		var cancel context.CancelFunc
		runCtx, cancel = context.WithTimeout(ctx, s.timeout)
		defer cancel()
	}

	startedAt := time.Now()
	generatedSQL, err := s.llm.GenerateSQL(runCtx, question, s.schemaHint)
	if err != nil {
		s.writeLog(ctx, userID, question, generatedSQL, "", statusLLMError, err.Error(), 0, time.Since(startedAt))
		return nil, err
	}
	if looksLikeMultiTableQuery(generatedSQL) {
		s.writeLog(ctx, userID, question, generatedSQL, "", statusRejected, ErrMultiTableUnsupported.Error(), 0, time.Since(startedAt))
		return nil, ErrMultiTableUnsupported
	}

	safeSQL, err := s.guard.Inject(runCtx, generatedSQL, actor)
	if err != nil {
		rejectErr := mapGuardError(err)
		s.writeLog(ctx, userID, question, generatedSQL, "", statusRejected, rejectErr.Error(), 0, time.Since(startedAt))
		return nil, rejectErr
	}

	result, err := s.executeReadOnly(runCtx, safeSQL)
	if err != nil {
		s.writeLog(ctx, userID, question, generatedSQL, safeSQL, statusExecErr, err.Error(), 0, time.Since(startedAt))
		return nil, err
	}
	result.Question = question
	result.SQL = safeSQL
	s.writeLog(ctx, userID, question, generatedSQL, safeSQL, statusOK, "", int64(result.RowCount), time.Since(startedAt))
	return result, nil
}

func (s *Service) executeReadOnly(ctx context.Context, safeSQL string) (*Result, error) {
	if s.db == nil {
		return nil, errors.New("nil db")
	}
	query := strings.TrimSpace(safeSQL)
	if query == "" {
		return nil, ErrUnsafeSQL
	}
	query = strings.TrimSuffix(query, ";")
	limitedSQL := fmt.Sprintf("SELECT * FROM (%s) AS aiq LIMIT %d", query, positiveLimit(s.rowLimit, defaultRowLimit))

	rows, err := s.db.WithContext(ctx).Raw(limitedSQL).Rows()
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	resultRows := make([]map[string]interface{}, 0)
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
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &Result{
		Columns:  columns,
		Rows:     resultRows,
		RowCount: len(resultRows),
	}, nil
}

func normalizeSQLValue(value interface{}) interface{} {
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
	if s.db == nil {
		return
	}
	log := &entities.AIQueryLog{
		ID:           uuid.NewString(),
		UserID:       userID,
		Question:     question,
		GeneratedSQL: generatedSQL,
		ExecutedSQL:  executedSQL,
		Status:       status,
		RejectReason: strings.TrimSpace(rejectReason),
		RowCount:     rowCount,
		DurationMs:   duration.Milliseconds(),
		CreatedAt:    time.Now().UTC(),
	}
	_ = s.db.WithContext(ctx).Create(log).Error
}

func mapGuardError(err error) error {
	if err == nil {
		return nil
	}
	message := err.Error()
	switch {
	case strings.Contains(message, "multi-table queries not supported"):
		return ErrMultiTableUnsupported
	case strings.Contains(strings.ToUpper(message), "UNSAFE_SQL"):
		return ErrUnsafeSQL
	case errors.Is(err, domainai.ErrUnsafeSQL):
		return ErrUnsafeSQL
	default:
		return ErrUnsupportedQuery
	}
}

func positiveLimit(limit int, fallback int) int {
	if limit > 0 {
		return limit
	}
	return fallback
}

func defaultSchemaHint() string {
	return strings.TrimSpace(`
Allowed tables (single-table SELECT only):
- order_requests(id, no, status, store_id, org_node_id, total_amount_cents, created_by, created_at, updated_at)
- store_transfers(id, no, status, from_store_id, to_store_id, org_node_id, total_amount_cents, created_by, created_at, updated_at)
- stock_damages(id, no, status, store_id, org_node_id, total_amount_cents, reason, created_by, created_at, updated_at)
- stores(id, org_node_id, warehouse_id, contact, address, timezone, status, created_at, updated_at)

Rules:
- Output exactly one SQL SELECT statement.
- Never use JOIN, UNION, subquery write statements, comments, markdown fences, or multiple statements.
- Prefer aggregate analytics with WHERE / GROUP BY / ORDER BY / LIMIT.
`)
}

func looksLikeMultiTableQuery(sql string) bool {
	normalized := " " + strings.ToLower(strings.TrimSpace(sql)) + " "
	return strings.Contains(normalized, " join ") || strings.Contains(normalized, " union ")
}
