package adminconsole

import (
	"context"

	"cloudpsi-backend/internal/usecase/shared"
)

type Contract interface {
	Get(ctx context.Context) (*shared.AdminConsoleSettings, error)
	Update(ctx context.Context, settings shared.AdminConsoleSettings) (*shared.AdminConsoleSettings, error)
}
