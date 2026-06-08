package auditlog

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
)

type Service struct{ q repositories.Querier }

func New(q repositories.Querier) Contract { return &Service{q: q} }

func (s *Service) List(ctx context.Context, p ListParams) ([]entities.AuditLog, error) {
	if s == nil || s.q == nil {
		return nil, errors.New("nil db")
	}
	limit := p.Limit
	if limit <= 0 {
		limit = 100
	}
	query := strings.Builder{}
	query.WriteString(`
		SELECT
			a.id,
			a.action,
			a.doc_type,
			a.doc_id,
			a.doc_no,
			a.actor_id,
			COALESCE(NULLIF(u.nickname, ''), u.email, '') AS actor_name,
			a.detail_json,
			a.created_at
		FROM audit_logs a
		LEFT JOIN users u ON u.id = a.actor_id
		WHERE 1 = 1
	`)
	args := make([]any, 0, 4)
	addFilter := func(column string, value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		args = append(args, value)
		query.WriteString(" AND ")
		query.WriteString(column)
		query.WriteString(" = $")
		query.WriteString(strconv.Itoa(len(args)))
	}
	if v := strings.TrimSpace(p.DocType); v != "" {
		addFilter("a.doc_type", v)
	}
	if v := strings.TrimSpace(p.DocID); v != "" {
		addFilter("a.doc_id", v)
	}
	if v := strings.TrimSpace(p.ActorID); v != "" {
		addFilter("a.actor_id", v)
	}
	args = append(args, limit)
	query.WriteString(" ORDER BY a.created_at DESC, a.id DESC LIMIT $")
	query.WriteString(strconv.Itoa(len(args)))

	rows, err := s.q.Query(ctx, query.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]entities.AuditLog, 0)
	for rows.Next() {
		var log entities.AuditLog
		if err := rows.Scan(&log.ID, &log.Action, &log.DocType, &log.DocID, &log.DocNo, &log.ActorID, &log.ActorName, &log.DetailJSON, &log.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return logs, nil
}
