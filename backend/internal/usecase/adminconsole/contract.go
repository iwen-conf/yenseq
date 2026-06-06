package adminconsole

import (
	"context"

	"cloudpsi-backend/internal/usecase/shared"
)

type Contract interface {
	Get(ctx context.Context) (*shared.AdminConsoleSettings, error)
	Update(ctx context.Context, settings shared.AdminConsoleSettings) (*shared.AdminConsoleSettings, error)
	GetAISettings(ctx context.Context) (*shared.AISettings, error)
	UpdateAISettings(ctx context.Context, settings shared.AISettings) (*shared.AISettings, error)
	ListAIModels(ctx context.Context, settings shared.AISettings) (*shared.AIModelList, error)
	GetOnePassKeySettings(ctx context.Context) (*shared.OnePassKeySettings, error)
	UpdateOnePassKeySettings(ctx context.Context, settings shared.OnePassKeySettings) (*shared.OnePassKeySettings, error)
}
