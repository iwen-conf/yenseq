package adminconsole

import (
	"context"

	"cloudpsi-backend/internal/usecase/shared"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) Contract {
	return &Service{db: db}
}

func (s *Service) Get(ctx context.Context) (*shared.AdminConsoleSettings, error) {
	return shared.LoadAdminConsoleSettings(ctx, s.db)
}

func (s *Service) Update(ctx context.Context, settings shared.AdminConsoleSettings) (*shared.AdminConsoleSettings, error) {
	if err := shared.ValidateAdminConsoleSettings(settings); err != nil {
		return nil, err
	}
	if err := shared.SaveAdminConsoleSettings(ctx, s.db, settings); err != nil {
		return nil, err
	}
	return &settings, nil
}
