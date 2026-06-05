package freightnotification

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	workflowdomain "cloudpsi-backend/internal/domain/workflow"
	sqlitepersist "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	"cloudpsi-backend/internal/infrastructure/support/scopes"
	"cloudpsi-backend/internal/usecase/shared"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	freightDocType = "FreightRecord"

	notificationSourceWorkflowTask = "workflow_task"
	notificationSourceRejected     = "document_rejected"
	notificationSourceFreightDue   = "freight_overdue"
)

type Service struct {
	db                      *gorm.DB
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

func NewService(
	db *gorm.DB,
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
	return &Service{
		db:                      db,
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
	if err := ensureFreightWriteRole(actor); err != nil {
		return nil, err
	}
	meta, err := s.loadFreightBizMeta(ctx, actor, p.BizType, p.BizID)
	if err != nil {
		return nil, err
	}
	if meta == nil || p.AmountCents <= 0 {
		return nil, errors.New("INVALID_REQUEST")
	}
	now := time.Now().UTC()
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
	if err := s.freightRecords.Create(ctx, item); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "freight_record.created", item.ID, item.No, item.CreatedBy, map[string]any{
		"biz_type": item.BizType,
		"biz_id":   item.BizID,
		"status":   item.PaymentStatus,
		"amount":   item.AmountCents,
	})
	return item, nil
}

func (s *Service) ListFreightRecords(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID, paymentStatus string, limit int) ([]entities.FreightRecord, error) {
	return s.freightRecords.List(ctx, actor, normalizeFreightBizType(bizType), strings.TrimSpace(bizID), strings.TrimSpace(paymentStatus), limit)
}

func (s *Service) GetFreightRecord(ctx context.Context, actor *authdomain.ActorScope, id string) (*entities.FreightRecord, error) {
	return s.freightRecords.GetByID(ctx, actor, strings.TrimSpace(id))
}

func (s *Service) UpdateFreightRecord(ctx context.Context, actor *authdomain.ActorScope, userID, id string, p UpdateFreightRecordParams) (*entities.FreightRecord, error) {
	if err := ensureFreightWriteRole(actor); err != nil {
		return nil, err
	}
	item, err := s.freightRecords.GetByID(ctx, actor, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, nil
	}
	if p.AmountCents > 0 {
		item.AmountCents = p.AmountCents
	}
	item.Carrier = strings.TrimSpace(p.Carrier)
	item.TrackingNo = strings.TrimSpace(p.TrackingNo)
	item.Remark = strings.TrimSpace(p.Remark)
	item.AttachmentURL = strings.TrimSpace(p.AttachmentURL)
	item.UpdatedAt = time.Now().UTC()
	if err := s.freightRecords.Update(ctx, item); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "freight_record.updated", item.ID, item.No, userID, map[string]any{
		"status": item.PaymentStatus,
		"amount": item.AmountCents,
	})
	return item, nil
}

func (s *Service) MarkFreightRecordPaid(ctx context.Context, actor *authdomain.ActorScope, userID, id string) (*entities.FreightRecord, bool, error) {
	if err := ensureFreightWriteRole(actor); err != nil {
		return nil, false, err
	}
	item, err := s.freightRecords.GetByID(ctx, actor, strings.TrimSpace(id))
	if err != nil {
		return nil, false, err
	}
	if item == nil {
		return nil, false, nil
	}
	if item.PaymentStatus == "paid" {
		return item, false, nil
	}
	now := time.Now().UTC()
	item.PaymentStatus = "paid"
	item.PaidAt = &now
	item.PayerUserID = stringPtr(strings.TrimSpace(userID))
	item.UpdatedAt = now
	if err := s.freightRecords.Update(ctx, item); err != nil {
		return nil, false, err
	}
	s.writeAudit(ctx, "freight_record.paid", item.ID, item.No, userID, map[string]any{
		"status":  item.PaymentStatus,
		"paid_at": item.PaidAt,
	})
	return item, true, nil
}

func (s *Service) DeleteFreightRecord(ctx context.Context, actor *authdomain.ActorScope, userID, id string) (*entities.FreightRecord, error) {
	if err := ensureFreightWriteRole(actor); err != nil {
		return nil, err
	}
	item, err := s.freightRecords.GetByID(ctx, actor, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, nil
	}
	now := time.Now().UTC()
	item.DeletedAt = &now
	item.UpdatedAt = now
	if err := s.freightRecords.Update(ctx, item); err != nil {
		return nil, err
	}
	s.writeAudit(ctx, "freight_record.deleted", item.ID, item.No, userID, map[string]any{
		"deleted_at": item.DeletedAt,
	})
	return item, nil
}

func (s *Service) GetFreightSummary(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID string) (*entities.FreightSummary, error) {
	if s.freightRecords == nil {
		return nil, errors.New("service unavailable")
	}
	return s.freightRecords.Summarize(ctx, actor, normalizeFreightBizType(bizType), strings.TrimSpace(bizID))
}

func (s *Service) writeAudit(ctx context.Context, action, docID, docNo, actorID string, detail any) {
	if s.db == nil {
		return
	}
	_ = shared.WriteAuditLog(ctx, sqlitepersist.NewGormQuerier(s.db), action, freightDocType, docID, docNo, strings.TrimSpace(actorID), detail)
}

func ensureFreightWriteRole(actor *authdomain.ActorScope) error {
	return shared.EnsureActorRole(actor, "owner", "admin", "supply_chain_lead", "store_manager")
}

func (s *Service) SummarizeFreightRecords(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID string) ([]FreightSummaryRow, error) {
	if s.db == nil {
		return nil, errors.New("service unavailable")
	}
	type row struct {
		BizType           string
		BizID             string
		Count             int64
		TotalAmountCents  int64
		UnpaidAmountCents int64
	}
	q := s.db.WithContext(ctx).
		Model(&entities.FreightRecord{}).
		Scopes(scopes.ApplyOrgScope(actor, "org_node_id")).
		Where("deleted_at IS NULL")
	if bizType = normalizeFreightBizType(bizType); bizType != "" {
		q = q.Where("biz_type = ?", bizType)
	}
	if bizID = strings.TrimSpace(bizID); bizID != "" {
		q = q.Where("biz_id = ?", bizID)
	}
	var rows []row
	if err := q.Select(
		"biz_type, biz_id, count(*) as count, coalesce(sum(amount_cents), 0) as total_amount_cents, coalesce(sum(case when payment_status = 'unpaid' then amount_cents else 0 end), 0) as unpaid_amount_cents",
	).Group("biz_type, biz_id").Order("biz_type asc, biz_id asc").Scan(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]FreightSummaryRow, 0, len(rows))
	for _, row := range rows {
		items = append(items, FreightSummaryRow{
			Key:               row.BizType + ":" + row.BizID,
			BizType:           row.BizType,
			BizID:             row.BizID,
			Count:             row.Count,
			TotalAmountCents:  row.TotalAmountCents,
			UnpaidAmountCents: row.UnpaidAmountCents,
		})
	}
	return items, nil
}

func (s *Service) ListNotifications(ctx context.Context, actor *authdomain.ActorScope, userID string, limit int, includeDismissed bool) ([]NotificationFeedItem, error) {
	items, err := s.buildNotificationFeed(ctx, actor, strings.TrimSpace(userID), limit, includeDismissed)
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Service) GetNotificationUnreadCount(ctx context.Context, actor *authdomain.ActorScope, userID string) (int64, error) {
	if s.db == nil {
		return 0, nil
	}
	args := make([]any, 0, 16)
	args = append(args, userID, userID)
	workflowScope := buildActorScopeSQL(actor, "wi.biz_org_node_id", &args)
	args = append(args, userID, userID)
	rejectScopeOrder := buildActorScopeSQL(actor, "d.org_node_id", &args)
	args = append(args, userID, userID)
	rejectScopeTransfer := buildActorScopeSQL(actor, "st.org_node_id", &args)
	args = append(args, userID, userID)
	rejectScopeDamage := buildActorScopeSQL(actor, "sd.org_node_id", &args)
	threshold := s.overdueThreshold()
	args = append(args, userID, userID, time.Now().UTC().Add(-threshold))
	freightScope := buildActorScopeSQL(actor, "f.org_node_id", &args)
	query := fmt.Sprintf(`
SELECT COALESCE(SUM(cnt), 0) FROM (
	SELECT COUNT(*) AS cnt
	FROM workflow_tasks wt
	JOIN workflow_instances wi ON wi.id = wt.instance_id
	LEFT JOIN notification_states ns ON ns.user_id = ? AND ns.source_type = '%s' AND ns.source_id = wt.id
	WHERE wt.candidate_user_id = ? AND wt.status = 'pending' %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
	UNION ALL
	SELECT COUNT(*) AS cnt
	FROM audit_logs a
	JOIN order_requests d ON d.id = a.doc_id
	LEFT JOIN notification_states ns ON ns.user_id = ? AND ns.source_type = '%s' AND ns.source_id = a.id
	WHERE a.action = 'order_request.rejected' AND d.created_by = ? %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
	UNION ALL
	SELECT COUNT(*) AS cnt
	FROM audit_logs a
	JOIN store_transfers st ON st.id = a.doc_id
	LEFT JOIN notification_states ns ON ns.user_id = ? AND ns.source_type = '%s' AND ns.source_id = a.id
	WHERE a.action = 'store_transfer.rejected' AND st.created_by = ? %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
	UNION ALL
	SELECT COUNT(*) AS cnt
	FROM audit_logs a
	JOIN stock_damages sd ON sd.id = a.doc_id
	LEFT JOIN notification_states ns ON ns.user_id = ? AND ns.source_type = '%s' AND ns.source_id = a.id
	WHERE a.action = 'stock_damage.rejected' AND sd.created_by = ? %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
	UNION ALL
	SELECT COUNT(*) AS cnt
	FROM freight_records f
	LEFT JOIN notification_states ns ON ns.user_id = ? AND ns.source_type = '%s' AND ns.source_id = f.id
	WHERE f.created_by = ? AND f.payment_status = 'unpaid' AND f.deleted_at IS NULL AND f.created_at <= ? %s
	  AND ns.dismissed_at IS NULL
	  AND ns.read_at IS NULL
) unread
`, notificationSourceWorkflowTask, workflowScope, notificationSourceRejected, rejectScopeOrder, notificationSourceRejected, rejectScopeTransfer, notificationSourceRejected, rejectScopeDamage, notificationSourceFreightDue, freightScope)
	var count int64
	return count, s.db.WithContext(ctx).Raw(query, args...).Scan(&count).Error
}

func (s *Service) MarkNotificationRead(ctx context.Context, userID, sourceType, sourceID string, at time.Time) error {
	return s.notificationStates.UpsertRead(ctx, strings.TrimSpace(userID), sourceType, sourceID, at)
}

func (s *Service) DismissNotification(ctx context.Context, userID, sourceType, sourceID string, at time.Time) error {
	return s.notificationStates.UpsertDismiss(ctx, strings.TrimSpace(userID), sourceType, sourceID, at)
}

func (s *Service) MarkAllNotificationsRead(ctx context.Context, actor *authdomain.ActorScope, userID string, at time.Time) error {
	items, err := s.buildNotificationFeed(ctx, actor, strings.TrimSpace(userID), 500, true)
	if err != nil {
		return err
	}
	refs := make([]repositories.NotificationSourceRef, 0, len(items))
	for _, item := range items {
		if item.Dismissed {
			continue
		}
		refs = append(refs, repositories.NotificationSourceRef{SourceType: item.SourceType, SourceID: item.SourceID})
	}
	return s.notificationStates.MarkAllRead(ctx, strings.TrimSpace(userID), refs, at)
}

func (s *Service) buildNotificationFeed(ctx context.Context, actor *authdomain.ActorScope, userID string, limit int, includeDismissed bool) ([]NotificationFeedItem, error) {
	workflowItems, err := s.buildWorkflowTaskNotifications(ctx, actor, userID)
	if err != nil {
		return nil, err
	}
	rejectedItems, err := s.buildRejectedNotifications(ctx, actor, userID)
	if err != nil {
		return nil, err
	}
	freightItems, err := s.buildFreightOverdueNotifications(ctx, actor, userID, limit)
	if err != nil {
		return nil, err
	}
	items := append(workflowItems, rejectedItems...)
	items = append(items, freightItems...)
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
	sort.Slice(items, func(i, j int) bool {
		if items[i].OccurredAt.Equal(items[j].OccurredAt) {
			return items[i].SourceID > items[j].SourceID
		}
		return items[i].OccurredAt.After(items[j].OccurredAt)
	})
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}

func (s *Service) buildWorkflowTaskNotifications(ctx context.Context, actor *authdomain.ActorScope, userID string) ([]NotificationFeedItem, error) {
	if s.workflowEngine == nil || s.workflowInsts == nil {
		return []NotificationFeedItem{}, nil
	}
	tasks, err := s.workflowEngine.GetMyTasks(ctx, userID, actor)
	if err != nil {
		return nil, err
	}
	items := make([]NotificationFeedItem, 0, len(tasks))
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
	return items, nil
}

func (s *Service) buildRejectedNotifications(ctx context.Context, actor *authdomain.ActorScope, userID string) ([]NotificationFeedItem, error) {
	if s.db == nil {
		return []NotificationFeedItem{}, nil
	}
	type rejectedRow struct {
		SourceID  string
		Action    string
		DocID     string
		DocNo     string
		ActorID   string
		CreatedAt time.Time
	}
	queries := []struct {
		Action  string
		Table   string
		OrgCol  string
		UserCol string
	}{
		{Action: "order_request.rejected", Table: "order_requests", OrgCol: "org_node_id", UserCol: "created_by"},
		{Action: "store_transfer.rejected", Table: "store_transfers", OrgCol: "org_node_id", UserCol: "created_by"},
		{Action: "stock_damage.rejected", Table: "stock_damages", OrgCol: "org_node_id", UserCol: "created_by"},
	}
	items := make([]NotificationFeedItem, 0)
	for _, query := range queries {
		rows := make([]rejectedRow, 0)
		tx := s.db.WithContext(ctx).Table("audit_logs AS a").
			Select(fmt.Sprintf("a.id AS source_id, a.action, a.doc_id, a.doc_no, a.actor_id, a.created_at")).
			Joins(fmt.Sprintf("JOIN %s AS d ON d.id = a.doc_id", query.Table)).
			Where("a.action = ?", query.Action).
			Where(fmt.Sprintf("d.%s = ?", query.UserCol), userID).
			Order("a.created_at desc")
		tx = tx.Scopes(scopes.ApplyOrgScope(actor, "d."+query.OrgCol))
		if err := tx.Scan(&rows).Error; err != nil {
			return nil, err
		}
		for _, row := range rows {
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
	return items, nil
}

func (s *Service) buildFreightOverdueNotifications(ctx context.Context, actor *authdomain.ActorScope, userID string, limit int) ([]NotificationFeedItem, error) {
	if s.freightRecords == nil {
		return []NotificationFeedItem{}, nil
	}
	items, err := s.freightRecords.FindOverdueUnpaidByCreator(ctx, actor, userID, time.Now().UTC().Add(-s.overdueThreshold()), limit)
	if err != nil {
		return nil, err
	}
	result := make([]NotificationFeedItem, 0, len(items))
	actorView := NotificationActor{UserID: userID}
	if s.users != nil && userID != "" {
		if user, err := s.users.GetByID(ctx, userID); err == nil && user != nil {
			actorView.Name = firstNonEmpty(user.Nickname, user.Email, user.ID)
		}
	}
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
	return result, nil
}

func (s *Service) loadFreightBizMeta(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID string) (*bizMeta, error) {
	meta, err := s.loadBizMeta(ctx, actor, normalizeFreightBizType(bizType), strings.TrimSpace(bizID))
	if err != nil {
		return nil, err
	}
	if meta == nil || strings.TrimSpace(meta.OrgNodeID) == "" {
		return nil, errors.New("NOT_FOUND")
	}
	return meta, nil
}

func (s *Service) loadBizMeta(ctx context.Context, actor *authdomain.ActorScope, bizType, bizID string) (*bizMeta, error) {
	switch normalizeFreightBizType(bizType) {
	case "PurchaseInbound":
		var doc entities.PurchaseInbound
		tx := s.db.WithContext(ctx).Model(&entities.PurchaseInbound{}).Scopes(scopes.ApplyOrgScope(actor, "org_node_id"))
		if err := tx.First(&doc, "id = ?", bizID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, nil
			}
			return nil, err
		}
		return &bizMeta{RefType: "PurchaseInbound", RefID: doc.ID, No: doc.No, OrgNodeID: stringValue(doc.OrgNodeID), CreatedBy: doc.CreatedBy, Title: "采购入库单"}, nil
	case "SalesOutbound":
		var doc entities.SalesOutbound
		tx := s.db.WithContext(ctx).Model(&entities.SalesOutbound{}).Scopes(scopes.ApplyOrgScope(actor, "org_node_id"))
		if err := tx.First(&doc, "id = ?", bizID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, nil
			}
			return nil, err
		}
		return &bizMeta{RefType: "SalesOutbound", RefID: doc.ID, No: doc.No, OrgNodeID: stringValue(doc.OrgNodeID), CreatedBy: doc.CreatedBy, Title: "销售出库单"}, nil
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

func (s *Service) loadRejectComment(ctx context.Context, bizType, bizID string) (string, error) {
	if s.db == nil {
		return "", nil
	}
	normalizedBizType := workflowBizType(bizType)
	var inst entities.WorkflowInstance
	err := s.db.WithContext(ctx).
		Where("biz_type = ? AND biz_id = ? AND status = ?", normalizedBizType, bizID, "rejected").
		Order("finished_at desc, started_at desc").
		First(&inst).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = s.db.WithContext(ctx).
			Where("biz_type = ? AND biz_id = ?", normalizedBizType, bizID).
			Order("started_at desc").
			First(&inst).Error
	}
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	type row struct {
		Comment string
	}
	var result row
	err = s.db.WithContext(ctx).
		Table("workflow_tasks").
		Select("comment").
		Where("instance_id = ? AND action = ? AND status = ?", inst.ID, "reject", "done").
		Order("acted_at desc, created_at desc").
		Limit(1).
		Scan(&result).Error
	return strings.TrimSpace(result.Comment), err
}

func (s *Service) overdueThreshold() time.Duration {
	if s.freightOverdueThreshold <= 0 {
		return 72 * time.Hour
	}
	return s.freightOverdueThreshold
}

func normalizeFreightBizType(raw string) string {
	switch strings.TrimSpace(raw) {
	case "PurchaseInbound", "purchase_inbound", "purchase-inbound", "purchase_inbounds":
		return "PurchaseInbound"
	case "SalesOutbound", "sales_outbound", "sales-outbound", "sales_outbounds":
		return "SalesOutbound"
	case "StoreTransfer", "store_transfer", "store-transfer", "store_transfers":
		return "StoreTransfer"
	default:
		return strings.TrimSpace(raw)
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

func auditActionToBizType(action string) string {
	switch strings.TrimSpace(action) {
	case "order_request.rejected":
		return "order_request"
	case "store_transfer.rejected":
		return "store_transfer"
	case "stock_damage.rejected":
		return "stock_damage"
	default:
		return ""
	}
}

func workflowBizType(value string) string {
	switch strings.TrimSpace(value) {
	case "OrderRequest", "order_request":
		return "order_request"
	case "StoreTransfer", "store_transfer":
		return "store_transfer"
	case "StockDamage", "stock_damage":
		return "stock_damage"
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

func buildActorScopeSQL(actor *authdomain.ActorScope, column string, args *[]any) string {
	if actor == nil || actor.Mode == authdomain.ScopeModeGlobal {
		return ""
	}
	if len(actor.OrgNodeIDs) == 0 {
		return " AND 1=0"
	}
	placeholders := make([]string, 0, len(actor.OrgNodeIDs))
	for _, id := range actor.OrgNodeIDs {
		placeholders = append(placeholders, "?")
		*args = append(*args, id)
	}
	return fmt.Sprintf(" AND %s IN (%s)", column, strings.Join(placeholders, ","))
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func stringPtr(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}
