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

func New(q repositories.Querier) Contract {
	// 1. 返回“auditlog.New”的业务处理结果
	return &Service{q: q}
}

func (s *Service) List(ctx context.Context, p ListParams) ([]entities.AuditLog, error) {
	// 1. 调用“errors.New”校验“auditlog.List”的业务前置条件或分支条件
	if s == nil || s.q == nil {
		return nil, errors.New("nil db")
	}
	// 2. 在“auditlog.List”中计算并保存业务中间结果
	limit := p.Limit
	// 3. 在“auditlog.List”中校验业务分支条件
	if limit <= 0 {
		limit = 100
	}
	// 4. 在“auditlog.List”中计算并保存业务中间结果
	query := strings.Builder{}
	// 5. 调用“query.WriteString”获取或更新“auditlog.List”的业务数据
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
	// 6. 调用“make”获取或更新“auditlog.List”的业务数据
	args := make([]any, 0, 4)
	// 7. 调用“strings.TrimSpace”获取或更新“auditlog.List”的业务数据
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
	// 8. 调用“strings.TrimSpace”校验“auditlog.List”的业务前置条件或分支条件
	if v := strings.TrimSpace(p.DocType); v != "" {
		addFilter("a.doc_type", v)
	}
	// 9. 调用“strings.TrimSpace”校验“auditlog.List”的业务前置条件或分支条件
	if v := strings.TrimSpace(p.DocID); v != "" {
		addFilter("a.doc_id", v)
	}
	// 10. 调用“strings.TrimSpace”校验“auditlog.List”的业务前置条件或分支条件
	if v := strings.TrimSpace(p.ActorID); v != "" {
		addFilter("a.actor_id", v)
	}
	// 11. 调用“append”获取或更新“auditlog.List”的业务数据
	args = append(args, limit)
	// 12. 调用“query.WriteString”获取或更新“auditlog.List”的业务数据
	query.WriteString(" ORDER BY a.created_at DESC, a.id DESC LIMIT $")
	// 13. 调用“query.WriteString”获取或更新“auditlog.List”的业务数据
	query.WriteString(strconv.Itoa(len(args)))

	// 14. 调用“s.q.Query”获取或更新“auditlog.List”的业务数据
	rows, err := s.q.Query(ctx, query.String(), args...)
	// 15. 在“auditlog.List”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 16. 调用“rows.Close”获取或更新“auditlog.List”的业务数据
	defer rows.Close()

	// 17. 调用“make”获取或更新“auditlog.List”的业务数据
	logs := make([]entities.AuditLog, 0)
	// 18. 调用“rows.Next”遍历并处理“auditlog.List”的业务数据
	for rows.Next() {
		var log entities.AuditLog
		if err := rows.Scan(&log.ID, &log.Action, &log.DocType, &log.DocID, &log.DocNo, &log.ActorID, &log.ActorName, &log.DetailJSON, &log.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	// 19. 调用“rows.Err”校验“auditlog.List”的业务前置条件或分支条件
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 20. 返回“auditlog.List”的业务处理结果
	return logs, nil
}
