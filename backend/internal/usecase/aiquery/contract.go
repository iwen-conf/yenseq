package aiquery

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
)

type Contract interface {
	Run(ctx context.Context, actor *authdomain.ActorScope, userID, question string) (*Result, error)
}
