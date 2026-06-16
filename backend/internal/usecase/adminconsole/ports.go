package adminconsole

import (
	"context"
	"errors"

	"cloudpsi-backend/internal/usecase/shared"
)

var ErrAIModelListerNotConfigured = errors.New("AI_MODEL_LISTER_NOT_CONFIGURED")

type AIModelLister interface {
	ListModels(ctx context.Context, settings shared.AISettings) ([]string, error)
}

type AIModelListerFunc func(ctx context.Context, settings shared.AISettings) ([]string, error)

func (f AIModelListerFunc) ListModels(ctx context.Context, settings shared.AISettings) ([]string, error) {
	return f(ctx, settings)
}
