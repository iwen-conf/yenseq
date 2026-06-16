package adminconsole

import (
	"context"
	"strings"

	"cloudpsi-backend/internal/domain/repositories"
	"cloudpsi-backend/internal/usecase/shared"
)

type Service struct {
	q           repositories.Querier
	modelLister AIModelLister
}

func New(q repositories.Querier) Contract {
	// 1. 返回“adminconsole.New”的业务处理结果
	return &Service{q: q}
}

func (s *Service) WithAIModelLister(lister AIModelLister) *Service {
	// 1. 在“adminconsole.WithAIModelLister”中计算并保存业务中间结果
	s.modelLister = lister
	// 2. 返回“adminconsole.WithAIModelLister”的业务处理结果
	return s
}

func (s *Service) Get(ctx context.Context) (*shared.AdminConsoleSettings, error) {
	// 1. 调用“shared.LoadAdminConsoleSettings”生成并返回“adminconsole.Get”的业务处理结果
	return shared.LoadAdminConsoleSettings(ctx, s.q)
}

func (s *Service) Update(ctx context.Context, settings shared.AdminConsoleSettings) (*shared.AdminConsoleSettings, error) {
	// 1. 调用“shared.ValidateAdminConsoleSettings”校验“adminconsole.Update”的业务前置条件或分支条件
	if err := shared.ValidateAdminConsoleSettings(settings); err != nil {
		return nil, err
	}
	// 2. 调用“shared.SaveAdminConsoleSettings”校验“adminconsole.Update”的业务前置条件或分支条件
	if err := shared.SaveAdminConsoleSettings(ctx, s.q, settings); err != nil {
		return nil, err
	}
	// 3. 调用“shared.LoadAdminConsoleSettings”生成并返回“adminconsole.Update”的业务处理结果
	return shared.LoadAdminConsoleSettings(ctx, s.q)
}

func (s *Service) GetAISettings(ctx context.Context) (*shared.AISettings, error) {
	// 1. 调用“shared.LoadAISettingsWithDefault”生成并返回“adminconsole.GetAISettings”的业务处理结果
	return shared.LoadAISettingsWithDefault(ctx, s.q, s.defaultAISettings())
}

func (s *Service) UpdateAISettings(ctx context.Context, settings shared.AISettings) (*shared.AISettings, error) {
	// 1. 调用“mergeWithDefaultAISettings”获取或更新“adminconsole.UpdateAISettings”的业务数据
	settings = mergeWithDefaultAISettings(s.defaultAISettings(), settings)
	// 2. 调用“shared.ValidateAISettings”校验“adminconsole.UpdateAISettings”的业务前置条件或分支条件
	if err := shared.ValidateAISettings(settings); err != nil {
		return nil, err
	}
	// 3. 调用“shared.SaveAISettings”校验“adminconsole.UpdateAISettings”的业务前置条件或分支条件
	if err := shared.SaveAISettings(ctx, s.q, settings); err != nil {
		return nil, err
	}
	// 4. 调用“shared.LoadAISettingsWithDefault”生成并返回“adminconsole.UpdateAISettings”的业务处理结果
	return shared.LoadAISettingsWithDefault(ctx, s.q, s.defaultAISettings())
}

func (s *Service) ListAIModels(ctx context.Context, settings shared.AISettings) (*shared.AIModelList, error) {
	// 1. 调用“mergeWithDefaultAISettings”获取或更新“adminconsole.ListAIModels”的业务数据
	settings = mergeWithDefaultAISettings(s.defaultAISettings(), settings)
	// 2. 调用“shared.ValidateAISettingsForModelList”校验“adminconsole.ListAIModels”的业务前置条件或分支条件
	if err := shared.ValidateAISettingsForModelList(settings); err != nil {
		return nil, err
	}
	// 3. 在“adminconsole.ListAIModels”中校验业务分支条件
	if s.modelLister == nil {
		return nil, ErrAIModelListerNotConfigured
	}
	// 4. 调用“s.modelLister.ListModels”获取或更新“adminconsole.ListAIModels”的业务数据
	modelIDs, err := s.modelLister.ListModels(ctx, settings)
	// 5. 在“adminconsole.ListAIModels”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 6. 调用“make”获取或更新“adminconsole.ListAIModels”的业务数据
	models := make([]shared.AIModel, 0, len(modelIDs))
	// 7. 调用“append”遍历并处理“adminconsole.ListAIModels”的业务数据
	for _, id := range modelIDs {
		models = append(models, shared.AIModel{ID: id})
	}
	// 8. 返回“adminconsole.ListAIModels”的业务处理结果
	return &shared.AIModelList{Models: models}, nil
}

func (s *Service) GetOnePassKeySettings(ctx context.Context) (*shared.OnePassKeySettings, error) {
	// 1. 调用“shared.LoadOnePassKeySettings”生成并返回“adminconsole.GetOnePassKeySettings”的业务处理结果
	return shared.LoadOnePassKeySettings(ctx, s.q)
}

func (s *Service) UpdateOnePassKeySettings(ctx context.Context, settings shared.OnePassKeySettings) (*shared.OnePassKeySettings, error) {
	// 1. 调用“shared.ValidateOnePassKeySettings”校验“adminconsole.UpdateOnePassKeySettings”的业务前置条件或分支条件
	if err := shared.ValidateOnePassKeySettings(settings); err != nil {
		return nil, err
	}
	// 2. 调用“shared.SaveOnePassKeySettings”校验“adminconsole.UpdateOnePassKeySettings”的业务前置条件或分支条件
	if err := shared.SaveOnePassKeySettings(ctx, s.q, settings); err != nil {
		return nil, err
	}
	// 3. 调用“shared.LoadOnePassKeySettings”生成并返回“adminconsole.UpdateOnePassKeySettings”的业务处理结果
	return shared.LoadOnePassKeySettings(ctx, s.q)
}

func (s *Service) defaultAISettings() shared.AISettings {
	// 1. 调用“shared.DefaultAISettings”生成并返回“adminconsole.defaultAISettings”的业务处理结果
	return shared.DefaultAISettings()
}

func mergeWithDefaultAISettings(defaults, current shared.AISettings) shared.AISettings {
	// 1. 调用“strings.TrimSpace”校验“adminconsole.mergeWithDefaultAISettings”的业务前置条件或分支条件
	if strings.TrimSpace(current.Protocol) == "" {
		current.Protocol = defaults.Protocol
	} else {
		current.Protocol = shared.NormalizeAIProtocol(current.Protocol)
	}
	// 2. 调用“strings.TrimSpace”校验“adminconsole.mergeWithDefaultAISettings”的业务前置条件或分支条件
	if strings.TrimSpace(current.BaseURL) == "" {
		current.BaseURL = defaults.BaseURL
	}
	// 3. 调用“strings.TrimSpace”校验“adminconsole.mergeWithDefaultAISettings”的业务前置条件或分支条件
	if strings.TrimSpace(current.APIKey) == "" {
		current.APIKey = defaults.APIKey
	}
	// 4. 调用“strings.TrimSpace”校验“adminconsole.mergeWithDefaultAISettings”的业务前置条件或分支条件
	if strings.TrimSpace(current.Model) == "" {
		current.Model = defaults.Model
	}
	// 5. 返回“adminconsole.mergeWithDefaultAISettings”的业务处理结果
	return current
}
