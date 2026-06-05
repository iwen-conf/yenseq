package adminconsole

import (
	"context"

	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/usecase/shared"
)

type Service struct {
	q repositories.Querier
}

func NewService(q repositories.Querier) Contract {
	return &Service{q: q}
}

func (s *Service) Get(ctx context.Context) (*shared.AdminConsoleSettings, error) {
	return shared.LoadAdminConsoleSettings(ctx, s.q)
}

func (s *Service) Update(ctx context.Context, settings shared.AdminConsoleSettings) (*shared.AdminConsoleSettings, error) {
	if err := shared.ValidateAdminConsoleSettings(settings); err != nil {
		return nil, err
	}
	if err := shared.SaveAdminConsoleSettings(ctx, s.q, settings); err != nil {
		return nil, err
	}
	return &settings, nil
}
