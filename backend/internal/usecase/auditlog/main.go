package auditlog

import (
	"context"
	"strings"

	"cloudpsi-backend/internal/domain/entities"
	"gorm.io/gorm"
)

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) Contract { return &Service{db: db} }

func (s *Service) List(ctx context.Context, p ListParams) ([]entities.AuditLog, error) {
	limit := p.Limit
	if limit <= 0 {
		limit = 100
	}
	q := s.db.WithContext(ctx).Order("created_at desc").Limit(limit)
	if v := strings.TrimSpace(p.DocType); v != "" {
		q = q.Where("doc_type = ?", v)
	}
	if v := strings.TrimSpace(p.DocID); v != "" {
		q = q.Where("doc_id = ?", v)
	}
	if v := strings.TrimSpace(p.ActorID); v != "" {
		q = q.Where("actor_id = ?", v)
	}
	var logs []entities.AuditLog
	if err := q.Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}
