package auditlog

import (
	"context"

	"cloudpsi-backend/internal/domain/entities"
)

type Contract interface {
	List(ctx context.Context, p ListParams) ([]entities.AuditLog, error)
}
