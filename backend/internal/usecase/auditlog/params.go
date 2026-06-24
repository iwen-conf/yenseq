package auditlog

import authdomain "cloudpsi-backend/internal/domain/auth"

type ListParams struct {
	DocType string
	DocID   string
	ActorID string
	Limit   int
	Actor   *authdomain.ActorScope
}
