package adminconsole

import (
	"context"
	"strings"

	"cloudpsi-backend/internal/domain/repositories"
	llmclient "cloudpsi-backend/internal/infrastructure/gateways/llm"
	"cloudpsi-backend/internal/usecase/shared"
)

type Service struct {
	q            repositories.Querier
	aiBaseConfig llmclient.Config
}

func New(q repositories.Querier) Contract {
	return &Service{q: q}
}

func (s *Service) WithAIBaseConfig(cfg llmclient.Config) {
	if s == nil {
		return
	}
	s.aiBaseConfig = cfg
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

func (s *Service) GetAISettings(ctx context.Context) (*shared.AISettings, error) {
	return shared.LoadAISettingsWithDefault(ctx, s.q, s.defaultAISettings())
}

func (s *Service) UpdateAISettings(ctx context.Context, settings shared.AISettings) (*shared.AISettings, error) {
	settings = mergeWithDefaultAISettings(s.defaultAISettings(), settings)
	if err := shared.ValidateAISettings(settings); err != nil {
		return nil, err
	}
	if err := shared.SaveAISettings(ctx, s.q, settings); err != nil {
		return nil, err
	}
	return shared.LoadAISettingsWithDefault(ctx, s.q, s.defaultAISettings())
}

func (s *Service) ListAIModels(ctx context.Context, settings shared.AISettings) (*shared.AIModelList, error) {
	settings = mergeWithDefaultAISettings(s.defaultAISettings(), settings)
	if err := shared.ValidateAISettingsForModelList(settings); err != nil {
		return nil, err
	}
	modelIDs, err := llmclient.ListModels(ctx, llmclient.Config{
		Provider: settings.Protocol,
		Endpoint: settings.BaseURL,
		Model:    settings.Model,
		APIKey:   settings.APIKey,
	}, nil)
	if err != nil {
		return nil, err
	}
	models := make([]shared.AIModel, 0, len(modelIDs))
	for _, id := range modelIDs {
		models = append(models, shared.AIModel{ID: id})
	}
	return &shared.AIModelList{Models: models}, nil
}

func (s *Service) GetOnePassKeySettings(ctx context.Context) (*shared.OnePassKeySettings, error) {
	return shared.LoadOnePassKeySettings(ctx, s.q)
}

func (s *Service) UpdateOnePassKeySettings(ctx context.Context, settings shared.OnePassKeySettings) (*shared.OnePassKeySettings, error) {
	if err := shared.ValidateOnePassKeySettings(settings); err != nil {
		return nil, err
	}
	if err := shared.SaveOnePassKeySettings(ctx, s.q, settings); err != nil {
		return nil, err
	}
	return shared.LoadOnePassKeySettings(ctx, s.q)
}

func (s *Service) defaultAISettings() shared.AISettings {
	if s == nil {
		return shared.DefaultAISettings()
	}
	return shared.AISettingsFromValues(
		s.aiBaseConfig.Provider,
		s.aiBaseConfig.Endpoint,
		s.aiBaseConfig.Model,
		s.aiBaseConfig.APIKey,
	)
}

func mergeWithDefaultAISettings(defaults, current shared.AISettings) shared.AISettings {
	if strings.TrimSpace(current.Protocol) == "" {
		current.Protocol = defaults.Protocol
	} else {
		current.Protocol = shared.NormalizeAIProtocol(current.Protocol)
	}
	if strings.TrimSpace(current.BaseURL) == "" {
		current.BaseURL = defaults.BaseURL
	}
	if strings.TrimSpace(current.APIKey) == "" {
		current.APIKey = defaults.APIKey
	}
	if strings.TrimSpace(current.Model) == "" {
		current.Model = defaults.Model
	}
	return current
}
