package wechatnotify

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"cloudpsi-backend/configs"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
)

type Service struct {
	sender             Sender
	workflowTemplateID string
	rejectedTemplateID string
	users              repositories.User
	identities         repositories.UserIdentityBinding
	orderRequests      repositories.OrderRequest
	storeTransfers     repositories.StoreTransfer
	stockDamages       repositories.StockDamage
	adHocPurchases     repositories.AdHocPurchase
	assetClaims        repositories.AssetClaim
	assetRepairs       repositories.AssetRepair
	assetScraps        repositories.AssetScrap
	workflowTasks      repositories.WorkflowTask
}

type documentMeta struct {
	RefType   string
	RefID     string
	No        string
	Title     string
	CreatedBy string
}

func New(
	wechatCfg configs.WechatConfig,
	miniappCfg configs.MiniappConfig,
	cache TokenCache,
	users repositories.User,
	identities repositories.UserIdentityBinding,
	orderRequests repositories.OrderRequest,
	storeTransfers repositories.StoreTransfer,
	stockDamages repositories.StockDamage,
	adHocPurchases repositories.AdHocPurchase,
	assetClaims repositories.AssetClaim,
	assetRepairs repositories.AssetRepair,
	assetScraps repositories.AssetScrap,
	workflowTasks repositories.WorkflowTask,
) Contract {
	// 1. 调用“NewWithSender”生成并返回“wechatnotify.New”的业务处理结果
	return NewWithSender(
		NewWechatAPISender(APIConfig{
			AppID:                    wechatCfg.MiniProgramAppID,
			AppSecret:                wechatCfg.MiniProgramAppSecret,
			AccessTokenEndpoint:      wechatCfg.AccessTokenEndpoint,
			SubscribeMessageEndpoint: wechatCfg.SubscribeMessageEndpoint,
			Timeout:                  wechatCfg.SubscribeMessageTimeout,
		}, cache),
		miniappCfg,
		users,
		identities,
		orderRequests,
		storeTransfers,
		stockDamages,
		adHocPurchases,
		assetClaims,
		assetRepairs,
		assetScraps,
		workflowTasks,
	)
}

func NewWithSender(
	sender Sender,
	miniappCfg configs.MiniappConfig,
	users repositories.User,
	identities repositories.UserIdentityBinding,
	orderRequests repositories.OrderRequest,
	storeTransfers repositories.StoreTransfer,
	stockDamages repositories.StockDamage,
	adHocPurchases repositories.AdHocPurchase,
	assetClaims repositories.AssetClaim,
	assetRepairs repositories.AssetRepair,
	assetScraps repositories.AssetScrap,
	workflowTasks repositories.WorkflowTask,
) Contract {
	// 1. 调用“strings.TrimSpace”生成并返回“wechatnotify.NewWithSender”的业务处理结果
	return &Service{
		sender:             sender,
		workflowTemplateID: strings.TrimSpace(miniappCfg.WorkflowSubscribeTemplateID),
		rejectedTemplateID: strings.TrimSpace(miniappCfg.RejectedSubscribeTemplateID),
		users:              users,
		identities:         identities,
		orderRequests:      orderRequests,
		storeTransfers:     storeTransfers,
		stockDamages:       stockDamages,
		adHocPurchases:     adHocPurchases,
		assetClaims:        assetClaims,
		assetRepairs:       assetRepairs,
		assetScraps:        assetScraps,
		workflowTasks:      workflowTasks,
	}
}

func (s *Service) NotifyWorkflowTasks(ctx context.Context, inst *workflowdomain.Instance, tasks []entities.WorkflowTask) error {
	// 1. 调用“s.enabled”校验“wechatnotify.NotifyWorkflowTasks”的业务前置条件或分支条件
	if !s.enabled(s.workflowTemplateID) || inst == nil || len(tasks) == 0 {
		return nil
	}
	// 2. 调用“s.loadDocumentMeta”获取或更新“wechatnotify.NotifyWorkflowTasks”的业务数据
	meta, err := s.loadDocumentMeta(ctx, inst.Biz.Type, inst.Biz.ID)
	// 3. 在“wechatnotify.NotifyWorkflowTasks”中校验业务分支条件
	if err != nil || meta == nil {
		return err
	}
	// 4. 调用“firstNonEmpty”获取或更新“wechatnotify.NotifyWorkflowTasks”的业务数据
	startedBy := firstNonEmpty(s.userDisplayName(ctx, inst.StartedBy), inst.StartedBy)
	// 5. 调用“s.wechatOpenID”遍历并处理“wechatnotify.NotifyWorkflowTasks”的业务数据
	for _, task := range tasks {
		if task.CandidateUserID == nil {
			continue
		}
		openID, ok, err := s.wechatOpenID(ctx, *task.CandidateUserID)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		if err := s.sender.SendSubscribeMessage(ctx, SubscribeMessage{
			ToUser:     openID,
			TemplateID: s.workflowTemplateID,
			Page:       fmt.Sprintf("packages/workflow/detail/index?id=%s", url.QueryEscape(task.ID)),
			Data: map[string]TemplateValue{
				"thing1":  {Value: limitRunes(workflowNodeLabel(task.Node), 20)},
				"thing2":  {Value: limitRunes(meta.Title+" "+firstNonEmpty(meta.No, meta.RefID), 20)},
				"thing3":  {Value: limitRunes(startedBy, 20)},
				"time4":   {Value: formatWechatTime(task.CreatedAt)},
				"phrase5": {Value: limitRunes("待处理", 5)},
			},
		}); err != nil {
			return err
		}
	}
	// 6. 返回“wechatnotify.NotifyWorkflowTasks”的业务处理结果
	return nil
}

func (s *Service) NotifyDocumentRejected(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error {
	// 1. 调用“s.enabled”校验“wechatnotify.NotifyDocumentRejected”的业务前置条件或分支条件
	if !s.enabled(s.rejectedTemplateID) || inst == nil {
		return nil
	}
	// 2. 调用“s.loadDocumentMeta”获取或更新“wechatnotify.NotifyDocumentRejected”的业务数据
	meta, err := s.loadDocumentMeta(ctx, inst.BizType, inst.BizID)
	// 3. 在“wechatnotify.NotifyDocumentRejected”中校验业务分支条件
	if err != nil || meta == nil {
		return err
	}
	// 4. 调用“s.wechatOpenID”获取或更新“wechatnotify.NotifyDocumentRejected”的业务数据
	openID, ok, err := s.wechatOpenID(ctx, meta.CreatedBy)
	// 5. 在“wechatnotify.NotifyDocumentRejected”中校验业务分支条件
	if err != nil {
		return err
	}
	// 6. 在“wechatnotify.NotifyDocumentRejected”中校验业务分支条件
	if !ok {
		return nil
	}
	// 7. 在“wechatnotify.NotifyDocumentRejected”中计算并保存业务中间结果
	comment := "请修改后重新提交"
	// 8. 调用“s.rejectComment”校验“wechatnotify.NotifyDocumentRejected”的业务前置条件或分支条件
	if loaded, err := s.rejectComment(ctx, inst.ID); err != nil {
		return err
	} else if strings.TrimSpace(loaded) != "" {
		comment = loaded
	}
	// 9. 调用“firstNonEmpty”获取或更新“wechatnotify.NotifyDocumentRejected”的业务数据
	actorName := firstNonEmpty(s.userDisplayName(ctx, actorID), actorID)
	// 10. 调用“UTC”获取或更新“wechatnotify.NotifyDocumentRejected”的业务数据
	occurredAt := time.Now().UTC()
	// 11. 在“wechatnotify.NotifyDocumentRejected”中校验业务分支条件
	if inst.FinishedAt != nil {
		occurredAt = *inst.FinishedAt
	}
	// 12. 调用“s.sender.SendSubscribeMessage”生成并返回“wechatnotify.NotifyDocumentRejected”的业务处理结果
	return s.sender.SendSubscribeMessage(ctx, SubscribeMessage{
		ToUser:     openID,
		TemplateID: s.rejectedTemplateID,
		Page:       documentPage(meta),
		Data: map[string]TemplateValue{
			"thing1":  {Value: limitRunes(meta.Title+" "+firstNonEmpty(meta.No, meta.RefID), 20)},
			"thing2":  {Value: limitRunes(actorName, 20)},
			"thing3":  {Value: limitRunes(comment, 20)},
			"time4":   {Value: formatWechatTime(occurredAt)},
			"phrase5": {Value: limitRunes("已驳回", 5)},
		},
	})
}

func (s *Service) enabled(templateID string) bool {
	// 1. 调用“s.sender.Enabled”生成并返回“wechatnotify.enabled”的业务处理结果
	return s != nil && s.sender != nil && s.sender.Enabled() && strings.TrimSpace(templateID) != ""
}

func (s *Service) wechatOpenID(ctx context.Context, userID string) (string, bool, error) {
	// 1. 在“wechatnotify.wechatOpenID”中校验业务分支条件
	if s.users == nil {
		return "", false, nil
	}
	// 2. 调用“s.users.GetByID”获取或更新“wechatnotify.wechatOpenID”的业务数据
	user, err := s.users.GetByID(ctx, strings.TrimSpace(userID))
	// 3. 在“wechatnotify.wechatOpenID”中校验业务分支条件
	if err != nil || user == nil {
		return "", false, err
	}
	// 4. 调用“strings.TrimSpace”校验“wechatnotify.wechatOpenID”的业务前置条件或分支条件
	if strings.TrimSpace(user.Status) == "disabled" || strings.TrimSpace(user.Status) == "inactive" {
		return "", false, nil
	}
	// 5. 调用“s.identities.GetByUserProvider”校验“wechatnotify.wechatOpenID”的业务前置条件或分支条件
	if s.identities != nil {
		binding, err := s.identities.GetByUserProvider(ctx, strings.TrimSpace(user.ID), "wechat")
		if err != nil {
			return "", false, err
		}
		if binding != nil && strings.TrimSpace(binding.Subject) != "" {
			return strings.TrimSpace(binding.Subject), true, nil
		}
	}
	// 6. 在“wechatnotify.wechatOpenID”中计算并保存业务中间结果
	subject := ""
	// 7. 调用“strings.TrimSpace”校验“wechatnotify.wechatOpenID”的业务前置条件或分支条件
	if user.OIDCSubject != nil {
		subject = strings.TrimSpace(*user.OIDCSubject)
	}
	// 8. 调用“strings.TrimPrefix”获取或更新“wechatnotify.wechatOpenID”的业务数据
	openID := strings.TrimPrefix(subject, "wechat:")
	// 9. 调用“strings.TrimSpace”校验“wechatnotify.wechatOpenID”的业务前置条件或分支条件
	if openID == subject || strings.TrimSpace(openID) == "" {
		return "", false, nil
	}
	// 10. 调用“strings.TrimSpace”生成并返回“wechatnotify.wechatOpenID”的业务处理结果
	return strings.TrimSpace(openID), true, nil
}

func (s *Service) userDisplayName(ctx context.Context, userID string) string {
	// 1. 调用“strings.TrimSpace”校验“wechatnotify.userDisplayName”的业务前置条件或分支条件
	if s.users == nil || strings.TrimSpace(userID) == "" {
		return ""
	}
	// 2. 调用“s.users.GetByID”获取或更新“wechatnotify.userDisplayName”的业务数据
	user, err := s.users.GetByID(ctx, strings.TrimSpace(userID))
	// 3. 在“wechatnotify.userDisplayName”中校验业务分支条件
	if err != nil || user == nil {
		return ""
	}
	// 4. 调用“firstNonEmpty”生成并返回“wechatnotify.userDisplayName”的业务处理结果
	return firstNonEmpty(user.Nickname, user.Email, user.ID)
}

func (s *Service) loadDocumentMeta(ctx context.Context, bizType, bizID string) (*documentMeta, error) {
	// 1. 调用“workflowBizType”获取或更新“wechatnotify.loadDocumentMeta”的业务数据
	switch workflowBizType(bizType) {
	case "order_request":
		if s.orderRequests == nil {
			return nil, nil
		}
		doc, err := s.orderRequests.GetByID(ctx, nil, bizID)
		if err != nil || doc == nil {
			return nil, err
		}
		return &documentMeta{RefType: "OrderRequest", RefID: doc.ID, No: doc.No, Title: "订货单", CreatedBy: doc.CreatedBy}, nil
	case "store_transfer":
		if s.storeTransfers == nil {
			return nil, nil
		}
		doc, err := s.storeTransfers.GetByID(ctx, nil, bizID)
		if err != nil || doc == nil {
			return nil, err
		}
		return &documentMeta{RefType: "StoreTransfer", RefID: doc.ID, No: doc.No, Title: "调拨单", CreatedBy: doc.CreatedBy}, nil
	case "stock_damage":
		if s.stockDamages == nil {
			return nil, nil
		}
		doc, err := s.stockDamages.GetByID(ctx, nil, bizID)
		if err != nil || doc == nil {
			return nil, err
		}
		return &documentMeta{RefType: "StockDamage", RefID: doc.ID, No: doc.No, Title: "报损单", CreatedBy: doc.CreatedBy}, nil
	case "ad_hoc_purchase":
		if s.adHocPurchases == nil {
			return nil, nil
		}
		doc, err := s.adHocPurchases.GetByID(ctx, nil, bizID)
		if err != nil || doc == nil {
			return nil, err
		}
		return &documentMeta{RefType: "AdHocPurchase", RefID: doc.ID, No: doc.No, Title: "临采单", CreatedBy: doc.CreatedBy}, nil
	case "asset_claim":
		if s.assetClaims == nil {
			return nil, nil
		}
		doc, err := s.assetClaims.GetByID(ctx, nil, bizID)
		if err != nil || doc == nil {
			return nil, err
		}
		return &documentMeta{RefType: "AssetClaim", RefID: doc.ID, No: doc.No, Title: "资产领用单", CreatedBy: doc.RequesterID}, nil
	case "asset_repair":
		if s.assetRepairs == nil {
			return nil, nil
		}
		doc, err := s.assetRepairs.GetByID(ctx, nil, bizID)
		if err != nil || doc == nil {
			return nil, err
		}
		return &documentMeta{RefType: "AssetRepair", RefID: doc.ID, No: doc.No, Title: "资产维修单", CreatedBy: doc.RequesterID}, nil
	case "asset_scrap":
		if s.assetScraps == nil {
			return nil, nil
		}
		doc, err := s.assetScraps.GetByID(ctx, nil, bizID)
		if err != nil || doc == nil {
			return nil, err
		}
		return &documentMeta{RefType: "AssetScrap", RefID: doc.ID, No: doc.No, Title: "资产报废单", CreatedBy: doc.RequesterID}, nil
	default:
		return nil, nil
	}
}

func (s *Service) rejectComment(ctx context.Context, instanceID string) (string, error) {
	// 1. 在“wechatnotify.rejectComment”中校验业务分支条件
	if s.workflowTasks == nil {
		return "", nil
	}
	// 2. 调用“s.workflowTasks.ListByInstance”获取或更新“wechatnotify.rejectComment”的业务数据
	tasks, err := s.workflowTasks.ListByInstance(ctx, strings.TrimSpace(instanceID))
	// 3. 在“wechatnotify.rejectComment”中校验业务分支条件
	if err != nil {
		return "", err
	}
	// 4. 调用“len”遍历并处理“wechatnotify.rejectComment”的业务数据
	for idx := range tasks {
		task := tasks[len(tasks)-1-idx]
		if task.Action == "reject" && task.Status == "done" {
			return strings.TrimSpace(task.Comment), nil
		}
	}
	// 5. 返回“wechatnotify.rejectComment”的业务处理结果
	return "", nil
}

func workflowBizType(value string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“wechatnotify.workflowBizType”的业务数据
	switch strings.TrimSpace(value) {
	case "OrderRequest", "order_request":
		return "order_request"
	case "StoreTransfer", "store_transfer":
		return "store_transfer"
	case "StockDamage", "stock_damage":
		return "stock_damage"
	case "AdHocPurchase", "ad_hoc_purchase":
		return "ad_hoc_purchase"
	case "AssetClaim", "asset_claim":
		return "asset_claim"
	case "AssetRepair", "asset_repair":
		return "asset_repair"
	case "AssetScrap", "asset_scrap":
		return "asset_scrap"
	default:
		return strings.TrimSpace(value)
	}
}

func workflowNodeLabel(node string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“wechatnotify.workflowNodeLabel”的业务数据
	switch strings.TrimSpace(node) {
	case "store_manager_review":
		return "店长审批"
	case "biz_review":
		return "业务审批"
	case "admin_review":
		return "管理员审批"
	case "owner_approve":
		return "老板审批"
	case "supply_chain_execute":
		return "供应链执行"
	default:
		return firstNonEmpty(strings.TrimSpace(node), "待办审批")
	}
}

func documentPage(meta *documentMeta) string {
	// 1. 在“wechatnotify.documentPage”中校验业务分支条件
	if meta == nil {
		return "pages/home/index"
	}
	// 2. 调用“fmt.Sprintf”获取或更新“wechatnotify.documentPage”的业务数据
	switch meta.RefType {
	case "OrderRequest":
		return fmt.Sprintf("packages/order/detail/index?id=%s", url.QueryEscape(meta.RefID))
	default:
		return "pages/home/index"
	}
}

func formatWechatTime(value time.Time) string {
	// 1. 调用“value.IsZero”校验“wechatnotify.formatWechatTime”的业务前置条件或分支条件
	if value.IsZero() {
		value = time.Now()
	}
	// 2. 调用“Format”生成并返回“wechatnotify.formatWechatTime”的业务处理结果
	return value.Local().Format("2006-01-02 15:04")
}

func limitRunes(value string, limit int) string {
	// 1. 调用“strings.TrimSpace”获取或更新“wechatnotify.limitRunes”的业务数据
	value = strings.TrimSpace(value)
	// 2. 调用“utf8.RuneCountInString”校验“wechatnotify.limitRunes”的业务前置条件或分支条件
	if limit <= 0 || utf8.RuneCountInString(value) <= limit {
		return value
	}
	// 3. 在“wechatnotify.limitRunes”中计算并保存业务中间结果
	runes := []rune(value)
	// 4. 调用“string”生成并返回“wechatnotify.limitRunes”的业务处理结果
	return string(runes[:limit])
}

func firstNonEmpty(values ...string) string {
	// 1. 调用“strings.TrimSpace”遍历并处理“wechatnotify.firstNonEmpty”的业务数据
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	// 2. 返回“wechatnotify.firstNonEmpty”的业务处理结果
	return ""
}
