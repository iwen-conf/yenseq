package aiquery

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
)

type SQLGuard interface {
	Inject(ctx context.Context, rawSQL string, actor *authdomain.ActorScope) (string, error)
}
