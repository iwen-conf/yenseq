package freightnotification

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/google/uuid"
)

const (
	freightDocType = "FreightRecord"

	notificationSourceWorkflowTask = "workflow_task"
	notificationSourceRejected     = "document_rejected"
	notificationSourceFreightDue   = "freight_overdue"
)

type Service struct {
	q                       repositories.Querier
	freightRecords          repositories.FreightRecord
	notificationStates      repositories.NotificationState
	users                   repositories.User
	orderRequests           repositories.OrderRequest
	storeTransfers          repositories.StoreTransfer
	stockDamages            repositories.StockDamage
	assetClaims             repositories.AssetClaim
	assetRepairs            repositories.AssetRepair
	assetScraps             repositories.AssetScrap
	workflowInsts           repositories.WorkflowInstance
	workflowEngine          workflowdomain.Engine
	freightOverdueThreshold time.Duration
}

type bizMeta struct {
	RefType   string
	RefID     string
	No        string
	OrgNodeID string
	CreatedBy string
	Title     string
}

func New(
	q repositories.Querier,
	freightRecords repositories.FreightRecord,
	notificationStates repositories.NotificationState,
	users repositories.User,
	orderRequests repositories.OrderRequest,
	storeTransfers repositories.StoreTransfer,
	stockDamages repositories.StockDamage,
	assetClaims repositories.AssetClaim,
	assetRepairs repositories.AssetRepair,
	assetScraps repositories.AssetScrap,
	workflowInsts repositories.WorkflowInstance,
	workflowEngine workflowdomain.Engine,
	freightOverdueThreshold time.Duration,
) Contract {
	// 1. 返回“freightnotification.New”的业务处理结果
	return &Service{
		q:                       q,
		freightRecords:          freightRecords,
		notificationStates:      notificationStates,
		users:                   users,
		orderRequests:           orderRequests,
		storeTransfers:          storeTransfers,
		stockDamages:            stockDamages,
		assetClaims:             assetClaims,
		assetRepairs:            assetRepairs,
		assetScraps:             assetScraps,
		workflowInsts:           workflowInsts,
		workflowEngine:          workflowEngine,
		freightOverdueThreshold: freightOverdueThreshold,
	}
}

func (s *Service) CreateFreightRecord(ctx context.Context, actor *authdomain.ActorScope, userID string, p CreateFreightRecordParams) (*entities.FreightRecord, error) {
	// 1. 调用“ensureFreightWriteRole”校验“freightnotification.CreateFreightRecord”的业务前置条件或分支条件
	if err := ensureFreightWriteRole(actor); err != nil {
		return nil, err
	}
	// 2. 调用“s.loadFreightBizMeta”获取或更新“freightnotification.CreateFreightRecord”的业务数据
	meta, err := s.loadFreightBizMeta(ctx, actor, p.BizType, p.BizID)
	// 3. 在“freightnotification.CreateFreightRecord”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“errors.New”校验“freightnotification.CreateFreightRecord”的业务前置条件或分支条件
	if meta == nil || p.AmountCents <= 0 {
		return nil, errors.New("INVALID_REQUEST")
	}
	// 5. 调用“UTC”获取或更新“freightnotification.CreateFreightRecord”的业务数据
	now := time.Now().UTC()
	// 6. 调用“uuid.NewString”获取或更新“freightnotification.CreateFreightRecord”的业务数据
	item := &entities.FreightRecord{
		ID:            uuid.NewString(),
		No:            shared.GenerateDocNo("FR", now),
		BizType:       meta.RefType,
		BizID:         meta.RefID,
		OrgNodeID:     meta.OrgNodeID,
		Carrier:       strings.TrimSpace(p.Carrier),
		TrackingNo:    strings.TrimSpace(p.TrackingNo),
		AmountCents:   p.AmountCents,
		PaymentStatus: "unpaid",
		Remark:        strings.TrimSpace(p.Remark),
		AttachmentURL: strings.TrimSpace(p.AttachmentURL),
		CreatedBy:     strings.TrimSpace(userID),
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	// 7. 调用“s.freightRecords.Create”校验“freightnotification.CreateFreightRecord”的业务前置条件或分支条件
	if err := s.freightRecords.Create(ctx, item); err != nil {
		return nil, err
	}
	// 8. 调用“s.writeAudit”获取或更新“freightnotification.CreateFreightRecord”的业务数据
	s.writeAudit(ctx, "freight_record.created", item.ID, item.No, item.CreatedBy, map[string]any{
		"biz_type": item.BizType,
		"biz_id":   item.BizID,
		"status":   item.PaymentStatus,
		"amount":   item.AmountCents,
	})
	// 9. 返回“freightnotification.CreateFreightRecord”的业务处理结果
	return item, nil
}

func (s *Service) ListFreightRecords(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID, paymentStatus string, limit int) ([]entities.FreightRecord, error) {
	// 1. 调用“s.freightRecords.List”生成并返回“freightnotification.ListFreightRecords”的业务处理结果
	return s.freightRecords.List(ctx, actor, normalizeFreightBizType(bizType), strings.TrimSpace(bizID), strings.TrimSpace(paymentStatus), limit)
}

func (s *Service) GetFreightRecord(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.FreightRecord, error) {
	// 1. 调用“s.freightRecords.GetByID”生成并返回“freightnotification.GetFreightRecord”的业务处理结果
	return s.freightRecords.GetByID(ctx, actor, strings.TrimSpace(id))
}

func (s *Service) UpdateFreightRecord(ctx context.Context, actor *authdomain.ActorScope, userID, id string, p UpdateFreightRecordParams) (*entities.FreightRecord, error) {
	// 1. 调用“ensureFreightWriteRole”校验“freightnotification.UpdateFreightRecord”的业务前置条件或分支条件
	if err := ensureFreightWriteRole(actor); err != nil {
		return nil, err
	}
	// 2. 调用“s.freightRecords.GetByID”获取或更新“freightnotification.UpdateFreightRecord”的业务数据
	item, err := s.freightRecords.GetByID(ctx, actor, strings.TrimSpace(id))
	// 3. 在“freightnotification.UpdateFreightRecord”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 在“freightnotification.UpdateFreightRecord”中校验业务分支条件
	if item == nil {
		return nil, nil
	}
	// 5. 在“freightnotification.UpdateFreightRecord”中校验业务分支条件
	if p.AmountCents > 0 {
		item.AmountCents = p.AmountCents
	}
	// 6. 调用“strings.TrimSpace”获取或更新“freightnotification.UpdateFreightRecord”的业务数据
	item.Carrier = strings.TrimSpace(p.Carrier)
	// 7. 调用“strings.TrimSpace”获取或更新“freightnotification.UpdateFreightRecord”的业务数据
	item.TrackingNo = strings.TrimSpace(p.TrackingNo)
	// 8. 调用“strings.TrimSpace”获取或更新“freightnotification.UpdateFreightRecord”的业务数据
	item.Remark = strings.TrimSpace(p.Remark)
	// 9. 调用“strings.TrimSpace”获取或更新“freightnotification.UpdateFreightRecord”的业务数据
	item.AttachmentURL = strings.TrimSpace(p.AttachmentURL)
	// 10. 调用“UTC”获取或更新“freightnotification.UpdateFreightRecord”的业务数据
	item.UpdatedAt = time.Now().UTC()
	// 11. 调用“s.freightRecords.Update”校验“freightnotification.UpdateFreightRecord”的业务前置条件或分支条件
	if err := s.freightRecords.Update(ctx, item); err != nil {
		return nil, err
	}
	// 12. 调用“s.writeAudit”获取或更新“freightnotification.UpdateFreightRecord”的业务数据
	s.writeAudit(ctx, "freight_record.updated", item.ID, item.No, userID, map[string]any{
		"status": item.PaymentStatus,
		"amount": item.AmountCents,
	})
	// 13. 返回“freightnotification.UpdateFreightRecord”的业务处理结果
	return item, nil
}

func (s *Service) MarkFreightRecordPaid(ctx context.Context, actor *authdomain.ActorScope, userID, id string) (*entities.FreightRecord, bool, error) {
	// 1. 调用“ensureFreightWriteRole”校验“freightnotification.MarkFreightRecordPaid”的业务前置条件或分支条件
	if err := ensureFreightWriteRole(actor); err != nil {
		return nil, false, err
	}
	// 2. 调用“s.freightRecords.GetByID”获取或更新“freightnotification.MarkFreightRecordPaid”的业务数据
	item, err := s.freightRecords.GetByID(ctx, actor, strings.TrimSpace(id))
	// 3. 在“freightnotification.MarkFreightRecordPaid”中校验业务分支条件
	if err != nil {
		return nil, false, err
	}
	// 4. 在“freightnotification.MarkFreightRecordPaid”中校验业务分支条件
	if item == nil {
		return nil, false, nil
	}
	// 5. 在“freightnotification.MarkFreightRecordPaid”中校验业务分支条件
	if item.PaymentStatus == "paid" {
		return item, false, nil
	}
	// 6. 调用“UTC”获取或更新“freightnotification.MarkFreightRecordPaid”的业务数据
	now := time.Now().UTC()
	// 7. 在“freightnotification.MarkFreightRecordPaid”中计算并保存业务中间结果
	item.PaymentStatus = "paid"
	// 8. 在“freightnotification.MarkFreightRecordPaid”中计算并保存业务中间结果
	item.PaidAt = &now
	// 9. 调用“stringPtr”获取或更新“freightnotification.MarkFreightRecordPaid”的业务数据
	item.PayerUserID = stringPtr(strings.TrimSpace(userID))
	// 10. 在“freightnotification.MarkFreightRecordPaid”中计算并保存业务中间结果
	item.UpdatedAt = now
	// 11. 调用“s.freightRecords.Update”校验“freightnotification.MarkFreightRecordPaid”的业务前置条件或分支条件
	if err := s.freightRecords.Update(ctx, item); err != nil {
		return nil, false, err
	}
	// 12. 调用“s.writeAudit”获取或更新“freightnotification.MarkFreightRecordPaid”的业务数据
	s.writeAudit(ctx, "freight_record.paid", item.ID, item.No, userID, map[string]any{
		"status":  item.PaymentStatus,
		"paid_at": item.PaidAt,
	})
	// 13. 返回“freightnotification.MarkFreightRecordPaid”的业务处理结果
	return item, true, nil
}

func (s *Service) DeleteFreightRecord(ctx context.Context, actor *authdomain.ActorScope, userID, id string) (*entities.FreightRecord, error) {
	// 1. 调用“ensureFreightWriteRole”校验“freightnotification.DeleteFreightRecord”的业务前置条件或分支条件
	if err := ensureFreightWriteRole(actor); err != nil {
		return nil, err
	}
	// 2. 调用“s.freightRecords.GetByID”获取或更新“freightnotification.DeleteFreightRecord”的业务数据
	item, err := s.freightRecords.GetByID(ctx, actor, strings.TrimSpace(id))
	// 3. 在“freightnotification.DeleteFreightRecord”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 在“freightnotification.DeleteFreightRecord”中校验业务分支条件
	if item == nil {
		return nil, nil
	}
	// 5. 调用“UTC”获取或更新“freightnotification.DeleteFreightRecord”的业务数据
	now := time.Now().UTC()
	// 6. 在“freightnotification.DeleteFreightRecord”中计算并保存业务中间结果
	item.DeletedAt = &now
	// 7. 在“freightnotification.DeleteFreightRecord”中计算并保存业务中间结果
	item.UpdatedAt = now
	// 8. 调用“s.freightRecords.Update”校验“freightnotification.DeleteFreightRecord”的业务前置条件或分支条件
	if err := s.freightRecords.Update(ctx, item); err != nil {
		return nil, err
	}
	// 9. 调用“s.writeAudit”获取或更新“freightnotification.DeleteFreightRecord”的业务数据
	s.writeAudit(ctx, "freight_record.deleted", item.ID, item.No, userID, map[string]any{
		"deleted_at": item.DeletedAt,
	})
	// 10. 返回“freightnotification.DeleteFreightRecord”的业务处理结果
	return item, nil
}

func (s *Service) GetFreightSummary(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID string) (*entities.FreightSummary, error) {
	// 1. 调用“errors.New”校验“freightnotification.GetFreightSummary”的业务前置条件或分支条件
	if s.freightRecords == nil {
		return nil, errors.New("service unavailable")
	}
	// 2. 调用“s.freightRecords.Summarize”生成并返回“freightnotification.GetFreightSummary”的业务处理结果
	return s.freightRecords.Summarize(ctx, actor, normalizeFreightBizType(bizType), strings.TrimSpace(bizID))
}

func (s *Service) writeAudit(ctx context.Context, action, docID, docNo, actorID string, detail any) {
	// 1. 在“freightnotification.writeAudit”中校验业务分支条件
	if s.q == nil {
		return
	}
	// 2. 调用“shared.WriteAuditLog”获取或更新“freightnotification.writeAudit”的业务数据
	_ = shared.WriteAuditLog(ctx, s.q, action, freightDocType, docID, docNo, strings.TrimSpace(actorID), detail)
}

func ensureFreightWriteRole(actor *authdomain.ActorScope) error {
	// 1. 调用“shared.EnsureActorRole”生成并返回“freightnotification.ensureFreightWriteRole”的业务处理结果
	return shared.EnsureActorRole(actor, "owner", "admin", "supply_chain_lead", "store_manager")
}

func (s *Service) SummarizeFreightRecords(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID string) ([]FreightSummaryRow, error) {
	// 1. 调用“errors.New”校验“freightnotification.SummarizeFreightRecords”的业务前置条件或分支条件
	if s.q == nil {
		return nil, errors.New("service unavailable")
	}
	// 2. 在“freightnotification.SummarizeFreightRecords”中计算并保存业务中间结果
	args := sqlArgs{}
	// 3. 在“freightnotification.SummarizeFreightRecords”中计算并保存业务中间结果
	query := strings.Builder{}
	// 4. 调用“query.WriteString”获取或更新“freightnotification.SummarizeFreightRecords”的业务数据
	query.WriteString(`
		SELECT biz_type,
		       biz_id,
		       COUNT(*) AS count,
		       COALESCE(SUM(amount_cents), 0) AS total_amount_cents,
		       COALESCE(SUM(CASE WHEN payment_status = 'unpaid' THEN amount_cents ELSE 0 END), 0) AS unpaid_amount_cents
		FROM freight_records
		WHERE deleted_at IS NULL
	`)
	// 5. 调用“query.WriteString”获取或更新“freightnotification.SummarizeFreightRecords”的业务数据
	query.WriteString(args.orgScope(actor, "org_node_id"))
	// 6. 调用“normalizeFreightBizType”校验“freightnotification.SummarizeFreightRecords”的业务前置条件或分支条件
	if bizType = normalizeFreightBizType(bizType); bizType != "" {
		query.WriteString(" AND biz_type = ")
		query.WriteString(args.add(bizType))
	}
	// 7. 调用“strings.TrimSpace”校验“freightnotification.SummarizeFreightRecords”的业务前置条件或分支条件
	if bizID = strings.TrimSpace(bizID); bizID != "" {
		query.WriteString(" AND biz_id = ")
		query.WriteString(args.add(bizID))
	}
	// 8. 调用“query.WriteString”获取或更新“freightnotification.SummarizeFreightRecords”的业务数据
	query.WriteString(" GROUP BY biz_type, biz_id ORDER BY biz_type ASC, biz_id ASC")

	// 9. 调用“s.q.Query”获取或更新“freightnotification.SummarizeFreightRecords”的业务数据
	rows, err := s.q.Query(ctx, query.String(), args.values...)
	// 10. 在“freightnotification.SummarizeFreightRecords”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 11. 调用“rows.Close”获取或更新“freightnotification.SummarizeFreightRecords”的业务数据
	defer rows.Close()

	// 12. 调用“make”获取或更新“freightnotification.SummarizeFreightRecords”的业务数据
	items := make([]FreightSummaryRow, 0)
	// 13. 调用“rows.Next”遍历并处理“freightnotification.SummarizeFreightRecords”的业务数据
	for rows.Next() {
		var row struct {
			BizType           string
			BizID             string
			Count             int64
			TotalAmountCents  int64
			UnpaidAmountCents int64
		}
		if err := rows.Scan(&row.BizType, &row.BizID, &row.Count, &row.TotalAmountCents, &row.UnpaidAmountCents); err != nil {
			return nil, err
		}
		items = append(items, FreightSummaryRow{
			Key:               row.BizType + ":" + row.BizID,
			BizType:           row.BizType,
			BizID:             row.BizID,
			Count:             row.Count,
			TotalAmountCents:  row.TotalAmountCents,
			UnpaidAmountCents: row.UnpaidAmountCents,
		})
	}
	// 14. 调用“rows.Err”校验“freightnotification.SummarizeFreightRecords”的业务前置条件或分支条件
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 15. 返回“freightnotification.SummarizeFreightRecords”的业务处理结果
	return items, nil
}

func (s *Service) ListNotifications(ctx context.Context, actor *authdomain.ActorScope, userID string, limit int, includeDismissed bool) ([]NotificationFeedItem, error) {
	// 1. 调用“s.buildNotificationFeed”获取或更新“freightnotification.ListNotifications”的业务数据
	items, err := s.buildNotificationFeed(ctx, actor, strings.TrimSpace(userID), limit, includeDismissed)
	// 2. 在“freightnotification.ListNotifications”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 返回“freightnotification.ListNotifications”的业务处理结果
	return items, nil
}

func (s *Service) GetNotificationUnreadCount(ctx context.Context, actor *authdomain.ActorScope, userID string) (int64, error) {
	// 1. 在“freightnotification.GetNotificationUnreadCount”中校验业务分支条件
	if s.q == nil {
		return 0, nil
	}
	// 2. 在“freightnotification.GetNotificationUnreadCount”中计算并保存业务中间结果
	args := sqlArgs{}
	// 3. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	workflowUserState := args.add(userID)
	// 4. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	workflowUserCandidate := args.add(userID)
	// 5. 调用“args.orgScope”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	workflowScope := args.orgScope(actor, "wi.biz_org_node_id")
	// 6. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	orderUserState := args.add(userID)
	// 7. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	orderCreatedBy := args.add(userID)
	// 8. 调用“args.orgScope”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	rejectScopeOrder := args.orgScope(actor, "d.org_node_id")
	// 9. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	transferUserState := args.add(userID)
	// 10. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	transferCreatedBy := args.add(userID)
	// 11. 调用“args.orgScope”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	rejectScopeTransfer := args.orgScope(actor, "st.org_node_id")
	// 12. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	damageUserState := args.add(userID)
	// 13. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	damageCreatedBy := args.add(userID)
	// 14. 调用“args.orgScope”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	rejectScopeDamage := args.orgScope(actor, "sd.org_node_id")
	// 15. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	purchaseUserState := args.add(userID)
	// 16. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	purchaseCreatedBy := args.add(userID)
	// 17. 调用“args.orgScope”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	rejectScopePurchase := args.orgScope(actor, "pi.org_node_id")
	// 18. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	countUserState := args.add(userID)
	// 19. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	countCreatedBy := args.add(userID)
	// 20. 调用“args.warehouseScope”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	rejectScopeCount := args.warehouseScope(actor, "sc.warehouse_id")
	// 21. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	adjustUserState := args.add(userID)
	// 22. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	adjustCreatedBy := args.add(userID)
	// 23. 调用“args.warehouseScope”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	rejectScopeAdjust := args.warehouseScope(actor, "sa.warehouse_id")
	// 24. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	assetClaimUserState := args.add(userID)
	// 25. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	assetClaimRequester := args.add(userID)
	// 26. 调用“args.orgScope”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	rejectScopeAssetClaim := args.orgScope(actor, "ac.org_node_id")
	// 27. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	assetRepairUserState := args.add(userID)
	// 28. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	assetRepairRequester := args.add(userID)
	// 29. 调用“args.orgScope”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	rejectScopeAssetRepair := args.orgScope(actor, "ar.org_node_id")
	// 30. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	assetScrapUserState := args.add(userID)
	// 31. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	assetScrapRequester := args.add(userID)
	// 32. 调用“args.orgScope”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	rejectScopeAssetScrap := args.orgScope(actor, "asr.org_node_id")
	// 33. 调用“s.overdueThreshold”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	threshold := s.overdueThreshold()
	// 34. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	freightUserState := args.add(userID)
	// 35. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	freightCreatedBy := args.add(userID)
	// 36. 调用“args.add”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	freightCreatedBefore := args.add(time.Now().UTC().Add(-threshold))
	// 37. 调用“args.orgScope”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	freightScope := args.orgScope(actor, "f.org_node_id")
	// 38. 调用“fmt.Sprintf”获取或更新“freightnotification.GetNotificationUnreadCount”的业务数据
	query := fmt.Sprintf(`
SELECT COALESCE(SUM(cnt), 0) FROM (
	SELECT COUNT(*) AS cnt
	FROM workflow_tasks wt
	JOIN workflow_instances wi ON wi.id = wt.instance_id
	LEFT JOIN notification_states ns ON ns.user_id = %s AND ns.source_type = '%s' AND ns.source_id = wt.id
	WHERE wt.candidate_user_id = %s AND wt.status = 'pending' %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
	UNION ALL
	SELECT COUNT(*) AS cnt
	FROM audit_logs a
	JOIN order_requests d ON d.id = a.doc_id
	LEFT JOIN notification_states ns ON ns.user_id = %s AND ns.source_type = '%s' AND ns.source_id = a.id
	WHERE a.action = 'order_request.rejected' AND d.created_by = %s %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
	UNION ALL
	SELECT COUNT(*) AS cnt
	FROM audit_logs a
	JOIN store_transfers st ON st.id = a.doc_id
	LEFT JOIN notification_states ns ON ns.user_id = %s AND ns.source_type = '%s' AND ns.source_id = a.id
	WHERE a.action = 'store_transfer.rejected' AND st.created_by = %s %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
	UNION ALL
	SELECT COUNT(*) AS cnt
	FROM audit_logs a
	JOIN stock_damages sd ON sd.id = a.doc_id
	LEFT JOIN notification_states ns ON ns.user_id = %s AND ns.source_type = '%s' AND ns.source_id = a.id
	WHERE a.action = 'stock_damage.rejected' AND sd.created_by = %s %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
	UNION ALL
	SELECT COUNT(*) AS cnt
	FROM audit_logs a
	JOIN purchase_inbounds pi ON pi.id = a.doc_id
	LEFT JOIN notification_states ns ON ns.user_id = %s AND ns.source_type = '%s' AND ns.source_id = a.id
	WHERE a.action = 'purchase_inbound.rejected' AND pi.created_by = %s %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
	UNION ALL
	SELECT COUNT(*) AS cnt
	FROM audit_logs a
	JOIN stock_counts sc ON sc.id = a.doc_id
	LEFT JOIN notification_states ns ON ns.user_id = %s AND ns.source_type = '%s' AND ns.source_id = a.id
	WHERE a.action = 'stock_count.rejected' AND sc.created_by = %s %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
	UNION ALL
	SELECT COUNT(*) AS cnt
	FROM audit_logs a
	JOIN stock_adjusts sa ON sa.id = a.doc_id
	LEFT JOIN notification_states ns ON ns.user_id = %s AND ns.source_type = '%s' AND ns.source_id = a.id
	WHERE a.action = 'stock_adjust.rejected' AND sa.created_by = %s %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
	UNION ALL
	SELECT COUNT(*) AS cnt
	FROM audit_logs a
	JOIN asset_claims ac ON ac.id = a.doc_id
	LEFT JOIN notification_states ns ON ns.user_id = %s AND ns.source_type = '%s' AND ns.source_id = a.id
	WHERE a.action = 'asset_claim.rejected' AND ac.requester_id = %s %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
	UNION ALL
	SELECT COUNT(*) AS cnt
	FROM audit_logs a
	JOIN asset_repairs ar ON ar.id = a.doc_id
	LEFT JOIN notification_states ns ON ns.user_id = %s AND ns.source_type = '%s' AND ns.source_id = a.id
	WHERE a.action = 'asset_repair.rejected' AND ar.requester_id = %s %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
	UNION ALL
	SELECT COUNT(*) AS cnt
	FROM audit_logs a
	JOIN asset_scraps asr ON asr.id = a.doc_id
	LEFT JOIN notification_states ns ON ns.user_id = %s AND ns.source_type = '%s' AND ns.source_id = a.id
	WHERE a.action = 'asset_scrap.rejected' AND asr.requester_id = %s %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
	UNION ALL
	SELECT COUNT(*) AS cnt
	FROM freight_records f
	LEFT JOIN notification_states ns ON ns.user_id = %s AND ns.source_type = '%s' AND ns.source_id = f.id
	WHERE f.created_by = %s AND f.payment_status = 'unpaid' AND f.deleted_at IS NULL AND f.created_at <= %s %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
) unread
`, workflowUserState, notificationSourceWorkflowTask, workflowUserCandidate, workflowScope,
		orderUserState, notificationSourceRejected, orderCreatedBy, rejectScopeOrder,
		transferUserState, notificationSourceRejected, transferCreatedBy, rejectScopeTransfer,
		damageUserState, notificationSourceRejected, damageCreatedBy, rejectScopeDamage,
		purchaseUserState, notificationSourceRejected, purchaseCreatedBy, rejectScopePurchase,
		countUserState, notificationSourceRejected, countCreatedBy, rejectScopeCount,
		adjustUserState, notificationSourceRejected, adjustCreatedBy, rejectScopeAdjust,
		assetClaimUserState, notificationSourceRejected, assetClaimRequester, rejectScopeAssetClaim,
		assetRepairUserState, notificationSourceRejected, assetRepairRequester, rejectScopeAssetRepair,
		assetScrapUserState, notificationSourceRejected, assetScrapRequester, rejectScopeAssetScrap,
		freightUserState, notificationSourceFreightDue, freightCreatedBy, freightCreatedBefore, freightScope)
	// 39. 在“freightnotification.GetNotificationUnreadCount”中声明业务处理所需数据
	var count int64
	// 40. 调用“Scan”生成并返回“freightnotification.GetNotificationUnreadCount”的业务处理结果
	return count, s.q.QueryRow(ctx, query, args.values...).Scan(&count)
}

func (s *Service) MarkNotificationRead(ctx context.Context, userID, sourceType, sourceID string, at time.Time) error {
	// 1. 调用“s.notificationStates.UpsertRead”生成并返回“freightnotification.MarkNotificationRead”的业务处理结果
	return s.notificationStates.UpsertRead(ctx, strings.TrimSpace(userID), sourceType, sourceID, at)
}

func (s *Service) DismissNotification(ctx context.Context, userID, sourceType, sourceID string, at time.Time) error {
	// 1. 调用“s.notificationStates.UpsertDismiss”生成并返回“freightnotification.DismissNotification”的业务处理结果
	return s.notificationStates.UpsertDismiss(ctx, strings.TrimSpace(userID), sourceType, sourceID, at)
}

func (s *Service) MarkAllNotificationsRead(ctx context.Context, actor *authdomain.ActorScope, userID string, at time.Time) error {
	// 1. 调用“s.buildNotificationFeed”获取或更新“freightnotification.MarkAllNotificationsRead”的业务数据
	items, err := s.buildNotificationFeed(ctx, actor, strings.TrimSpace(userID), 500, true)
	// 2. 在“freightnotification.MarkAllNotificationsRead”中校验业务分支条件
	if err != nil {
		return err
	}
	// 3. 调用“make”获取或更新“freightnotification.MarkAllNotificationsRead”的业务数据
	refs := make([]repositories.NotificationSourceRef, 0, len(items))
	// 4. 调用“append”遍历并处理“freightnotification.MarkAllNotificationsRead”的业务数据
	for _, item := range items {
		if item.Dismissed {
			continue
		}
		refs = append(refs, repositories.NotificationSourceRef{SourceType: item.SourceType, SourceID: item.SourceID})
	}
	// 5. 调用“s.notificationStates.MarkAllRead”生成并返回“freightnotification.MarkAllNotificationsRead”的业务处理结果
	return s.notificationStates.MarkAllRead(ctx, strings.TrimSpace(userID), refs, at)
}

func (s *Service) buildNotificationFeed(ctx context.Context, actor *authdomain.ActorScope, userID string, limit int, includeDismissed bool) ([]NotificationFeedItem, error) {
	// 1. 调用“s.buildWorkflowTaskNotifications”获取或更新“freightnotification.buildNotificationFeed”的业务数据
	workflowItems, err := s.buildWorkflowTaskNotifications(ctx, actor, userID)
	// 2. 在“freightnotification.buildNotificationFeed”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“s.buildRejectedNotifications”获取或更新“freightnotification.buildNotificationFeed”的业务数据
	rejectedItems, err := s.buildRejectedNotifications(ctx, actor, userID)
	// 4. 在“freightnotification.buildNotificationFeed”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“s.buildFreightOverdueNotifications”获取或更新“freightnotification.buildNotificationFeed”的业务数据
	freightItems, err := s.buildFreightOverdueNotifications(ctx, actor, userID, limit)
	// 6. 在“freightnotification.buildNotificationFeed”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 7. 调用“append”获取或更新“freightnotification.buildNotificationFeed”的业务数据
	items := append(workflowItems, rejectedItems...)
	// 8. 调用“append”获取或更新“freightnotification.buildNotificationFeed”的业务数据
	items = append(items, freightItems...)
	// 9. 调用“s.notificationStates.Get”遍历并处理“freightnotification.buildNotificationFeed”的业务数据
	for idx := range items {
		state, err := s.notificationStates.Get(ctx, userID, items[idx].SourceType, items[idx].SourceID)
		if err != nil {
			return nil, err
		}
		if state != nil {
			items[idx].Read = state.ReadAt != nil
			items[idx].Dismissed = state.DismissedAt != nil
		}
	}
	// 10. 调用“append”校验“freightnotification.buildNotificationFeed”的业务前置条件或分支条件
	if !includeDismissed {
		filtered := items[:0]
		for _, item := range items {
			if item.Dismissed {
				continue
			}
			filtered = append(filtered, item)
		}
		items = filtered
	}
	// 11. 调用“sort.Slice”获取或更新“freightnotification.buildNotificationFeed”的业务数据
	sort.Slice(items, func(i, j int) bool {
		if items[i].OccurredAt.Equal(items[j].OccurredAt) {
			return items[i].SourceID > items[j].SourceID
		}
		return items[i].OccurredAt.After(items[j].OccurredAt)
	})
	// 12. 调用“len”校验“freightnotification.buildNotificationFeed”的业务前置条件或分支条件
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	// 13. 返回“freightnotification.buildNotificationFeed”的业务处理结果
	return items, nil
}

func (s *Service) buildWorkflowTaskNotifications(ctx context.Context, actor *authdomain.ActorScope, userID string) ([]NotificationFeedItem, error) {
	// 1. 在“freightnotification.buildWorkflowTaskNotifications”中校验业务分支条件
	if s.workflowEngine == nil || s.workflowInsts == nil {
		return []NotificationFeedItem{}, nil
	}
	// 2. 调用“s.workflowEngine.GetMyTasks”获取或更新“freightnotification.buildWorkflowTaskNotifications”的业务数据
	tasks, err := s.workflowEngine.GetMyTasks(ctx, userID, actor)
	// 3. 在“freightnotification.buildWorkflowTaskNotifications”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“make”获取或更新“freightnotification.buildWorkflowTaskNotifications”的业务数据
	items := make([]NotificationFeedItem, 0, len(tasks))
	// 5. 调用“s.workflowInsts.GetByID”遍历并处理“freightnotification.buildWorkflowTaskNotifications”的业务数据
	for _, task := range tasks {
		inst, err := s.workflowInsts.GetByID(ctx, task.InstanceID)
		if err != nil || inst == nil {
			if err != nil {
				return nil, err
			}
			continue
		}
		meta, err := s.loadBizMeta(ctx, actor, inst.BizType, inst.BizID)
		if err != nil || meta == nil {
			if err != nil {
				return nil, err
			}
			continue
		}
		actorView := NotificationActor{UserID: inst.StartedBy}
		if s.users != nil && strings.TrimSpace(inst.StartedBy) != "" {
			if user, err := s.users.GetByID(ctx, inst.StartedBy); err == nil && user != nil {
				actorView.Name = firstNonEmpty(user.Nickname, user.Email, user.ID)
			}
		}
		items = append(items, NotificationFeedItem{
			SourceType: notificationSourceWorkflowTask,
			SourceID:   task.ID,
			Title:      fmt.Sprintf("%s：%s %s", workflowNodeLabel(task.Node), meta.Title, meta.No),
			Summary:    fmt.Sprintf("%s 提交的%s等待你处理", firstNonEmpty(actorView.Name, actorView.UserID), meta.Title),
			BizRef:     NotificationBizRef{Type: meta.RefType, ID: meta.RefID},
			Actor:      actorView,
			OccurredAt: inst.StartedAt,
			Meta: map[string]any{
				"workflow_instance_id": inst.ID,
				"node":                 task.Node,
			},
		})
	}
	// 6. 返回“freightnotification.buildWorkflowTaskNotifications”的业务处理结果
	return items, nil
}

func (s *Service) buildRejectedNotifications(ctx context.Context, actor *authdomain.ActorScope, userID string) ([]NotificationFeedItem, error) {
	// 1. 在“freightnotification.buildRejectedNotifications”中校验业务分支条件
	if s.q == nil {
		return []NotificationFeedItem{}, nil
	}
	// 2. 在“freightnotification.buildRejectedNotifications”中声明业务处理所需数据
	type rejectedRow struct {
		SourceID  string
		Action    string
		DocID     string
		DocNo     string
		ActorID   string
		CreatedAt time.Time
	}
	// 3. 在“freightnotification.buildRejectedNotifications”中计算并保存业务中间结果
	queries := []struct {
		Action    string
		Table     string
		ScopeKind string
		ScopeCol  string
		UserCol   string
	}{
		{Action: "order_request.rejected", Table: "order_requests", ScopeKind: "org", ScopeCol: "org_node_id", UserCol: "created_by"},
		{Action: "store_transfer.rejected", Table: "store_transfers", ScopeKind: "org", ScopeCol: "org_node_id", UserCol: "created_by"},
		{Action: "stock_damage.rejected", Table: "stock_damages", ScopeKind: "org", ScopeCol: "org_node_id", UserCol: "created_by"},
		{Action: "purchase_inbound.rejected", Table: "purchase_inbounds", ScopeKind: "org", ScopeCol: "org_node_id", UserCol: "created_by"},
		{Action: "stock_count.rejected", Table: "stock_counts", ScopeKind: "warehouse", ScopeCol: "warehouse_id", UserCol: "created_by"},
		{Action: "stock_adjust.rejected", Table: "stock_adjusts", ScopeKind: "warehouse", ScopeCol: "warehouse_id", UserCol: "created_by"},
		{Action: "asset_claim.rejected", Table: "asset_claims", ScopeKind: "org", ScopeCol: "org_node_id", UserCol: "requester_id"},
		{Action: "asset_repair.rejected", Table: "asset_repairs", ScopeKind: "org", ScopeCol: "org_node_id", UserCol: "requester_id"},
		{Action: "asset_scrap.rejected", Table: "asset_scraps", ScopeKind: "org", ScopeCol: "org_node_id", UserCol: "requester_id"},
	}
	// 4. 调用“make”获取或更新“freightnotification.buildRejectedNotifications”的业务数据
	items := make([]NotificationFeedItem, 0)
	// 5. 调用“args.add”遍历并处理“freightnotification.buildRejectedNotifications”的业务数据
	for _, spec := range queries {
		args := sqlArgs{}
		action := args.add(spec.Action)
		createdBy := args.add(userID)
		scope := args.orgScope(actor, "d."+spec.ScopeCol)
		if spec.ScopeKind == "warehouse" {
			scope = args.warehouseScope(actor, "d."+spec.ScopeCol)
		}
		rows, err := s.q.Query(ctx, fmt.Sprintf(`
			SELECT a.id AS source_id,
			       a.action,
			       a.doc_id,
			       a.doc_no,
			       a.actor_id,
			       a.created_at
			FROM audit_logs AS a
			JOIN %s AS d ON d.id = a.doc_id
			WHERE a.action = %s
			  AND d.%s = %s
			  %s
			ORDER BY a.created_at DESC
		`, spec.Table, action, spec.UserCol, createdBy, scope), args.values...)
		if err != nil {
			return nil, err
		}
		rejected := make([]rejectedRow, 0)
		for rows.Next() {
			var row rejectedRow
			if err := rows.Scan(&row.SourceID, &row.Action, &row.DocID, &row.DocNo, &row.ActorID, &row.CreatedAt); err != nil {
				rows.Close()
				return nil, err
			}
			rejected = append(rejected, row)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
		for _, row := range rejected {
			meta, err := s.loadBizMeta(ctx, actor, auditActionToBizType(row.Action), row.DocID)
			if err != nil || meta == nil {
				if err != nil {
					return nil, err
				}
				continue
			}
			rejectActor := NotificationActor{UserID: row.ActorID}
			if s.users != nil && strings.TrimSpace(row.ActorID) != "" {
				if user, err := s.users.GetByID(ctx, row.ActorID); err == nil && user != nil {
					rejectActor.Name = firstNonEmpty(user.Nickname, user.Email, user.ID)
				}
			}
			comment, _ := s.loadRejectComment(ctx, meta.RefType, meta.RefID)
			summary := fmt.Sprintf("%s %s 被驳回", meta.Title, row.DocNo)
			if comment != "" {
				summary += "：" + comment
			}
			items = append(items, NotificationFeedItem{
				SourceType: notificationSourceRejected,
				SourceID:   row.SourceID,
				Title:      fmt.Sprintf("驳回提醒：%s %s", meta.Title, row.DocNo),
				Summary:    summary,
				BizRef:     NotificationBizRef{Type: meta.RefType, ID: row.DocID},
				Actor:      rejectActor,
				OccurredAt: row.CreatedAt,
			})
		}
	}
	// 6. 返回“freightnotification.buildRejectedNotifications”的业务处理结果
	return items, nil
}

func (s *Service) buildFreightOverdueNotifications(ctx context.Context, actor *authdomain.ActorScope, userID string, limit int) ([]NotificationFeedItem, error) {
	// 1. 在“freightnotification.buildFreightOverdueNotifications”中校验业务分支条件
	if s.freightRecords == nil {
		return []NotificationFeedItem{}, nil
	}
	// 2. 调用“s.freightRecords.FindOverdueUnpaidByCreator”获取或更新“freightnotification.buildFreightOverdueNotifications”的业务数据
	items, err := s.freightRecords.FindOverdueUnpaidByCreator(ctx, actor, userID, time.Now().UTC().Add(-s.overdueThreshold()), limit)
	// 3. 在“freightnotification.buildFreightOverdueNotifications”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 4. 调用“make”获取或更新“freightnotification.buildFreightOverdueNotifications”的业务数据
	result := make([]NotificationFeedItem, 0, len(items))
	// 5. 在“freightnotification.buildFreightOverdueNotifications”中计算并保存业务中间结果
	actorView := NotificationActor{UserID: userID}
	// 6. 调用“s.users.GetByID”校验“freightnotification.buildFreightOverdueNotifications”的业务前置条件或分支条件
	if s.users != nil && userID != "" {
		if user, err := s.users.GetByID(ctx, userID); err == nil && user != nil {
			actorView.Name = firstNonEmpty(user.Nickname, user.Email, user.ID)
		}
	}
	// 7. 调用“append”遍历并处理“freightnotification.buildFreightOverdueNotifications”的业务数据
	for _, item := range items {
		result = append(result, NotificationFeedItem{
			SourceType: notificationSourceFreightDue,
			SourceID:   item.ID,
			Title:      fmt.Sprintf("运费待付款：%s", item.No),
			Summary:    fmt.Sprintf("关联 %s:%s 的运费 %d 分已逾期未支付", item.BizType, item.BizID, item.AmountCents),
			BizRef:     NotificationBizRef{Type: freightDocType, ID: item.ID},
			Actor:      actorView,
			OccurredAt: item.CreatedAt,
		})
	}
	// 8. 返回“freightnotification.buildFreightOverdueNotifications”的业务处理结果
	return result, nil
}

func (s *Service) loadFreightBizMeta(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID string) (*bizMeta, error) {
	// 1. 调用“s.loadBizMeta”获取或更新“freightnotification.loadFreightBizMeta”的业务数据
	meta, err := s.loadBizMeta(ctx, actor, normalizeFreightBizType(bizType), strings.TrimSpace(bizID))
	// 2. 在“freightnotification.loadFreightBizMeta”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“strings.TrimSpace”校验“freightnotification.loadFreightBizMeta”的业务前置条件或分支条件
	if meta == nil || strings.TrimSpace(meta.OrgNodeID) == "" {
		return nil, errors.New("NOT_FOUND")
	}
	// 4. 返回“freightnotification.loadFreightBizMeta”的业务处理结果
	return meta, nil
}

func (s *Service) loadBizMeta(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID string) (*bizMeta, error) {
	// 1. 调用“normalizeFreightBizType”获取或更新“freightnotification.loadBizMeta”的业务数据
	switch normalizeFreightBizType(bizType) {
	case "PurchaseInbound":
		return s.loadPurchaseInboundMeta(ctx, actor, bizID)
	case "SalesOutbound":
		return s.loadSalesOutboundMeta(ctx, actor, bizID)
	case "StockCount":
		return s.loadStockCountMeta(ctx, actor, bizID)
	case "StockAdjust":
		return s.loadStockAdjustMeta(ctx, actor, bizID)
	case "StoreTransfer", "store_transfer":
		doc, err := s.storeTransfers.GetByID(ctx, actor, bizID)
		if err != nil || doc == nil {
			return nil, err
		}
		return &bizMeta{RefType: "StoreTransfer", RefID: doc.ID, No: doc.No, OrgNodeID: doc.OrgNodeID, CreatedBy: doc.CreatedBy, Title: "调拨单"}, nil
	case "order_request":
		doc, err := s.orderRequests.GetByID(ctx, actor, bizID)
		if err != nil || doc == nil {
			return nil, err
		}
		return &bizMeta{RefType: "OrderRequest", RefID: doc.ID, No: doc.No, OrgNodeID: doc.OrgNodeID, CreatedBy: doc.CreatedBy, Title: "订货单"}, nil
	case "stock_damage":
		doc, err := s.stockDamages.GetByID(ctx, actor, bizID)
		if err != nil || doc == nil {
			return nil, err
		}
		return &bizMeta{RefType: "StockDamage", RefID: doc.ID, No: doc.No, OrgNodeID: doc.OrgNodeID, CreatedBy: doc.CreatedBy, Title: "报损单"}, nil
	case "asset_claim":
		doc, err := s.assetClaims.GetByID(ctx, actor, bizID)
		if err != nil || doc == nil {
			return nil, err
		}
		return &bizMeta{RefType: "AssetClaim", RefID: doc.ID, No: doc.No, OrgNodeID: doc.OrgNodeID, CreatedBy: doc.RequesterID, Title: "固定资产领用单"}, nil
	case "asset_repair":
		doc, err := s.assetRepairs.GetByID(ctx, actor, bizID)
		if err != nil || doc == nil {
			return nil, err
		}
		return &bizMeta{RefType: "AssetRepair", RefID: doc.ID, No: doc.No, OrgNodeID: doc.OrgNodeID, CreatedBy: doc.RequesterID, Title: "固定资产维修单"}, nil
	case "asset_scrap":
		doc, err := s.assetScraps.GetByID(ctx, actor, bizID)
		if err != nil || doc == nil {
			return nil, err
		}
		return &bizMeta{RefType: "AssetScrap", RefID: doc.ID, No: doc.No, OrgNodeID: doc.OrgNodeID, CreatedBy: doc.RequesterID, Title: "固定资产报废单"}, nil
	default:
		return nil, nil
	}
}

func (s *Service) loadPurchaseInboundMeta(ctx context.Context, actor *authdomain.ActorScope, bizID string) (*bizMeta, error) {
	// 1. 调用“s.loadDocumentMeta”生成并返回“freightnotification.loadPurchaseInboundMeta”的业务处理结果
	return s.loadDocumentMeta(ctx, actor, "purchase_inbounds", "PurchaseInbound", "采购入库单", bizID)
}

func (s *Service) loadSalesOutboundMeta(ctx context.Context, actor *authdomain.ActorScope, bizID string) (*bizMeta, error) {
	// 1. 调用“s.loadDocumentMeta”生成并返回“freightnotification.loadSalesOutboundMeta”的业务处理结果
	return s.loadDocumentMeta(ctx, actor, "sales_outbounds", "SalesOutbound", "销售出库单", bizID)
}

func (s *Service) loadStockCountMeta(ctx context.Context, actor *authdomain.ActorScope, bizID string) (*bizMeta, error) {
	// 1. 调用“s.loadWarehouseDocumentMeta”生成并返回“freightnotification.loadStockCountMeta”的业务处理结果
	return s.loadWarehouseDocumentMeta(ctx, actor, "stock_counts", "StockCount", "盘点单", bizID)
}

func (s *Service) loadStockAdjustMeta(ctx context.Context, actor *authdomain.ActorScope, bizID string) (*bizMeta, error) {
	// 1. 调用“s.loadWarehouseDocumentMeta”生成并返回“freightnotification.loadStockAdjustMeta”的业务处理结果
	return s.loadWarehouseDocumentMeta(ctx, actor, "stock_adjusts", "StockAdjust", "调整单", bizID)
}

func (s *Service) loadDocumentMeta(ctx context.Context, actor *authdomain.ActorScope, table, refType, title, bizID string) (*bizMeta, error) {
	// 1. 调用“errors.New”校验“freightnotification.loadDocumentMeta”的业务前置条件或分支条件
	if s.q == nil {
		return nil, errors.New("service unavailable")
	}
	// 2. 在“freightnotification.loadDocumentMeta”中计算并保存业务中间结果
	args := sqlArgs{}
	// 3. 调用“args.add”获取或更新“freightnotification.loadDocumentMeta”的业务数据
	idArg := args.add(strings.TrimSpace(bizID))
	// 4. 调用“args.orgScope”获取或更新“freightnotification.loadDocumentMeta”的业务数据
	scope := args.orgScope(actor, "org_node_id")
	// 5. 在“freightnotification.loadDocumentMeta”中声明业务处理所需数据
	var id, no, createdBy string
	// 6. 在“freightnotification.loadDocumentMeta”中声明业务处理所需数据
	var orgNodeID sql.NullString
	// 7. 调用“Scan”获取或更新“freightnotification.loadDocumentMeta”的业务数据
	err := s.q.QueryRow(ctx, fmt.Sprintf(`
		SELECT id, no, org_node_id, created_by
		FROM %s
		WHERE id = %s
		  %s
		LIMIT 1
	`, table, idArg, scope), args.values...).Scan(&id, &no, &orgNodeID, &createdBy)
	// 8. 调用“isNoRows”校验“freightnotification.loadDocumentMeta”的业务前置条件或分支条件
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	// 9. 调用“nullStringValue”生成并返回“freightnotification.loadDocumentMeta”的业务处理结果
	return &bizMeta{
		RefType:   refType,
		RefID:     id,
		No:        no,
		OrgNodeID: nullStringValue(orgNodeID),
		CreatedBy: createdBy,
		Title:     title,
	}, nil
}

func (s *Service) loadWarehouseDocumentMeta(ctx context.Context, actor *authdomain.ActorScope, table, refType, title, bizID string) (*bizMeta, error) {
	// 1. 调用“errors.New”校验“freightnotification.loadWarehouseDocumentMeta”的业务前置条件或分支条件
	if s.q == nil {
		return nil, errors.New("service unavailable")
	}
	// 2. 在“freightnotification.loadWarehouseDocumentMeta”中计算并保存业务中间结果
	args := sqlArgs{}
	// 3. 调用“args.add”获取或更新“freightnotification.loadWarehouseDocumentMeta”的业务数据
	idArg := args.add(strings.TrimSpace(bizID))
	// 4. 调用“args.warehouseScope”获取或更新“freightnotification.loadWarehouseDocumentMeta”的业务数据
	scope := args.warehouseScope(actor, "warehouse_id")
	// 5. 在“freightnotification.loadWarehouseDocumentMeta”中声明业务处理所需数据
	var id, no, warehouseID, createdBy string
	// 6. 调用“Scan”获取或更新“freightnotification.loadWarehouseDocumentMeta”的业务数据
	err := s.q.QueryRow(ctx, fmt.Sprintf(`
		SELECT id, no, warehouse_id, created_by
		FROM %s
		WHERE id = %s
		  %s
		LIMIT 1
	`, table, idArg, scope), args.values...).Scan(&id, &no, &warehouseID, &createdBy)
	// 7. 调用“isNoRows”校验“freightnotification.loadWarehouseDocumentMeta”的业务前置条件或分支条件
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	// 8. 返回“freightnotification.loadWarehouseDocumentMeta”的业务处理结果
	return &bizMeta{
		RefType:   refType,
		RefID:     id,
		No:        no,
		OrgNodeID: warehouseID,
		CreatedBy: createdBy,
		Title:     title,
	}, nil
}

func (s *Service) loadRejectComment(ctx context.Context, bizType, bizID string) (string, error) {
	// 1. 在“freightnotification.loadRejectComment”中校验业务分支条件
	if s.q == nil {
		return "", nil
	}
	// 2. 调用“workflowBizType”获取或更新“freightnotification.loadRejectComment”的业务数据
	normalizedBizType := workflowBizType(bizType)
	// 3. 在“freightnotification.loadRejectComment”中声明业务处理所需数据
	var instID string
	// 4. 调用“Scan”获取或更新“freightnotification.loadRejectComment”的业务数据
	err := s.q.QueryRow(ctx, `
		SELECT id
		FROM workflow_instances
		WHERE biz_type = $1 AND biz_id = $2 AND status = $3
		ORDER BY finished_at DESC, started_at DESC
		LIMIT 1
	`, normalizedBizType, bizID, "rejected").Scan(&instID)
	// 5. 调用“isNoRows”校验“freightnotification.loadRejectComment”的业务前置条件或分支条件
	if isNoRows(err) {
		err = s.q.QueryRow(ctx, `
			SELECT id
			FROM workflow_instances
			WHERE biz_type = $1 AND biz_id = $2
			ORDER BY started_at DESC
			LIMIT 1
		`, normalizedBizType, bizID).Scan(&instID)
	}
	// 6. 调用“isNoRows”校验“freightnotification.loadRejectComment”的业务前置条件或分支条件
	if err != nil {
		if isNoRows(err) {
			return "", nil
		}
		return "", err
	}
	// 7. 在“freightnotification.loadRejectComment”中声明业务处理所需数据
	var comment sql.NullString
	// 8. 调用“Scan”获取或更新“freightnotification.loadRejectComment”的业务数据
	err = s.q.QueryRow(ctx, `
		SELECT comment
		FROM workflow_tasks
		WHERE instance_id = $1 AND action = $2 AND status = $3
		ORDER BY acted_at DESC, created_at DESC
		LIMIT 1
	`, instID, "reject", "done").Scan(&comment)
	// 9. 调用“isNoRows”校验“freightnotification.loadRejectComment”的业务前置条件或分支条件
	if err != nil {
		if isNoRows(err) {
			return "", nil
		}
		return "", err
	}
	// 10. 在“freightnotification.loadRejectComment”中校验业务分支条件
	if !comment.Valid {
		return "", nil
	}
	// 11. 调用“strings.TrimSpace”生成并返回“freightnotification.loadRejectComment”的业务处理结果
	return strings.TrimSpace(comment.String), nil
}

func (s *Service) overdueThreshold() time.Duration {
	// 1. 在“freightnotification.overdueThreshold”中校验业务分支条件
	if s.freightOverdueThreshold <= 0 {
		return 72 * time.Hour
	}
	// 2. 返回“freightnotification.overdueThreshold”的业务处理结果
	return s.freightOverdueThreshold
}

func normalizeFreightBizType(raw string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“freightnotification.normalizeFreightBizType”的业务数据
	switch strings.TrimSpace(raw) {
	case "PurchaseInbound", "purchase_inbound", "purchase-inbound", "purchase_inbounds":
		return "PurchaseInbound"
	case "SalesOutbound", "sales_outbound", "sales-outbound", "sales_outbounds":
		return "SalesOutbound"
	case "StoreTransfer", "store_transfer", "store-transfer", "store_transfers":
		return "StoreTransfer"
	case "StockCount", "stock_count", "stock-count", "stock_counts":
		return "StockCount"
	case "StockAdjust", "stock_adjust", "stock-adjust", "stock_adjusts":
		return "StockAdjust"
	default:
		return strings.TrimSpace(raw)
	}
}

func workflowNodeLabel(node string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“freightnotification.workflowNodeLabel”的业务数据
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

func auditActionToBizType(action string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“freightnotification.auditActionToBizType”的业务数据
	switch strings.TrimSpace(action) {
	case "order_request.rejected":
		return "order_request"
	case "store_transfer.rejected":
		return "store_transfer"
	case "stock_damage.rejected":
		return "stock_damage"
	case "purchase_inbound.rejected":
		return "purchase_inbound"
	case "stock_count.rejected":
		return "stock_count"
	case "stock_adjust.rejected":
		return "stock_adjust"
	case "asset_claim.rejected":
		return "asset_claim"
	case "asset_repair.rejected":
		return "asset_repair"
	case "asset_scrap.rejected":
		return "asset_scrap"
	default:
		return ""
	}
}

func workflowBizType(value string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“freightnotification.workflowBizType”的业务数据
	switch strings.TrimSpace(value) {
	case "OrderRequest", "order_request":
		return "order_request"
	case "StoreTransfer", "store_transfer":
		return "store_transfer"
	case "StockDamage", "stock_damage":
		return "stock_damage"
	case "PurchaseInbound", "purchase_inbound":
		return "purchase_inbound"
	case "StockCount", "stock_count":
		return "stock_count"
	case "StockAdjust", "stock_adjust":
		return "stock_adjust"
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

type sqlArgs struct {
	values []any
}

func (a *sqlArgs) add(value any) string {
	// 1. 调用“append”获取或更新“freightnotification.add”的业务数据
	a.values = append(a.values, value)
	// 2. 调用“strconv.Itoa”生成并返回“freightnotification.add”的业务处理结果
	return "$" + strconv.Itoa(len(a.values))
}

func (a *sqlArgs) orgScope(actor *authdomain.ActorScope, column string) string {
	// 1. 在“freightnotification.orgScope”中校验业务分支条件
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return ""
	}
	// 2. 调用“make”获取或更新“freightnotification.orgScope”的业务数据
	ids := make([]string, 0, len(actor.OrgNodeIDs))
	// 3. 调用“strings.TrimSpace”遍历并处理“freightnotification.orgScope”的业务数据
	for _, id := range actor.OrgNodeIDs {
		if id = strings.TrimSpace(id); id != "" {
			ids = append(ids, id)
		}
	}
	// 4. 调用“len”校验“freightnotification.orgScope”的业务前置条件或分支条件
	if len(ids) == 0 {
		return " AND 1 = 0"
	}
	// 5. 调用“make”获取或更新“freightnotification.orgScope”的业务数据
	placeholders := make([]string, 0, len(actor.OrgNodeIDs))
	// 6. 调用“append”遍历并处理“freightnotification.orgScope”的业务数据
	for _, id := range ids {
		placeholders = append(placeholders, a.add(id))
	}
	// 7. 调用“fmt.Sprintf”生成并返回“freightnotification.orgScope”的业务处理结果
	return fmt.Sprintf(" AND %s IN (%s)", strings.TrimSpace(column), strings.Join(placeholders, ", "))
}

func (a *sqlArgs) warehouseScope(actor *authdomain.ActorScope, column string) string {
	// 1. 在“freightnotification.warehouseScope”中校验业务分支条件
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return ""
	}
	// 2. 调用“make”获取或更新“freightnotification.warehouseScope”的业务数据
	ids := make([]string, 0, len(actor.WarehouseIDs))
	// 3. 调用“strings.TrimSpace”遍历并处理“freightnotification.warehouseScope”的业务数据
	for _, id := range actor.WarehouseIDs {
		if id = strings.TrimSpace(id); id != "" {
			ids = append(ids, id)
		}
	}
	// 4. 调用“len”校验“freightnotification.warehouseScope”的业务前置条件或分支条件
	if len(ids) == 0 {
		return " AND 1 = 0"
	}
	// 5. 调用“make”获取或更新“freightnotification.warehouseScope”的业务数据
	placeholders := make([]string, 0, len(ids))
	// 6. 调用“append”遍历并处理“freightnotification.warehouseScope”的业务数据
	for _, id := range ids {
		placeholders = append(placeholders, a.add(id))
	}
	// 7. 调用“fmt.Sprintf”生成并返回“freightnotification.warehouseScope”的业务处理结果
	return fmt.Sprintf(" AND %s IN (%s)", strings.TrimSpace(column), strings.Join(placeholders, ", "))
}

func isNoRows(err error) bool {
	// 1. 调用“errors.Is”生成并返回“freightnotification.isNoRows”的业务处理结果
	return errors.Is(err, sql.ErrNoRows)
}

func firstNonEmpty(values ...string) string {
	// 1. 调用“strings.TrimSpace”遍历并处理“freightnotification.firstNonEmpty”的业务数据
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	// 2. 返回“freightnotification.firstNonEmpty”的业务处理结果
	return ""
}

func nullStringValue(value sql.NullString) string {
	// 1. 在“freightnotification.nullStringValue”中校验业务分支条件
	if !value.Valid {
		return ""
	}
	// 2. 调用“strings.TrimSpace”生成并返回“freightnotification.nullStringValue”的业务处理结果
	return strings.TrimSpace(value.String)
}

func stringPtr(value string) *string {
	// 1. 调用“strings.TrimSpace”获取或更新“freightnotification.stringPtr”的业务数据
	value = strings.TrimSpace(value)
	// 2. 在“freightnotification.stringPtr”中校验业务分支条件
	if value == "" {
		return nil
	}
	// 3. 返回“freightnotification.stringPtr”的业务处理结果
	return &value
}
