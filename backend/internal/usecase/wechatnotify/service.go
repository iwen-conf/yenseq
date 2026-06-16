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
	if !s.enabled(s.workflowTemplateID) || inst == nil || len(tasks) == 0 {
		return nil
	}
	meta, err := s.loadDocumentMeta(ctx, inst.Biz.Type, inst.Biz.ID)
	if err != nil || meta == nil {
		return err
	}
	startedBy := firstNonEmpty(s.userDisplayName(ctx, inst.StartedBy), inst.StartedBy)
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
	return nil
}

func (s *Service) NotifyDocumentRejected(ctx context.Context, inst *entities.WorkflowInstance, actorID string) error {
	if !s.enabled(s.rejectedTemplateID) || inst == nil {
		return nil
	}
	meta, err := s.loadDocumentMeta(ctx, inst.BizType, inst.BizID)
	if err != nil || meta == nil {
		return err
	}
	openID, ok, err := s.wechatOpenID(ctx, meta.CreatedBy)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	comment := "请修改后重新提交"
	if loaded, err := s.rejectComment(ctx, inst.ID); err != nil {
		return err
	} else if strings.TrimSpace(loaded) != "" {
		comment = loaded
	}
	actorName := firstNonEmpty(s.userDisplayName(ctx, actorID), actorID)
	occurredAt := time.Now().UTC()
	if inst.FinishedAt != nil {
		occurredAt = *inst.FinishedAt
	}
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
	return s != nil && s.sender != nil && s.sender.Enabled() && strings.TrimSpace(templateID) != ""
}

func (s *Service) wechatOpenID(ctx context.Context, userID string) (string, bool, error) {
	if s.users == nil {
		return "", false, nil
	}
	user, err := s.users.GetByID(ctx, strings.TrimSpace(userID))
	if err != nil || user == nil {
		return "", false, err
	}
	if strings.TrimSpace(user.Status) == "disabled" || strings.TrimSpace(user.Status) == "inactive" {
		return "", false, nil
	}
	if s.identities != nil {
		binding, err := s.identities.GetByUserProvider(ctx, strings.TrimSpace(user.ID), "wechat")
		if err != nil {
			return "", false, err
		}
		if binding != nil && strings.TrimSpace(binding.Subject) != "" {
			return strings.TrimSpace(binding.Subject), true, nil
		}
	}
	subject := ""
	if user.OIDCSubject != nil {
		subject = strings.TrimSpace(*user.OIDCSubject)
	}
	openID := strings.TrimPrefix(subject, "wechat:")
	if openID == subject || strings.TrimSpace(openID) == "" {
		return "", false, nil
	}
	return strings.TrimSpace(openID), true, nil
}

func (s *Service) userDisplayName(ctx context.Context, userID string) string {
	if s.users == nil || strings.TrimSpace(userID) == "" {
		return ""
	}
	user, err := s.users.GetByID(ctx, strings.TrimSpace(userID))
	if err != nil || user == nil {
		return ""
	}
	return firstNonEmpty(user.Nickname, user.Email, user.ID)
}

func (s *Service) loadDocumentMeta(ctx context.Context, bizType, bizID string) (*documentMeta, error) {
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
	if s.workflowTasks == nil {
		return "", nil
	}
	tasks, err := s.workflowTasks.ListByInstance(ctx, strings.TrimSpace(instanceID))
	if err != nil {
		return "", err
	}
	for idx := range tasks {
		task := tasks[len(tasks)-1-idx]
		if task.Action == "reject" && task.Status == "done" {
			return strings.TrimSpace(task.Comment), nil
		}
	}
	return "", nil
}

func workflowBizType(value string) string {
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
	if meta == nil {
		return "pages/home/index"
	}
	switch meta.RefType {
	case "OrderRequest":
		return fmt.Sprintf("packages/order/detail/index?id=%s", url.QueryEscape(meta.RefID))
	default:
		return "pages/home/index"
	}
}

func formatWechatTime(value time.Time) string {
	if value.IsZero() {
		value = time.Now()
	}
	return value.Local().Format("2006-01-02 15:04")
}

func limitRunes(value string, limit int) string {
	value = strings.TrimSpace(value)
	if limit <= 0 || utf8.RuneCountInString(value) <= limit {
		return value
	}
	runes := []rune(value)
	return string(runes[:limit])
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}
