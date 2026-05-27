package auth

import "context"

type ScopeResolver interface {
	Resolve(ctx context.Context, userID string) (*ActorScope, error)
}
