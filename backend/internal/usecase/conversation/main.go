package conversation

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"cloudpsi-backend/internal/domain/entities"
	"cloudpsi-backend/internal/domain/repositories"
	piService "cloudpsi-backend/internal/usecase/purchaseinbound"
	prService "cloudpsi-backend/internal/usecase/purchasereturn"
	soService "cloudpsi-backend/internal/usecase/salesoutbound"
	srService "cloudpsi-backend/internal/usecase/salesreturn"
	"cloudpsi-backend/internal/usecase/shared"
	saService "cloudpsi-backend/internal/usecase/stockadjust"
	scService "cloudpsi-backend/internal/usecase/stockcount"
	"github.com/google/uuid"
)

type session struct {
	ID        string
	UserID    string
	Status    string
	Draft     Draft
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Service struct {
	mu              sync.Mutex
	sessions        map[string]*session
	q               repositories.Querier
	txManager       repositories.TxManager
	purchaseInbound piService.Contract
	purchaseReturn  prService.Contract
	salesOutbound   soService.Contract
	salesReturn     srService.Contract
	stockCount      scService.Contract
	stockAdjust     saService.Contract
}

func New(
	q repositories.Querier,
	txManager repositories.TxManager,
	purchaseInbound piService.Contract,
	purchaseReturn prService.Contract,
	salesOutbound soService.Contract,
	salesReturn srService.Contract,
	stockCount scService.Contract,
	stockAdjust saService.Contract,
) Contract {
	// 1. 返回“conversation.New”的业务处理结果
	return &Service{
		sessions:        map[string]*session{},
		q:               q,
		txManager:       txManager,
		purchaseInbound: purchaseInbound,
		purchaseReturn:  purchaseReturn,
		salesOutbound:   salesOutbound,
		salesReturn:     salesReturn,
		stockCount:      stockCount,
		stockAdjust:     stockAdjust,
	}
}

func (s *Service) querier(ctx context.Context) (repositories.Querier, error) {
	// 1. 调用“repositories.QuerierFromContext”获取或更新“conversation.querier”的业务数据
	q := repositories.QuerierFromContext(ctx, s.q)
	// 2. 调用“errors.New”校验“conversation.querier”的业务前置条件或分支条件
	if q == nil {
		return nil, errors.New("nil db")
	}
	// 3. 返回“conversation.querier”的业务处理结果
	return q, nil
}

func conversationNoRows(err error) bool {
	// 1. 调用“errors.Is”生成并返回“conversation.conversationNoRows”的业务处理结果
	return errors.Is(err, sql.ErrNoRows)
}

func (s *Service) CreateConversation(ctx context.Context, userID string) (*Conversation, error) {
	// 1. 在“conversation.CreateConversation”中计算并保存业务中间结果
	_ = ctx
	// 2. 调用“errors.New”校验“conversation.CreateConversation”的业务前置条件或分支条件
	if userID == "" {
		return nil, errors.New("MISSING_USER")
	}
	// 3. 调用“uuid.NewString”获取或更新“conversation.CreateConversation”的业务数据
	id := uuid.NewString()
	// 4. 调用“UTC”获取或更新“conversation.CreateConversation”的业务数据
	now := time.Now().UTC()
	// 5. 调用“s.mu.Lock”获取或更新“conversation.CreateConversation”的业务数据
	s.mu.Lock()
	// 6. 在“conversation.CreateConversation”中计算并保存业务中间结果
	s.sessions[id] = &session{
		ID:     id,
		UserID: userID,
		Status: "active",
		Draft: Draft{
			Intent: "",
			Slots:  map[string]any{},
			Lines:  []map[string]any{},
			Meta:   map[string]interface{}{},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	// 7. 调用“s.mu.Unlock”获取或更新“conversation.CreateConversation”的业务数据
	s.mu.Unlock()
	// 8. 返回“conversation.CreateConversation”的业务处理结果
	return &Conversation{ID: id}, nil
}

func (s *Service) SendMessage(ctx context.Context, userID, conversationID, text string) (*Reply, *Draft, error) {
	// 1. 在“conversation.SendMessage”中计算并保存业务中间结果
	_ = ctx
	// 2. 调用“strings.TrimSpace”获取或更新“conversation.SendMessage”的业务数据
	text = strings.TrimSpace(text)
	// 3. 调用“errors.New”校验“conversation.SendMessage”的业务前置条件或分支条件
	if userID == "" {
		return nil, nil, errors.New("MISSING_USER")
	}
	// 4. 调用“errors.New”校验“conversation.SendMessage”的业务前置条件或分支条件
	if conversationID == "" {
		return nil, nil, errors.New("MISSING_CONVERSATION_ID")
	}
	// 5. 在“conversation.SendMessage”中校验业务分支条件
	if text == "" {
		return &Reply{Type: "QUESTION", Text: "你想做什么？可以说：入库 / 出库 / 盘点 / 调整 / 查库存。"}, &Draft{Intent: "", Slots: map[string]any{}}, nil
	}

	// 6. 调用“s.mu.Lock”获取或更新“conversation.SendMessage”的业务数据
	s.mu.Lock()
	// 7. 在“conversation.SendMessage”中计算并保存业务中间结果
	ss := s.sessions[conversationID]
	// 8. 调用“s.mu.Unlock”校验“conversation.SendMessage”的业务前置条件或分支条件
	if ss == nil {
		s.mu.Unlock()
		return nil, nil, errors.New("CONVERSATION_NOT_FOUND")
	}
	// 9. 调用“s.mu.Unlock”校验“conversation.SendMessage”的业务前置条件或分支条件
	if ss.UserID != userID {
		s.mu.Unlock()
		return nil, nil, errors.New("CONVERSATION_FORBIDDEN")
	}
	// 10. 调用“s.mu.Unlock”校验“conversation.SendMessage”的业务前置条件或分支条件
	if ss.Status != "active" {
		d := ss.Draft
		s.mu.Unlock()
		return &Reply{Type: "INFO", Text: "该会话已结束，请新建会话继续。"}, &d, nil
	}

	// 11. 调用“classifyIntent”校验“conversation.SendMessage”的业务前置条件或分支条件
	if ss.Draft.Intent == "" {
		ss.Draft.Intent = classifyIntent(text)
		ss.UpdatedAt = time.Now().UTC()
		draft := ss.Draft
		if draft.Intent == "" {
			s.mu.Unlock()
			return &Reply{Type: "QUESTION", Text: "我没理解你的意图。你可以说：入库 / 出库 / 盘点 / 调整 / 查库存 / 查单据 / 建商品。"}, &draft, nil
		}
		var (
			reply *Reply
			err   error
		)
		if shouldProcessImmediately(draft.Intent) {
			reply, draft, err = s.advanceDraft(ctx, draft, text)
		} else {
			reply = &Reply{Type: "QUESTION", Text: firstQuestionForIntent(draft.Intent)}
		}
		ss.Draft = draft
		s.mu.Unlock()
		return reply, &draft, err
	}

	// 12. 调用“s.advanceDraft”获取或更新“conversation.SendMessage”的业务数据
	reply, updated, err := s.advanceDraft(ctx, ss.Draft, text)
	// 13. 在“conversation.SendMessage”中计算并保存业务中间结果
	ss.Draft = updated
	// 14. 调用“UTC”获取或更新“conversation.SendMessage”的业务数据
	ss.UpdatedAt = time.Now().UTC()
	// 15. 在“conversation.SendMessage”中计算并保存业务中间结果
	d := ss.Draft
	// 16. 调用“s.mu.Unlock”获取或更新“conversation.SendMessage”的业务数据
	s.mu.Unlock()
	// 17. 返回“conversation.SendMessage”的业务处理结果
	return reply, &d, err
}

func (s *Service) Commit(ctx context.Context, userID, conversationID string) (*CommitResult, error) {
	// 1. 调用“errors.New”校验“conversation.Commit”的业务前置条件或分支条件
	if userID == "" {
		return nil, errors.New("MISSING_USER")
	}
	// 2. 调用“errors.New”校验“conversation.Commit”的业务前置条件或分支条件
	if conversationID == "" {
		return nil, errors.New("MISSING_CONVERSATION_ID")
	}

	// 3. 在“conversation.Commit”中声明业务处理所需数据
	var draft Draft
	// 4. 调用“s.mu.Lock”获取或更新“conversation.Commit”的业务数据
	s.mu.Lock()
	// 5. 在“conversation.Commit”中计算并保存业务中间结果
	ss := s.sessions[conversationID]
	// 6. 调用“s.mu.Unlock”校验“conversation.Commit”的业务前置条件或分支条件
	if ss == nil {
		s.mu.Unlock()
		return nil, errors.New("CONVERSATION_NOT_FOUND")
	}
	// 7. 调用“s.mu.Unlock”校验“conversation.Commit”的业务前置条件或分支条件
	if ss.UserID != userID {
		s.mu.Unlock()
		return nil, errors.New("CONVERSATION_FORBIDDEN")
	}
	// 8. 调用“s.mu.Unlock”校验“conversation.Commit”的业务前置条件或分支条件
	if ss.Status != "active" {
		s.mu.Unlock()
		return nil, errors.New("CONVERSATION_ENDED")
	}
	// 9. 在“conversation.Commit”中计算并保存业务中间结果
	draft = ss.Draft
	// 10. 调用“s.mu.Unlock”获取或更新“conversation.Commit”的业务数据
	s.mu.Unlock()

	// 11. 调用“s.commitDraft”获取或更新“conversation.Commit”的业务数据
	result, err := s.commitDraft(ctx, userID, draft)
	// 12. 在“conversation.Commit”中校验业务分支条件
	if err != nil {
		return nil, err
	}

	// 13. 调用“s.mu.Lock”获取或更新“conversation.Commit”的业务数据
	s.mu.Lock()
	// 14. 调用“UTC”校验“conversation.Commit”的业务前置条件或分支条件
	if ss = s.sessions[conversationID]; ss != nil {
		ss.Status = "committed"
		ss.UpdatedAt = time.Now().UTC()
	}
	// 15. 调用“s.mu.Unlock”获取或更新“conversation.Commit”的业务数据
	s.mu.Unlock()

	// 16. 返回“conversation.Commit”的业务处理结果
	return result, nil
}

func (s *Service) Cancel(ctx context.Context, userID, conversationID string) error {
	// 1. 在“conversation.Cancel”中计算并保存业务中间结果
	_ = ctx
	// 2. 调用“errors.New”校验“conversation.Cancel”的业务前置条件或分支条件
	if userID == "" {
		return errors.New("MISSING_USER")
	}
	// 3. 调用“errors.New”校验“conversation.Cancel”的业务前置条件或分支条件
	if conversationID == "" {
		return errors.New("MISSING_CONVERSATION_ID")
	}
	// 4. 调用“s.mu.Lock”获取或更新“conversation.Cancel”的业务数据
	s.mu.Lock()
	// 5. 调用“s.mu.Unlock”获取或更新“conversation.Cancel”的业务数据
	defer s.mu.Unlock()
	// 6. 在“conversation.Cancel”中计算并保存业务中间结果
	ss := s.sessions[conversationID]
	// 7. 调用“errors.New”校验“conversation.Cancel”的业务前置条件或分支条件
	if ss == nil {
		return errors.New("CONVERSATION_NOT_FOUND")
	}
	// 8. 调用“errors.New”校验“conversation.Cancel”的业务前置条件或分支条件
	if ss.UserID != userID {
		return errors.New("CONVERSATION_FORBIDDEN")
	}
	// 9. 在“conversation.Cancel”中计算并保存业务中间结果
	ss.Status = "canceled"
	// 10. 调用“UTC”获取或更新“conversation.Cancel”的业务数据
	ss.UpdatedAt = time.Now().UTC()
	// 11. 返回“conversation.Cancel”的业务处理结果
	return nil
}

func (s *Service) commitDraft(ctx context.Context, userID string, draft Draft) (*CommitResult, error) {
	// 1. 调用“strings.TrimSpace”获取或更新“conversation.commitDraft”的业务数据
	switch draft.Intent {
	case "purchase_inbound.create":
		supplierName, _ := draft.Slots["supplier_name"].(string)
		if strings.TrimSpace(supplierName) == "" {
			return nil, errors.New("SUPPLIER_REQUIRED")
		}
		lines := make([]piService.LineParam, 0, len(draft.Lines))
		for _, ln := range draft.Lines {
			line, err := toPurchaseLine(ln)
			if err != nil {
				return nil, err
			}
			lines = append(lines, line)
		}
		doc, err := s.purchaseInbound.CreateDraft(ctx, piService.CreateDraftParams{
			CreatedBy:    userID,
			SupplierName: supplierName,
			Remark:       stringSlot(draft.Slots, "remark"),
			Lines:        lines,
		})
		if err != nil {
			return nil, err
		}
		doc, err = s.purchaseInbound.Submit(ctx, doc.ID, userID)
		if err != nil {
			return nil, err
		}
		return &CommitResult{DocType: "purchase_inbound", DocID: doc.ID, DocNo: doc.No, Status: doc.Status}, nil
	case "sales_outbound.create":
		customerName, _ := draft.Slots["customer_name"].(string)
		if strings.TrimSpace(customerName) == "" {
			return nil, errors.New("CUSTOMER_REQUIRED")
		}
		lines := make([]soService.LineParam, 0, len(draft.Lines))
		for _, ln := range draft.Lines {
			line, err := toSalesLine(ln)
			if err != nil {
				return nil, err
			}
			lines = append(lines, line)
		}
		doc, err := s.salesOutbound.CreateDraft(ctx, soService.CreateDraftParams{
			CreatedBy:    userID,
			CustomerName: customerName,
			Remark:       stringSlot(draft.Slots, "remark"),
			Lines:        lines,
		})
		if err != nil {
			return nil, err
		}
		doc, err = s.salesOutbound.Submit(ctx, doc.ID, userID)
		if err != nil {
			return nil, err
		}
		return &CommitResult{DocType: "sales_outbound", DocID: doc.ID, DocNo: doc.No, Status: doc.Status}, nil
	case "purchase_return.create":
		sourceDocNo := stringSlot(draft.Slots, "source_doc_no")
		if sourceDocNo == "" {
			return nil, errors.New("SOURCE_DOC_REQUIRED")
		}
		source, err := s.findPurchaseInboundByNo(ctx, sourceDocNo)
		if err != nil {
			return nil, err
		}
		lines := make([]prService.LineParam, 0, len(draft.Lines))
		for _, ln := range draft.Lines {
			sourceLineID, _ := ln["source_line_id"].(string)
			qty, ok := intValue(ln["qty"])
			if strings.TrimSpace(sourceLineID) == "" || !ok || qty <= 0 {
				continue
			}
			lines = append(lines, prService.LineParam{SourceLineID: sourceLineID, Qty: qty})
		}
		if len(lines) == 0 {
			return nil, errors.New("LINES_REQUIRED")
		}
		doc, err := s.purchaseReturn.CreateDraft(ctx, prService.CreateDraftParams{
			CreatedBy:   userID,
			SourceDocID: source.ID,
			Remark:      stringSlot(draft.Slots, "remark"),
			Lines:       lines,
		})
		if err != nil {
			return nil, err
		}
		doc, err = s.purchaseReturn.Submit(ctx, doc.ID, userID)
		if err != nil {
			return nil, err
		}
		return &CommitResult{DocType: "purchase_return", DocID: doc.ID, DocNo: doc.No, Status: doc.Status}, nil
	case "sales_return.create":
		sourceDocNo := stringSlot(draft.Slots, "source_doc_no")
		if sourceDocNo == "" {
			return nil, errors.New("SOURCE_DOC_REQUIRED")
		}
		source, err := s.findSalesOutboundByNo(ctx, sourceDocNo)
		if err != nil {
			return nil, err
		}
		lines := make([]srService.LineParam, 0, len(draft.Lines))
		for _, ln := range draft.Lines {
			sourceLineID, _ := ln["source_line_id"].(string)
			qty, ok := intValue(ln["qty"])
			if strings.TrimSpace(sourceLineID) == "" || !ok || qty <= 0 {
				continue
			}
			lines = append(lines, srService.LineParam{SourceLineID: sourceLineID, Qty: qty})
		}
		if len(lines) == 0 {
			return nil, errors.New("LINES_REQUIRED")
		}
		doc, err := s.salesReturn.CreateDraft(ctx, srService.CreateDraftParams{
			CreatedBy:   userID,
			SourceDocID: source.ID,
			Remark:      stringSlot(draft.Slots, "remark"),
			Lines:       lines,
		})
		if err != nil {
			return nil, err
		}
		doc, err = s.salesReturn.Submit(ctx, doc.ID, userID)
		if err != nil {
			return nil, err
		}
		return &CommitResult{DocType: "sales_return", DocID: doc.ID, DocNo: doc.No, Status: doc.Status}, nil
	case "stock.count":
		lines := make([]scService.LineParam, 0, len(draft.Lines))
		for _, ln := range draft.Lines {
			productName, _ := ln["product_name"].(string)
			countQty, ok := intValue(ln["count_qty"])
			if strings.TrimSpace(productName) == "" {
				return nil, errors.New("PRODUCT_REQUIRED")
			}
			if !ok || countQty < 0 {
				return nil, errors.New("INVALID_QTY")
			}
			lines = append(lines, scService.LineParam{ProductName: productName, CountQty: countQty})
		}
		doc, err := s.stockCount.CreateDraft(ctx, scService.CreateDraftParams{
			CreatedBy: userID,
			Remark:    stringSlot(draft.Slots, "remark"),
			Lines:     lines,
		})
		if err != nil {
			return nil, err
		}
		doc, err = s.stockCount.Submit(ctx, doc.ID, userID)
		if err != nil {
			return nil, err
		}
		return &CommitResult{DocType: "stock_count", DocID: doc.ID, DocNo: doc.No, Status: doc.Status}, nil
	case "stock.adjust":
		reason, _ := draft.Slots["reason"].(string)
		if strings.TrimSpace(reason) == "" {
			return nil, errors.New("REASON_REQUIRED")
		}
		lines := make([]saService.LineParam, 0, len(draft.Lines))
		for _, ln := range draft.Lines {
			productName, _ := ln["product_name"].(string)
			qtyDelta, ok := intValue(ln["qty_delta"])
			if strings.TrimSpace(productName) == "" {
				return nil, errors.New("PRODUCT_REQUIRED")
			}
			if !ok || qtyDelta == 0 {
				return nil, errors.New("INVALID_QTY")
			}
			lines = append(lines, saService.LineParam{ProductName: productName, QtyDelta: qtyDelta})
		}
		doc, err := s.stockAdjust.CreateDraft(ctx, saService.CreateDraftParams{
			CreatedBy: userID,
			Reason:    reason,
			Remark:    stringSlot(draft.Slots, "remark"),
			Lines:     lines,
		})
		if err != nil {
			return nil, err
		}
		doc, err = s.stockAdjust.Submit(ctx, doc.ID, userID)
		if err != nil {
			return nil, err
		}
		return &CommitResult{DocType: "stock_adjust", DocID: doc.ID, DocNo: doc.No, Status: doc.Status}, nil
	case "stock.query", "document.query", "masterdata.create":
		return nil, errors.New("UNSUPPORTED_INTENT")
	default:
		return nil, errors.New("UNSUPPORTED_INTENT")
	}
}

func classifyIntent(text string) string {
	// 1. 调用“strings.ToLower”获取或更新“conversation.classifyIntent”的业务数据
	t := strings.ToLower(strings.TrimSpace(text))
	// 2. 调用“strings.Contains”获取或更新“conversation.classifyIntent”的业务数据
	switch {
	case strings.Contains(t, "采购退货") || strings.Contains(t, "退供应商"):
		return "purchase_return.create"
	case strings.Contains(t, "销售退货") || strings.Contains(t, "客户退货"):
		return "sales_return.create"
	case strings.Contains(t, "退货"):
		return "sales_return.create"
	case strings.Contains(t, "入库"):
		return "purchase_inbound.create"
	case strings.Contains(t, "出库"):
		return "sales_outbound.create"
	case strings.Contains(t, "建档") || strings.Contains(t, "建商品") || strings.Contains(t, "建客户") || strings.Contains(t, "建供应商") || strings.Contains(t, "新建商品") || strings.Contains(t, "新建客户") || strings.Contains(t, "新建供应商"):
		return "masterdata.create"
	case strings.Contains(t, "查单") || strings.Contains(t, "单据"):
		return "document.query"
	case strings.Contains(t, "盘点"):
		return "stock.count"
	case strings.Contains(t, "调整") || strings.Contains(t, "报损") || strings.Contains(t, "报溢"):
		return "stock.adjust"
	case strings.Contains(t, "查") || strings.Contains(t, "库存"):
		return "stock.query"
	default:
		return ""
	}
}

func firstQuestionForIntent(intent string) string {
	// 1. 在“conversation.firstQuestionForIntent”中按业务条件选择处理分支
	switch intent {
	case "purchase_inbound.create":
		return "要入库哪些商品？请按 `商品名 数量 单价` 输入，例如：`可乐 24 3.2`。"
	case "sales_outbound.create":
		return "要出库哪些商品？请按 `商品名 数量 单价` 输入，例如：`纸巾 10 12.5`。"
	case "purchase_return.create":
		return "要退哪张采购单？请输入原单号，例如：`PI-20260323-ABCD`。"
	case "sales_return.create":
		return "要退哪张销售单？请输入原单号，例如：`SO-20260323-ABCD`。"
	case "stock.count":
		return "要盘点哪种商品？请按 `商品名 实盘数量` 输入，例如：`可乐 68`。"
	case "stock.adjust":
		return "要调整哪种商品？请按 `商品名 调整数` 输入，例如：`可乐 -5` 或 `可乐 8`。"
	case "stock.query":
		return "要查哪个商品？可以直接说商品名，例如：`可乐`。不填商品时会返回当前库存摘要。"
	case "document.query":
		return "要查哪类单据？可以直接说：`采购 待审核`、`销售 已完成`、`退货`。不填条件时会返回最近单据。"
	case "masterdata.create":
		return "要建什么档案？请输入 `商品 名称`、`客户 名称` 或 `供应商 名称`。"
	default:
		return "你想做什么？可以说：入库 / 出库 / 盘点 / 调整 / 查库存 / 查单据 / 建商品。"
	}
}

func shouldProcessImmediately(intent string) bool {
	// 1. 在“conversation.shouldProcessImmediately”中按业务条件选择处理分支
	switch intent {
	case "purchase_return.create", "sales_return.create", "stock.query", "document.query", "masterdata.create":
		return true
	default:
		return false
	}
}

func (s *Service) advanceDraft(ctx context.Context, d Draft, text string) (*Reply, Draft, error) {
	// 1. 调用“advancePurchaseInbound”获取或更新“conversation.advanceDraft”的业务数据
	switch d.Intent {
	case "purchase_inbound.create":
		reply, updated := advancePurchaseInbound(d, text)
		note, err := s.syncDraftPricePermission(ctx, &updated)
		if err != nil {
			return nil, updated, err
		}
		return appendReplyNote(reply, note), updated, nil
	case "purchase_return.create":
		return s.advancePurchaseReturn(ctx, d, text)
	case "sales_outbound.create":
		reply, updated := advanceSalesOutbound(d, text)
		note, err := s.syncDraftPricePermission(ctx, &updated)
		if err != nil {
			return nil, updated, err
		}
		return appendReplyNote(reply, note), updated, nil
	case "sales_return.create":
		return s.advanceSalesReturn(ctx, d, text)
	case "stock.count":
		reply, updated := advanceStockCount(d, text)
		return reply, updated, nil
	case "stock.adjust":
		reply, updated := advanceStockAdjust(d, text)
		return reply, updated, nil
	case "stock.query":
		return s.advanceStockQuery(ctx, d, text)
	case "document.query":
		return s.advanceDocumentQuery(ctx, d, text)
	case "masterdata.create":
		return s.advanceMasterDataCreate(ctx, d, text)
	default:
		return &Reply{Type: "INFO", Text: "当前会话还没有可执行的录单流程，请重新开始。"}, d, nil
	}
}

func advancePurchaseInbound(d Draft, text string) (*Reply, Draft) {
	// 1. 调用“initDraft”获取或更新“conversation.advancePurchaseInbound”的业务数据
	initDraft(&d)
	// 2. 调用“applyDraftRemarkCommand”校验“conversation.advancePurchaseInbound”的业务前置条件或分支条件
	if handled := applyDraftRemarkCommand(&d, text); handled {
		return purchaseInboundProgressReply(d), d
	}
	// 3. 调用“applyLineAppendCommand”校验“conversation.advancePurchaseInbound”的业务前置条件或分支条件
	if handled := applyLineAppendCommand(&d, text, parsePriceLine); handled {
		return purchaseInboundProgressReply(d), d
	}
	// 4. 调用“applyLineDeleteCommand”校验“conversation.advancePurchaseInbound”的业务前置条件或分支条件
	if handled := applyLineDeleteCommand(&d, text); handled {
		return purchaseInboundProgressReply(d), d
	}
	// 5. 调用“applyLineStringCommand”校验“conversation.advancePurchaseInbound”的业务前置条件或分支条件
	if handled := applyLineStringCommand(&d, text, "product_name", []string{"改商品", "商品改成"}); handled {
		return purchaseInboundProgressReply(d), d
	}
	// 6. 调用“applyLineIntCommand”校验“conversation.advancePurchaseInbound”的业务前置条件或分支条件
	if handled := applyLineIntCommand(&d, text, "qty", []string{"改数量", "数量改成"}); handled {
		return purchaseInboundProgressReply(d), d
	}
	// 7. 调用“applyLineMoneyCommand”校验“conversation.advancePurchaseInbound”的业务前置条件或分支条件
	if handled := applyLineMoneyCommand(&d, text, "unit_price_cents", []string{"改单价", "单价改成"}); handled {
		return purchaseInboundProgressReply(d), d
	}
	// 8. 调用“applySlotCommand”校验“conversation.advancePurchaseInbound”的业务前置条件或分支条件
	if handled := applySlotCommand(&d, text, "supplier_name", []string{"改供应商", "供应商改成"}); handled {
		return purchaseInboundProgressReply(d), d
	}
	// 9. 调用“len”校验“conversation.advancePurchaseInbound”的业务前置条件或分支条件
	if len(d.Lines) == 0 {
		line, ok := parsePriceLine(text)
		if !ok {
			return &Reply{Type: "QUESTION", Text: "没解析到商品行。请按 `商品名 数量 单价` 输入，例如：`可乐 24 3.2`。"}, d
		}
		d.Lines = append(d.Lines, line)
		return &Reply{Type: "QUESTION", Text: "供应商是谁？例如：`老王`。"}, d
	}
	// 10. 调用“strings.TrimSpace”校验“conversation.advancePurchaseInbound”的业务前置条件或分支条件
	if _, ok := d.Slots["supplier_name"]; !ok {
		supplier := strings.TrimSpace(text)
		if supplier == "" {
			return &Reply{Type: "QUESTION", Text: "供应商是谁？例如：`老王`。"}, d
		}
		d.Slots["supplier_name"] = supplier
		return confirmReply("采购入库", d), d
	}
	// 11. 调用“finalizeDraftReply”生成并返回“conversation.advancePurchaseInbound”的业务处理结果
	return finalizeDraftReply(d)
}

func advanceSalesOutbound(d Draft, text string) (*Reply, Draft) {
	// 1. 调用“initDraft”获取或更新“conversation.advanceSalesOutbound”的业务数据
	initDraft(&d)
	// 2. 调用“applyDraftRemarkCommand”校验“conversation.advanceSalesOutbound”的业务前置条件或分支条件
	if handled := applyDraftRemarkCommand(&d, text); handled {
		return salesOutboundProgressReply(d), d
	}
	// 3. 调用“applyLineAppendCommand”校验“conversation.advanceSalesOutbound”的业务前置条件或分支条件
	if handled := applyLineAppendCommand(&d, text, parsePriceLine); handled {
		return salesOutboundProgressReply(d), d
	}
	// 4. 调用“applyLineDeleteCommand”校验“conversation.advanceSalesOutbound”的业务前置条件或分支条件
	if handled := applyLineDeleteCommand(&d, text); handled {
		return salesOutboundProgressReply(d), d
	}
	// 5. 调用“applyLineStringCommand”校验“conversation.advanceSalesOutbound”的业务前置条件或分支条件
	if handled := applyLineStringCommand(&d, text, "product_name", []string{"改商品", "商品改成"}); handled {
		return salesOutboundProgressReply(d), d
	}
	// 6. 调用“applyLineIntCommand”校验“conversation.advanceSalesOutbound”的业务前置条件或分支条件
	if handled := applyLineIntCommand(&d, text, "qty", []string{"改数量", "数量改成"}); handled {
		return salesOutboundProgressReply(d), d
	}
	// 7. 调用“applyLineMoneyCommand”校验“conversation.advanceSalesOutbound”的业务前置条件或分支条件
	if handled := applyLineMoneyCommand(&d, text, "unit_price_cents", []string{"改单价", "单价改成"}); handled {
		return salesOutboundProgressReply(d), d
	}
	// 8. 调用“applySlotCommand”校验“conversation.advanceSalesOutbound”的业务前置条件或分支条件
	if handled := applySlotCommand(&d, text, "customer_name", []string{"改客户", "客户改成"}); handled {
		return salesOutboundProgressReply(d), d
	}
	// 9. 调用“len”校验“conversation.advanceSalesOutbound”的业务前置条件或分支条件
	if len(d.Lines) == 0 {
		line, ok := parsePriceLine(text)
		if !ok {
			return &Reply{Type: "QUESTION", Text: "没解析到商品行。请按 `商品名 数量 单价` 输入，例如：`纸巾 10 12.5`。"}, d
		}
		d.Lines = append(d.Lines, line)
		return &Reply{Type: "QUESTION", Text: "客户是谁？例如：`张三商贸`。"}, d
	}
	// 10. 调用“strings.TrimSpace”校验“conversation.advanceSalesOutbound”的业务前置条件或分支条件
	if _, ok := d.Slots["customer_name"]; !ok {
		customer := strings.TrimSpace(text)
		if customer == "" {
			return &Reply{Type: "QUESTION", Text: "客户是谁？例如：`张三商贸`。"}, d
		}
		d.Slots["customer_name"] = customer
		return confirmReply("销售出库", d), d
	}
	// 11. 调用“finalizeDraftReply”生成并返回“conversation.advanceSalesOutbound”的业务处理结果
	return finalizeDraftReply(d)
}

func (s *Service) advancePurchaseReturn(ctx context.Context, d Draft, text string) (*Reply, Draft, error) {
	// 1. 调用“initDraft”获取或更新“conversation.advancePurchaseReturn”的业务数据
	initDraft(&d)
	// 2. 调用“applyDraftRemarkCommand”校验“conversation.advancePurchaseReturn”的业务前置条件或分支条件
	if handled := applyDraftRemarkCommand(&d, text); handled {
		return purchaseReturnProgressReply(d), d, nil
	}
	// 3. 调用“s.tryLoadReturnSource”校验“conversation.advancePurchaseReturn”的业务前置条件或分支条件
	if loaded, err := s.tryLoadReturnSource(ctx, &d, text, "purchase"); loaded || err != nil {
		if err != nil {
			return nil, d, err
		}
		return purchaseReturnProgressReply(d), d, nil
	}
	// 4. 调用“applyReturnQuantityCommand”校验“conversation.advancePurchaseReturn”的业务前置条件或分支条件
	if handled := applyReturnQuantityCommand(&d, text); handled {
		return purchaseReturnProgressReply(d), d, nil
	}
	// 5. 在“conversation.advancePurchaseReturn”中校验业务分支条件
	if _, ok := d.Slots["source_doc_no"]; !ok {
		return &Reply{Type: "QUESTION", Text: "要退哪张采购单？请输入原单号，例如：`PI-20260323-ABCD`。"}, d, nil
	}
	// 6. 调用“finalizeDraftReply”获取或更新“conversation.advancePurchaseReturn”的业务数据
	reply, updated := finalizeDraftReply(d)
	// 7. 返回“conversation.advancePurchaseReturn”的业务处理结果
	return reply, updated, nil
}

func (s *Service) advanceSalesReturn(ctx context.Context, d Draft, text string) (*Reply, Draft, error) {
	// 1. 调用“initDraft”获取或更新“conversation.advanceSalesReturn”的业务数据
	initDraft(&d)
	// 2. 调用“applyDraftRemarkCommand”校验“conversation.advanceSalesReturn”的业务前置条件或分支条件
	if handled := applyDraftRemarkCommand(&d, text); handled {
		return salesReturnProgressReply(d), d, nil
	}
	// 3. 调用“s.tryLoadReturnSource”校验“conversation.advanceSalesReturn”的业务前置条件或分支条件
	if loaded, err := s.tryLoadReturnSource(ctx, &d, text, "sales"); loaded || err != nil {
		if err != nil {
			return nil, d, err
		}
		return salesReturnProgressReply(d), d, nil
	}
	// 4. 调用“applyReturnQuantityCommand”校验“conversation.advanceSalesReturn”的业务前置条件或分支条件
	if handled := applyReturnQuantityCommand(&d, text); handled {
		return salesReturnProgressReply(d), d, nil
	}
	// 5. 在“conversation.advanceSalesReturn”中校验业务分支条件
	if _, ok := d.Slots["source_doc_no"]; !ok {
		return &Reply{Type: "QUESTION", Text: "要退哪张销售单？请输入原单号，例如：`SO-20260323-ABCD`。"}, d, nil
	}
	// 6. 调用“finalizeDraftReply”获取或更新“conversation.advanceSalesReturn”的业务数据
	reply, updated := finalizeDraftReply(d)
	// 7. 返回“conversation.advanceSalesReturn”的业务处理结果
	return reply, updated, nil
}

func advanceStockCount(d Draft, text string) (*Reply, Draft) {
	// 1. 调用“initDraft”获取或更新“conversation.advanceStockCount”的业务数据
	initDraft(&d)
	// 2. 调用“applyDraftRemarkCommand”校验“conversation.advanceStockCount”的业务前置条件或分支条件
	if handled := applyDraftRemarkCommand(&d, text); handled {
		return stockCountProgressReply(d), d
	}
	// 3. 调用“applyLineAppendCommand”校验“conversation.advanceStockCount”的业务前置条件或分支条件
	if handled := applyLineAppendCommand(&d, text, parseCountLine); handled {
		return stockCountProgressReply(d), d
	}
	// 4. 调用“applyLineDeleteCommand”校验“conversation.advanceStockCount”的业务前置条件或分支条件
	if handled := applyLineDeleteCommand(&d, text); handled {
		return stockCountProgressReply(d), d
	}
	// 5. 调用“applyLineStringCommand”校验“conversation.advanceStockCount”的业务前置条件或分支条件
	if handled := applyLineStringCommand(&d, text, "product_name", []string{"改商品", "商品改成"}); handled {
		return stockCountProgressReply(d), d
	}
	// 6. 调用“applyLineIntCommand”校验“conversation.advanceStockCount”的业务前置条件或分支条件
	if handled := applyLineIntCommand(&d, text, "count_qty", []string{"改数量", "数量改成", "改实盘", "实盘改成"}); handled {
		return stockCountProgressReply(d), d
	}
	// 7. 调用“len”校验“conversation.advanceStockCount”的业务前置条件或分支条件
	if len(d.Lines) == 0 {
		line, ok := parseCountLine(text)
		if !ok {
			return &Reply{Type: "QUESTION", Text: "没解析到盘点内容。请按 `商品名 实盘数量` 输入，例如：`可乐 68`。"}, d
		}
		d.Lines = append(d.Lines, line)
		return confirmReply("盘点单", d), d
	}
	// 8. 调用“finalizeDraftReply”生成并返回“conversation.advanceStockCount”的业务处理结果
	return finalizeDraftReply(d)
}

func advanceStockAdjust(d Draft, text string) (*Reply, Draft) {
	// 1. 调用“initDraft”获取或更新“conversation.advanceStockAdjust”的业务数据
	initDraft(&d)
	// 2. 调用“applyDraftRemarkCommand”校验“conversation.advanceStockAdjust”的业务前置条件或分支条件
	if handled := applyDraftRemarkCommand(&d, text); handled {
		return stockAdjustProgressReply(d), d
	}
	// 3. 调用“applyLineAppendCommand”校验“conversation.advanceStockAdjust”的业务前置条件或分支条件
	if handled := applyLineAppendCommand(&d, text, parseAdjustLine); handled {
		return stockAdjustProgressReply(d), d
	}
	// 4. 调用“applyLineDeleteCommand”校验“conversation.advanceStockAdjust”的业务前置条件或分支条件
	if handled := applyLineDeleteCommand(&d, text); handled {
		return stockAdjustProgressReply(d), d
	}
	// 5. 调用“applyLineStringCommand”校验“conversation.advanceStockAdjust”的业务前置条件或分支条件
	if handled := applyLineStringCommand(&d, text, "product_name", []string{"改商品", "商品改成"}); handled {
		return stockAdjustProgressReply(d), d
	}
	// 6. 调用“applyLineIntCommand”校验“conversation.advanceStockAdjust”的业务前置条件或分支条件
	if handled := applyLineIntCommand(&d, text, "qty_delta", []string{"改数量", "数量改成", "改调整", "调整改成"}); handled {
		return stockAdjustProgressReply(d), d
	}
	// 7. 调用“applySlotCommand”校验“conversation.advanceStockAdjust”的业务前置条件或分支条件
	if handled := applySlotCommand(&d, text, "reason", []string{"改原因", "原因改成"}); handled {
		return stockAdjustProgressReply(d), d
	}
	// 8. 调用“len”校验“conversation.advanceStockAdjust”的业务前置条件或分支条件
	if len(d.Lines) == 0 {
		line, ok := parseAdjustLine(text)
		if !ok {
			return &Reply{Type: "QUESTION", Text: "没解析到调整内容。请按 `商品名 调整数` 输入，例如：`可乐 -5` 或 `可乐 8`。"}, d
		}
		d.Lines = append(d.Lines, line)
		return &Reply{Type: "QUESTION", Text: "调整原因是什么？例如：`报损`、`报溢`、`样品领用`。"}, d
	}
	// 9. 调用“strings.TrimSpace”校验“conversation.advanceStockAdjust”的业务前置条件或分支条件
	if _, ok := d.Slots["reason"]; !ok {
		reason := strings.TrimSpace(text)
		if reason == "" {
			return &Reply{Type: "QUESTION", Text: "调整原因是什么？例如：`报损`、`报溢`、`样品领用`。"}, d
		}
		d.Slots["reason"] = reason
		return confirmReply("调整单", d), d
	}
	// 10. 调用“finalizeDraftReply”生成并返回“conversation.advanceStockAdjust”的业务处理结果
	return finalizeDraftReply(d)
}

func purchaseInboundProgressReply(d Draft) *Reply {
	// 1. 调用“len”校验“conversation.purchaseInboundProgressReply”的业务前置条件或分支条件
	if len(d.Lines) == 0 {
		return &Reply{Type: "QUESTION", Text: "请先补一条商品行，格式：`商品名 数量 单价`。"}
	}
	// 2. 调用“stringSlot”校验“conversation.purchaseInboundProgressReply”的业务前置条件或分支条件
	if stringSlot(d.Slots, "supplier_name") == "" {
		return &Reply{Type: "QUESTION", Text: "供应商是谁？例如：`老王`。"}
	}
	// 3. 调用“confirmReply”生成并返回“conversation.purchaseInboundProgressReply”的业务处理结果
	return confirmReply("采购入库", d)
}

func salesOutboundProgressReply(d Draft) *Reply {
	// 1. 调用“len”校验“conversation.salesOutboundProgressReply”的业务前置条件或分支条件
	if len(d.Lines) == 0 {
		return &Reply{Type: "QUESTION", Text: "请先补一条商品行，格式：`商品名 数量 单价`。"}
	}
	// 2. 调用“stringSlot”校验“conversation.salesOutboundProgressReply”的业务前置条件或分支条件
	if stringSlot(d.Slots, "customer_name") == "" {
		return &Reply{Type: "QUESTION", Text: "客户是谁？例如：`张三商贸`。"}
	}
	// 3. 调用“confirmReply”生成并返回“conversation.salesOutboundProgressReply”的业务处理结果
	return confirmReply("销售出库", d)
}

func stockCountProgressReply(d Draft) *Reply {
	// 1. 调用“len”校验“conversation.stockCountProgressReply”的业务前置条件或分支条件
	if len(d.Lines) == 0 {
		return &Reply{Type: "QUESTION", Text: "请先补一条盘点行，格式：`商品名 实盘数量`。"}
	}
	// 2. 调用“confirmReply”生成并返回“conversation.stockCountProgressReply”的业务处理结果
	return confirmReply("盘点单", d)
}

func stockAdjustProgressReply(d Draft) *Reply {
	// 1. 调用“len”校验“conversation.stockAdjustProgressReply”的业务前置条件或分支条件
	if len(d.Lines) == 0 {
		return &Reply{Type: "QUESTION", Text: "请先补一条调整行，格式：`商品名 调整数`。"}
	}
	// 2. 调用“stringSlot”校验“conversation.stockAdjustProgressReply”的业务前置条件或分支条件
	if stringSlot(d.Slots, "reason") == "" {
		return &Reply{Type: "QUESTION", Text: "调整原因是什么？例如：`报损`。"}
	}
	// 3. 调用“confirmReply”生成并返回“conversation.stockAdjustProgressReply”的业务处理结果
	return confirmReply("调整单", d)
}

func purchaseReturnProgressReply(d Draft) *Reply {
	// 1. 调用“stringSlot”校验“conversation.purchaseReturnProgressReply”的业务前置条件或分支条件
	if stringSlot(d.Slots, "source_doc_no") == "" {
		return &Reply{Type: "QUESTION", Text: "要退哪张采购单？请输入原单号，例如：`PI-20260323-ABCD`。"}
	}
	// 2. 调用“len”校验“conversation.purchaseReturnProgressReply”的业务前置条件或分支条件
	if len(d.Lines) == 0 {
		return &Reply{Type: "INFO", Text: "这张采购单当前没有可退明细。"}
	}
	// 3. 调用“confirmReply”生成并返回“conversation.purchaseReturnProgressReply”的业务处理结果
	return confirmReply("采购退货", d)
}

func salesReturnProgressReply(d Draft) *Reply {
	// 1. 调用“stringSlot”校验“conversation.salesReturnProgressReply”的业务前置条件或分支条件
	if stringSlot(d.Slots, "source_doc_no") == "" {
		return &Reply{Type: "QUESTION", Text: "要退哪张销售单？请输入原单号，例如：`SO-20260323-ABCD`。"}
	}
	// 2. 调用“len”校验“conversation.salesReturnProgressReply”的业务前置条件或分支条件
	if len(d.Lines) == 0 {
		return &Reply{Type: "INFO", Text: "这张销售单当前没有可退明细。"}
	}
	// 3. 调用“confirmReply”生成并返回“conversation.salesReturnProgressReply”的业务处理结果
	return confirmReply("销售退货", d)
}

func (s *Service) syncDraftPricePermission(ctx context.Context, d *Draft) (string, error) {
	// 1. 在“conversation.syncDraftPricePermission”中校验业务分支条件
	if d == nil {
		return "", nil
	}
	// 2. 调用“s.querier”获取或更新“conversation.syncDraftPricePermission”的业务数据
	q, err := s.querier(ctx)
	// 3. 在“conversation.syncDraftPricePermission”中校验业务分支条件
	if err != nil {
		return "", nil
	}
	// 4. 调用“shared.ActorRoleFromContext”获取或更新“conversation.syncDraftPricePermission”的业务数据
	role := shared.ActorRoleFromContext(ctx)
	// 5. 在“conversation.syncDraftPricePermission”中校验业务分支条件
	if role == "" {
		return "", nil
	}
	// 6. 调用“initDraft”获取或更新“conversation.syncDraftPricePermission”的业务数据
	initDraft(d)

	// 7. 在“conversation.syncDraftPricePermission”中声明业务处理所需数据
	var (
		capability  string
		noteText    string
		missingText string
		priceColumn string
	)
	// 8. 在“conversation.syncDraftPricePermission”中按业务条件选择处理分支
	switch d.Intent {
	case "purchase_inbound.create":
		capability = shared.PermissionEditPurchasePrice
		noteText = "当前角色没有采购改价权限，草稿单价已按商品默认采购价回写。"
		missingText = "当前角色没有采购改价权限，未维护默认采购价的商品暂不展示单价，提交会按默认值处理。"
		priceColumn = "default_purchase_price_cents"
	case "sales_outbound.create":
		capability = shared.PermissionEditSalesPrice
		noteText = "当前角色没有销售改价权限，草稿单价已按商品默认售价回写。"
		missingText = "当前角色没有销售改价权限，未维护默认售价的商品暂不展示单价，提交会按默认值处理。"
		priceColumn = "default_sale_price_cents"
	default:
		return "", nil
	}

	// 9. 调用“shared.LoadAdminConsoleSettings”获取或更新“conversation.syncDraftPricePermission”的业务数据
	settings, err := shared.LoadAdminConsoleSettings(ctx, q)
	// 10. 在“conversation.syncDraftPricePermission”中校验业务分支条件
	if err != nil {
		return "", err
	}
	// 11. 调用“shared.HasAdminConsolePermission”校验“conversation.syncDraftPricePermission”的业务前置条件或分支条件
	if shared.HasAdminConsolePermission(settings, role, capability) {
		return "", nil
	}

	// 12. 在“conversation.syncDraftPricePermission”中计算并保存业务中间结果
	changed := false
	// 13. 在“conversation.syncDraftPricePermission”中计算并保存业务中间结果
	missingDefault := false
	// 14. 调用“strings.TrimSpace”遍历并处理“conversation.syncDraftPricePermission”的业务数据
	for _, line := range d.Lines {
		productName, _ := line["product_name"].(string)
		productName = strings.TrimSpace(productName)
		if productName == "" {
			continue
		}

		var targetPrice int64
		if err := q.QueryRow(ctx, fmt.Sprintf(`
			SELECT %s
			FROM products
			WHERE name = $1
		`, priceColumn), productName).Scan(&targetPrice); err != nil {
			if conversationNoRows(err) {
				if _, hasPrice := line["unit_price_cents"]; hasPrice {
					delete(line, "unit_price_cents")
					changed = true
				}
				missingDefault = true
				continue
			}
			return "", err
		}

		currentPrice, hasPrice := intValue(line["unit_price_cents"])
		if targetPrice <= 0 {
			if hasPrice {
				delete(line, "unit_price_cents")
				changed = true
			}
			missingDefault = true
			continue
		}
		if !hasPrice || currentPrice != targetPrice {
			line["unit_price_cents"] = targetPrice
			changed = true
		}
	}

	// 15. 在“conversation.syncDraftPricePermission”中校验业务分支条件
	if missingDefault {
		return missingText, nil
	}
	// 16. 在“conversation.syncDraftPricePermission”中校验业务分支条件
	if changed {
		return noteText, nil
	}
	// 17. 返回“conversation.syncDraftPricePermission”的业务处理结果
	return "", nil
}

func appendReplyNote(reply *Reply, note string) *Reply {
	// 1. 调用“strings.TrimSpace”校验“conversation.appendReplyNote”的业务前置条件或分支条件
	if reply == nil || strings.TrimSpace(note) == "" {
		return reply
	}
	// 2. 调用“strings.TrimSpace”获取或更新“conversation.appendReplyNote”的业务数据
	reply.Text = strings.TrimSpace(reply.Text + "\n" + note)
	// 3. 返回“conversation.appendReplyNote”的业务处理结果
	return reply
}

func finalizeDraftReply(d Draft) (*Reply, Draft) {
	// 1. 调用“strings.TrimSpace”获取或更新“conversation.finalizeDraftReply”的业务数据
	text := strings.TrimSpace(strings.ToLower(strings.ReplaceAll(draftText(d), "，", " ")))
	// 2. 在“conversation.finalizeDraftReply”中计算并保存业务中间结果
	_ = text
	// 3. 返回“conversation.finalizeDraftReply”的业务处理结果
	return &Reply{Type: "CONFIRM", Text: "信息已齐，回复“确认”提交，或继续输入补充说明。"}, d
}

func confirmReply(docLabel string, d Draft) *Reply {
	// 1. 返回“conversation.confirmReply”的业务处理结果
	return &Reply{
		Type: "CONFIRM",
		Text: docLabel + "信息已齐，回复“确认”提交，或继续输入补充说明。",
	}
}

func draftText(d Draft) string {
	// 1. 返回“conversation.draftText”的业务处理结果
	return d.Intent
}

func initDraft(d *Draft) {
	// 1. 在“conversation.initDraft”中校验业务分支条件
	if d.Slots == nil {
		d.Slots = map[string]any{}
	}
	// 2. 在“conversation.initDraft”中校验业务分支条件
	if d.Lines == nil {
		d.Lines = []map[string]any{}
	}
	// 3. 在“conversation.initDraft”中校验业务分支条件
	if d.Meta == nil {
		d.Meta = map[string]interface{}{}
	}
}

func parsePriceLine(text string) (map[string]any, bool) {
	// 1. 调用“strings.Fields”获取或更新“conversation.parsePriceLine”的业务数据
	parts := strings.Fields(strings.ReplaceAll(text, "，", " "))
	// 2. 调用“len”校验“conversation.parsePriceLine”的业务前置条件或分支条件
	if len(parts) < 2 {
		return nil, false
	}
	// 3. 调用“strings.TrimSpace”获取或更新“conversation.parsePriceLine”的业务数据
	productName := strings.TrimSpace(parts[0])
	// 4. 调用“parseSignedInt64”获取或更新“conversation.parsePriceLine”的业务数据
	qty, ok := parseSignedInt64(parts[1])
	// 5. 在“conversation.parsePriceLine”中校验业务分支条件
	if !ok || qty <= 0 {
		return nil, false
	}
	// 6. 在“conversation.parsePriceLine”中声明业务处理所需数据
	var unitPriceCents int64
	// 7. 调用“len”校验“conversation.parsePriceLine”的业务前置条件或分支条件
	if len(parts) >= 3 {
		if cents, ok := parseMoneyToCents(parts[2]); ok {
			unitPriceCents = cents
		}
	}
	// 8. 返回“conversation.parsePriceLine”的业务处理结果
	return map[string]any{
		"product_name":     productName,
		"qty":              qty,
		"unit_price_cents": unitPriceCents,
	}, true
}

func parseCountLine(text string) (map[string]any, bool) {
	// 1. 调用“strings.Fields”获取或更新“conversation.parseCountLine”的业务数据
	parts := strings.Fields(strings.ReplaceAll(text, "，", " "))
	// 2. 调用“len”校验“conversation.parseCountLine”的业务前置条件或分支条件
	if len(parts) < 2 {
		return nil, false
	}
	// 3. 调用“strings.TrimSpace”获取或更新“conversation.parseCountLine”的业务数据
	productName := strings.TrimSpace(parts[0])
	// 4. 调用“parseSignedInt64”获取或更新“conversation.parseCountLine”的业务数据
	countQty, ok := parseSignedInt64(parts[1])
	// 5. 在“conversation.parseCountLine”中校验业务分支条件
	if !ok || countQty < 0 {
		return nil, false
	}
	// 6. 返回“conversation.parseCountLine”的业务处理结果
	return map[string]any{
		"product_name": productName,
		"count_qty":    countQty,
	}, true
}

func parseAdjustLine(text string) (map[string]any, bool) {
	// 1. 调用“strings.Fields”获取或更新“conversation.parseAdjustLine”的业务数据
	parts := strings.Fields(strings.ReplaceAll(text, "，", " "))
	// 2. 调用“len”校验“conversation.parseAdjustLine”的业务前置条件或分支条件
	if len(parts) < 2 {
		return nil, false
	}
	// 3. 调用“strings.TrimSpace”获取或更新“conversation.parseAdjustLine”的业务数据
	productName := strings.TrimSpace(parts[0])
	// 4. 调用“parseSignedInt64”获取或更新“conversation.parseAdjustLine”的业务数据
	qtyDelta, ok := parseSignedInt64(parts[1])
	// 5. 在“conversation.parseAdjustLine”中校验业务分支条件
	if !ok || qtyDelta == 0 {
		return nil, false
	}
	// 6. 返回“conversation.parseAdjustLine”的业务处理结果
	return map[string]any{
		"product_name": productName,
		"qty_delta":    qtyDelta,
	}, true
}

func extractDocNo(text string, prefix string) string {
	// 1. 调用“strings.Fields”遍历并处理“conversation.extractDocNo”的业务数据
	for _, token := range strings.Fields(strings.ToUpper(strings.ReplaceAll(text, "，", " "))) {
		token = strings.TrimSpace(strings.Trim(token, "。,."))
		if strings.HasPrefix(token, prefix) {
			return token
		}
	}
	// 2. 调用“strings.ToUpper”获取或更新“conversation.extractDocNo”的业务数据
	upper := strings.ToUpper(strings.TrimSpace(text))
	// 3. 调用“strings.HasPrefix”校验“conversation.extractDocNo”的业务前置条件或分支条件
	if strings.HasPrefix(upper, prefix) {
		return upper
	}
	// 4. 返回“conversation.extractDocNo”的业务处理结果
	return ""
}

func applyReturnQuantityCommand(d *Draft, text string) bool {
	// 1. 调用“len”校验“conversation.applyReturnQuantityCommand”的业务前置条件或分支条件
	if len(d.Lines) == 0 {
		return false
	}
	// 2. 调用“strings.TrimSpace”获取或更新“conversation.applyReturnQuantityCommand”的业务数据
	trimmed := strings.TrimSpace(strings.ReplaceAll(text, "：", " "))
	// 3. 调用“strings.EqualFold”校验“conversation.applyReturnQuantityCommand”的业务前置条件或分支条件
	if strings.EqualFold(trimmed, "全部") {
		for _, line := range d.Lines {
			line["qty"] = line["max_qty"]
		}
		return true
	}
	// 4. 调用“extractPrefixedValue”校验“conversation.applyReturnQuantityCommand”的业务前置条件或分支条件
	if value, ok := extractPrefixedValue(trimmed, []string{"改数量", "数量改成"}); ok && len(d.Lines) == 1 {
		qty, valid := parseSignedInt64(value)
		if !valid {
			return false
		}
		maxQty, _ := intValue(d.Lines[0]["max_qty"])
		if qty < 0 || qty > maxQty {
			return false
		}
		d.Lines[0]["qty"] = qty
		return true
	}
	// 5. 调用“strings.Fields”获取或更新“conversation.applyReturnQuantityCommand”的业务数据
	parts := strings.Fields(trimmed)
	// 6. 调用“len”校验“conversation.applyReturnQuantityCommand”的业务前置条件或分支条件
	if len(parts) < 2 {
		return false
	}
	// 7. 调用“parseSignedInt64”获取或更新“conversation.applyReturnQuantityCommand”的业务数据
	qty, valid := parseSignedInt64(parts[len(parts)-1])
	// 8. 在“conversation.applyReturnQuantityCommand”中校验业务分支条件
	if !valid {
		return false
	}
	// 9. 调用“strings.TrimSpace”获取或更新“conversation.applyReturnQuantityCommand”的业务数据
	name := strings.TrimSpace(strings.Join(parts[:len(parts)-1], " "))
	// 10. 在“conversation.applyReturnQuantityCommand”中校验业务分支条件
	if name == "" {
		return false
	}
	// 11. 调用“strings.EqualFold”遍历并处理“conversation.applyReturnQuantityCommand”的业务数据
	for _, line := range d.Lines {
		productName, _ := line["product_name"].(string)
		if strings.EqualFold(productName, name) || strings.Contains(productName, name) || strings.Contains(name, productName) {
			maxQty, _ := intValue(line["max_qty"])
			if qty < 0 || qty > maxQty {
				return false
			}
			line["qty"] = qty
			return true
		}
	}
	// 12. 返回“conversation.applyReturnQuantityCommand”的业务处理结果
	return false
}

func (s *Service) tryLoadReturnSource(ctx context.Context, d *Draft, text, kind string) (bool, error) {
	// 1. 调用“extractReturnSourceDocNo”获取或更新“conversation.tryLoadReturnSource”的业务数据
	docNo := extractReturnSourceDocNo(text, kind)
	// 2. 在“conversation.tryLoadReturnSource”中校验业务分支条件
	if docNo == "" {
		return false, nil
	}
	// 3. 调用“s.loadPurchaseReturnSource”获取或更新“conversation.tryLoadReturnSource”的业务数据
	switch kind {
	case "purchase":
		lines, sourceNo, err := s.loadPurchaseReturnSource(ctx, docNo)
		if err != nil {
			return true, err
		}
		d.Slots["source_doc_no"] = sourceNo
		d.Lines = lines
		return true, nil
	case "sales":
		lines, sourceNo, err := s.loadSalesReturnSource(ctx, docNo)
		if err != nil {
			return true, err
		}
		d.Slots["source_doc_no"] = sourceNo
		d.Lines = lines
		return true, nil
	default:
		return false, nil
	}
}

func extractReturnSourceDocNo(text, kind string) string {
	// 1. 调用“strings.TrimSpace”获取或更新“conversation.extractReturnSourceDocNo”的业务数据
	trimmed := strings.TrimSpace(text)
	// 2. 调用“extractPrefixedValue”获取或更新“conversation.extractReturnSourceDocNo”的业务数据
	switch kind {
	case "purchase":
		if value, ok := extractPrefixedValue(trimmed, []string{"改原单", "原单改成"}); ok {
			return extractDocNo(value, "PI-")
		}
		return extractDocNo(trimmed, "PI-")
	case "sales":
		if value, ok := extractPrefixedValue(trimmed, []string{"改原单", "原单改成"}); ok {
			return extractDocNo(value, "SO-")
		}
		return extractDocNo(trimmed, "SO-")
	default:
		return ""
	}
}

func (s *Service) loadPurchaseReturnSource(ctx context.Context, docNo string) ([]map[string]any, string, error) {
	// 1. 调用“s.querier”获取或更新“conversation.loadPurchaseReturnSource”的业务数据
	q, err := s.querier(ctx)
	// 2. 在“conversation.loadPurchaseReturnSource”中校验业务分支条件
	if err != nil {
		return nil, "", err
	}
	// 3. 调用“s.findPurchaseInboundByNo”获取或更新“conversation.loadPurchaseReturnSource”的业务数据
	source, err := s.findPurchaseInboundByNo(ctx, docNo)
	// 4. 在“conversation.loadPurchaseReturnSource”中校验业务分支条件
	if err != nil {
		return nil, "", err
	}
	// 5. 调用“errors.New”校验“conversation.loadPurchaseReturnSource”的业务前置条件或分支条件
	if source.Status != shared.DocStatusCompleted {
		return nil, "", errors.New("SOURCE_DOC_STATUS_INVALID")
	}
	// 6. 调用“s.remainingReturnQty”获取或更新“conversation.loadPurchaseReturnSource”的业务数据
	remaining, err := s.remainingReturnQty(ctx, "purchase", source.ID)
	// 7. 在“conversation.loadPurchaseReturnSource”中校验业务分支条件
	if err != nil {
		return nil, "", err
	}
	// 8. 调用“q.Query”获取或更新“conversation.loadPurchaseReturnSource”的业务数据
	rows, err := q.Query(ctx, `
		SELECT id, product_name, qty, unit_price_cents
		FROM purchase_inbound_lines
		WHERE purchase_inbound_id = $1
		ORDER BY created_at ASC, id ASC
	`, source.ID)
	// 9. 在“conversation.loadPurchaseReturnSource”中校验业务分支条件
	if err != nil {
		return nil, "", err
	}
	// 10. 调用“rows.Close”获取或更新“conversation.loadPurchaseReturnSource”的业务数据
	defer rows.Close()

	// 11. 调用“make”获取或更新“conversation.loadPurchaseReturnSource”的业务数据
	result := make([]map[string]any, 0)
	// 12. 调用“rows.Next”遍历并处理“conversation.loadPurchaseReturnSource”的业务数据
	for rows.Next() {
		var line struct {
			ID             string
			ProductName    string
			Qty            int64
			UnitPriceCents int64
		}
		if err := rows.Scan(&line.ID, &line.ProductName, &line.Qty, &line.UnitPriceCents); err != nil {
			return nil, "", err
		}
		qty := line.Qty - remaining[line.ID]
		if qty <= 0 {
			continue
		}
		result = append(result, map[string]any{
			"source_line_id":   line.ID,
			"product_name":     line.ProductName,
			"qty":              qty,
			"max_qty":          qty,
			"unit_price_cents": line.UnitPriceCents,
		})
	}
	// 13. 调用“rows.Err”校验“conversation.loadPurchaseReturnSource”的业务前置条件或分支条件
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	// 14. 调用“len”校验“conversation.loadPurchaseReturnSource”的业务前置条件或分支条件
	if len(result) == 0 {
		return nil, "", errors.New("NOTHING_TO_RETURN")
	}
	// 15. 返回“conversation.loadPurchaseReturnSource”的业务处理结果
	return result, source.No, nil
}

func (s *Service) loadSalesReturnSource(ctx context.Context, docNo string) ([]map[string]any, string, error) {
	// 1. 调用“s.querier”获取或更新“conversation.loadSalesReturnSource”的业务数据
	q, err := s.querier(ctx)
	// 2. 在“conversation.loadSalesReturnSource”中校验业务分支条件
	if err != nil {
		return nil, "", err
	}
	// 3. 调用“s.findSalesOutboundByNo”获取或更新“conversation.loadSalesReturnSource”的业务数据
	source, err := s.findSalesOutboundByNo(ctx, docNo)
	// 4. 在“conversation.loadSalesReturnSource”中校验业务分支条件
	if err != nil {
		return nil, "", err
	}
	// 5. 调用“errors.New”校验“conversation.loadSalesReturnSource”的业务前置条件或分支条件
	if source.Status != shared.DocStatusCompleted {
		return nil, "", errors.New("SOURCE_DOC_STATUS_INVALID")
	}
	// 6. 调用“s.remainingReturnQty”获取或更新“conversation.loadSalesReturnSource”的业务数据
	remaining, err := s.remainingReturnQty(ctx, "sales", source.ID)
	// 7. 在“conversation.loadSalesReturnSource”中校验业务分支条件
	if err != nil {
		return nil, "", err
	}
	// 8. 调用“q.Query”获取或更新“conversation.loadSalesReturnSource”的业务数据
	rows, err := q.Query(ctx, `
		SELECT id, product_name, qty, unit_price_cents
		FROM sales_outbound_lines
		WHERE sales_outbound_id = $1
		ORDER BY created_at ASC, id ASC
	`, source.ID)
	// 9. 在“conversation.loadSalesReturnSource”中校验业务分支条件
	if err != nil {
		return nil, "", err
	}
	// 10. 调用“rows.Close”获取或更新“conversation.loadSalesReturnSource”的业务数据
	defer rows.Close()

	// 11. 调用“make”获取或更新“conversation.loadSalesReturnSource”的业务数据
	result := make([]map[string]any, 0)
	// 12. 调用“rows.Next”遍历并处理“conversation.loadSalesReturnSource”的业务数据
	for rows.Next() {
		var line struct {
			ID             string
			ProductName    string
			Qty            int64
			UnitPriceCents int64
		}
		if err := rows.Scan(&line.ID, &line.ProductName, &line.Qty, &line.UnitPriceCents); err != nil {
			return nil, "", err
		}
		qty := line.Qty - remaining[line.ID]
		if qty <= 0 {
			continue
		}
		result = append(result, map[string]any{
			"source_line_id":   line.ID,
			"product_name":     line.ProductName,
			"qty":              qty,
			"max_qty":          qty,
			"unit_price_cents": line.UnitPriceCents,
		})
	}
	// 13. 调用“rows.Err”校验“conversation.loadSalesReturnSource”的业务前置条件或分支条件
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	// 14. 调用“len”校验“conversation.loadSalesReturnSource”的业务前置条件或分支条件
	if len(result) == 0 {
		return nil, "", errors.New("NOTHING_TO_RETURN")
	}
	// 15. 返回“conversation.loadSalesReturnSource”的业务处理结果
	return result, source.No, nil
}

func (s *Service) remainingReturnQty(ctx context.Context, kind, sourceDocID string) (map[string]int64, error) {
	// 1. 调用“s.querier”获取或更新“conversation.remainingReturnQty”的业务数据
	q, err := s.querier(ctx)
	// 2. 在“conversation.remainingReturnQty”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 在“conversation.remainingReturnQty”中声明业务处理所需数据
	type row struct {
		SourceLineID string
		Qty          int64
	}
	// 4. 在“conversation.remainingReturnQty”中声明业务处理所需数据
	var rows []row
	// 5. 在“conversation.remainingReturnQty”中声明业务处理所需数据
	var query string
	// 6. 在“conversation.remainingReturnQty”中按业务条件选择处理分支
	switch kind {
	case "purchase":
		query = `
			SELECT prl.source_line_id, COALESCE(SUM(prl.qty), 0) AS qty
			FROM purchase_return_lines prl
			JOIN purchase_returns pr ON pr.id = prl.purchase_return_id
			WHERE pr.source_doc_id = $1 AND pr.status <> $2
			GROUP BY prl.source_line_id
		`
	case "sales":
		query = `
			SELECT srl.source_line_id, COALESCE(SUM(srl.qty), 0) AS qty
			FROM sales_return_lines srl
			JOIN sales_returns sr ON sr.id = srl.sales_return_id
			WHERE sr.source_doc_id = $1 AND sr.status <> $2
			GROUP BY srl.source_line_id
		`
	default:
		return map[string]int64{}, nil
	}
	// 7. 调用“q.Query”获取或更新“conversation.remainingReturnQty”的业务数据
	resultRows, err := q.Query(ctx, query, sourceDocID, shared.DocStatusCanceled)
	// 8. 在“conversation.remainingReturnQty”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 9. 调用“resultRows.Close”获取或更新“conversation.remainingReturnQty”的业务数据
	defer resultRows.Close()
	// 10. 调用“resultRows.Next”遍历并处理“conversation.remainingReturnQty”的业务数据
	for resultRows.Next() {
		var item row
		if err := resultRows.Scan(&item.SourceLineID, &item.Qty); err != nil {
			return nil, err
		}
		rows = append(rows, item)
	}
	// 11. 调用“resultRows.Err”校验“conversation.remainingReturnQty”的业务前置条件或分支条件
	if err := resultRows.Err(); err != nil {
		return nil, err
	}
	// 12. 在“conversation.remainingReturnQty”中计算并保存业务中间结果
	result := map[string]int64{}
	// 13. 在“conversation.remainingReturnQty”中遍历业务数据并逐项处理
	for _, item := range rows {
		result[item.SourceLineID] = item.Qty
	}
	// 14. 返回“conversation.remainingReturnQty”的业务处理结果
	return result, nil
}

func applyDraftRemarkCommand(d *Draft, text string) bool {
	// 1. 调用“extractPrefixedValue”获取或更新“conversation.applyDraftRemarkCommand”的业务数据
	value, ok := extractPrefixedValue(text, []string{"加备注", "改备注", "备注"})
	// 2. 在“conversation.applyDraftRemarkCommand”中校验业务分支条件
	if !ok {
		return false
	}
	// 3. 调用“strings.TrimSpace”校验“conversation.applyDraftRemarkCommand”的业务前置条件或分支条件
	if strings.TrimSpace(value) == "" {
		delete(d.Slots, "remark")
		return true
	}
	// 4. 调用“strings.TrimSpace”获取或更新“conversation.applyDraftRemarkCommand”的业务数据
	d.Slots["remark"] = strings.TrimSpace(value)
	// 5. 返回“conversation.applyDraftRemarkCommand”的业务处理结果
	return true
}

func applySlotCommand(d *Draft, text, slotKey string, prefixes []string) bool {
	// 1. 调用“extractPrefixedValue”获取或更新“conversation.applySlotCommand”的业务数据
	value, ok := extractPrefixedValue(text, prefixes)
	// 2. 在“conversation.applySlotCommand”中校验业务分支条件
	if !ok {
		return false
	}
	// 3. 调用“strings.TrimSpace”校验“conversation.applySlotCommand”的业务前置条件或分支条件
	if strings.TrimSpace(value) == "" {
		delete(d.Slots, slotKey)
		return true
	}
	// 4. 调用“strings.TrimSpace”获取或更新“conversation.applySlotCommand”的业务数据
	d.Slots[slotKey] = strings.TrimSpace(value)
	// 5. 返回“conversation.applySlotCommand”的业务处理结果
	return true
}

func applyLineStringCommand(d *Draft, text, field string, prefixes []string) bool {
	// 1. 调用“extractPrefixedValue”获取或更新“conversation.applyLineStringCommand”的业务数据
	value, ok := extractPrefixedValue(text, prefixes)
	// 2. 调用“len”校验“conversation.applyLineStringCommand”的业务前置条件或分支条件
	if !ok || len(d.Lines) == 0 {
		return false
	}
	// 3. 调用“len”获取或更新“conversation.applyLineStringCommand”的业务数据
	d.Lines[len(d.Lines)-1][field] = strings.TrimSpace(value)
	// 4. 返回“conversation.applyLineStringCommand”的业务处理结果
	return true
}

func applyLineIntCommand(d *Draft, text, field string, prefixes []string) bool {
	// 1. 调用“extractPrefixedValue”获取或更新“conversation.applyLineIntCommand”的业务数据
	value, ok := extractPrefixedValue(text, prefixes)
	// 2. 调用“len”校验“conversation.applyLineIntCommand”的业务前置条件或分支条件
	if !ok || len(d.Lines) == 0 {
		return false
	}
	// 3. 调用“parseSignedInt64”获取或更新“conversation.applyLineIntCommand”的业务数据
	n, valid := parseSignedInt64(value)
	// 4. 在“conversation.applyLineIntCommand”中校验业务分支条件
	if !valid {
		return false
	}
	// 5. 调用“len”获取或更新“conversation.applyLineIntCommand”的业务数据
	d.Lines[len(d.Lines)-1][field] = n
	// 6. 返回“conversation.applyLineIntCommand”的业务处理结果
	return true
}

func applyLineMoneyCommand(d *Draft, text, field string, prefixes []string) bool {
	// 1. 调用“extractPrefixedValue”获取或更新“conversation.applyLineMoneyCommand”的业务数据
	value, ok := extractPrefixedValue(text, prefixes)
	// 2. 调用“len”校验“conversation.applyLineMoneyCommand”的业务前置条件或分支条件
	if !ok || len(d.Lines) == 0 {
		return false
	}
	// 3. 调用“parseMoneyToCents”获取或更新“conversation.applyLineMoneyCommand”的业务数据
	cents, valid := parseMoneyToCents(value)
	// 4. 在“conversation.applyLineMoneyCommand”中校验业务分支条件
	if !valid {
		return false
	}
	// 5. 调用“len”获取或更新“conversation.applyLineMoneyCommand”的业务数据
	d.Lines[len(d.Lines)-1][field] = cents
	// 6. 返回“conversation.applyLineMoneyCommand”的业务处理结果
	return true
}

func applyLineDeleteCommand(d *Draft, text string) bool {
	// 1. 调用“len”校验“conversation.applyLineDeleteCommand”的业务前置条件或分支条件
	if len(d.Lines) == 0 {
		return false
	}
	// 2. 调用“strings.TrimSpace”获取或更新“conversation.applyLineDeleteCommand”的业务数据
	switch strings.TrimSpace(text) {
	case "删除一行", "删掉一行", "删除商品", "删掉商品":
		d.Lines = d.Lines[:len(d.Lines)-1]
		return true
	default:
		return false
	}
}

func applyLineAppendCommand(d *Draft, text string, parser func(string) (map[string]any, bool)) bool {
	// 1. 调用“extractPrefixedValue”获取或更新“conversation.applyLineAppendCommand”的业务数据
	rest, ok := extractPrefixedValue(text, []string{"再来一行", "新增", "加一行"})
	// 2. 在“conversation.applyLineAppendCommand”中校验业务分支条件
	if !ok {
		return false
	}
	// 3. 调用“parser”获取或更新“conversation.applyLineAppendCommand”的业务数据
	line, valid := parser(rest)
	// 4. 在“conversation.applyLineAppendCommand”中校验业务分支条件
	if !valid {
		return false
	}
	// 5. 调用“append”获取或更新“conversation.applyLineAppendCommand”的业务数据
	d.Lines = append(d.Lines, line)
	// 6. 返回“conversation.applyLineAppendCommand”的业务处理结果
	return true
}

func extractPrefixedValue(text string, prefixes []string) (string, bool) {
	// 1. 调用“strings.TrimSpace”获取或更新“conversation.extractPrefixedValue”的业务数据
	trimmed := strings.TrimSpace(strings.ReplaceAll(text, "：", " "))
	// 2. 调用“strings.HasPrefix”遍历并处理“conversation.extractPrefixedValue”的业务数据
	for _, prefix := range prefixes {
		if strings.HasPrefix(trimmed, prefix+" ") {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, prefix+" ")), true
		}
		if strings.HasPrefix(trimmed, prefix) && len(trimmed) > len(prefix) {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, prefix)), true
		}
	}
	// 3. 返回“conversation.extractPrefixedValue”的业务处理结果
	return "", false
}

func (s *Service) advanceStockQuery(ctx context.Context, d Draft, text string) (*Reply, Draft, error) {
	// 1. 调用“initDraft”获取或更新“conversation.advanceStockQuery”的业务数据
	initDraft(&d)
	// 2. 调用“extractStockKeyword”获取或更新“conversation.advanceStockQuery”的业务数据
	keyword := extractStockKeyword(text)
	// 3. 在“conversation.advanceStockQuery”中校验业务分支条件
	if keyword != "" {
		d.Slots["keyword"] = keyword
	}
	// 4. 调用“s.queryStock”获取或更新“conversation.advanceStockQuery”的业务数据
	items, err := s.queryStock(ctx, keyword)
	// 5. 在“conversation.advanceStockQuery”中校验业务分支条件
	if err != nil {
		return nil, d, err
	}
	// 6. 在“conversation.advanceStockQuery”中计算并保存业务中间结果
	d.Meta["query_type"] = "stock"
	// 7. 调用“len”获取或更新“conversation.advanceStockQuery”的业务数据
	d.Meta["result_count"] = len(items)
	// 8. 调用“len”校验“conversation.advanceStockQuery”的业务前置条件或分支条件
	if len(items) == 0 {
		if keyword == "" {
			return &Reply{Type: "INFO", Text: "当前还没有库存记录。"}, d, nil
		}
		return &Reply{Type: "INFO", Text: fmt.Sprintf("没有找到和“%s”相关的库存记录。", keyword)}, d, nil
	}
	// 9. 调用“formatStockQueryReply”生成并返回“conversation.advanceStockQuery”的业务处理结果
	return &Reply{Type: "INFO", Text: formatStockQueryReply(keyword, items)}, d, nil
}

func (s *Service) advanceDocumentQuery(ctx context.Context, d Draft, text string) (*Reply, Draft, error) {
	// 1. 调用“initDraft”获取或更新“conversation.advanceDocumentQuery”的业务数据
	initDraft(&d)
	// 2. 调用“parseDocumentQuery”获取或更新“conversation.advanceDocumentQuery”的业务数据
	scope, status := parseDocumentQuery(text)
	// 3. 在“conversation.advanceDocumentQuery”中校验业务分支条件
	if scope != "" {
		d.Slots["scope"] = scope
	}
	// 4. 在“conversation.advanceDocumentQuery”中校验业务分支条件
	if status != "" {
		d.Slots["status"] = status
	}
	// 5. 调用“s.queryDocuments”获取或更新“conversation.advanceDocumentQuery”的业务数据
	items, err := s.queryDocuments(ctx, scope, status, 5)
	// 6. 在“conversation.advanceDocumentQuery”中校验业务分支条件
	if err != nil {
		return nil, d, err
	}
	// 7. 在“conversation.advanceDocumentQuery”中计算并保存业务中间结果
	d.Meta["query_type"] = "document"
	// 8. 调用“len”获取或更新“conversation.advanceDocumentQuery”的业务数据
	d.Meta["result_count"] = len(items)
	// 9. 调用“len”校验“conversation.advanceDocumentQuery”的业务前置条件或分支条件
	if len(items) == 0 {
		return &Reply{Type: "INFO", Text: "当前没有符合条件的单据。"}, d, nil
	}
	// 10. 调用“formatDocumentQueryReply”生成并返回“conversation.advanceDocumentQuery”的业务处理结果
	return &Reply{Type: "INFO", Text: formatDocumentQueryReply(scope, status, items)}, d, nil
}

func (s *Service) advanceMasterDataCreate(ctx context.Context, d Draft, text string) (*Reply, Draft, error) {
	// 1. 调用“initDraft”获取或更新“conversation.advanceMasterDataCreate”的业务数据
	initDraft(&d)
	// 2. 调用“parseMasterDataCreate”获取或更新“conversation.advanceMasterDataCreate”的业务数据
	kind, name := parseMasterDataCreate(text)
	// 3. 在“conversation.advanceMasterDataCreate”中校验业务分支条件
	if kind == "" || name == "" {
		return &Reply{Type: "QUESTION", Text: "请输入 `商品 名称`、`客户 名称` 或 `供应商 名称`。例如：`商品 燕麦奶`。"}, d, nil
	}
	// 4. 调用“s.ensureMasterData”获取或更新“conversation.advanceMasterDataCreate”的业务数据
	resultText, err := s.ensureMasterData(ctx, kind, name)
	// 5. 在“conversation.advanceMasterDataCreate”中校验业务分支条件
	if err != nil {
		return nil, d, err
	}
	// 6. 在“conversation.advanceMasterDataCreate”中计算并保存业务中间结果
	d.Slots["kind"] = kind
	// 7. 在“conversation.advanceMasterDataCreate”中计算并保存业务中间结果
	d.Slots["name"] = name
	// 8. 在“conversation.advanceMasterDataCreate”中计算并保存业务中间结果
	d.Meta["created"] = true
	// 9. 返回“conversation.advanceMasterDataCreate”的业务处理结果
	return &Reply{Type: "INFO", Text: resultText}, d, nil
}

type stockQueryItem struct {
	ProductID   string
	ProductName string
	OnHandQty   int64
}

func (s *Service) queryStock(ctx context.Context, keyword string) ([]stockQueryItem, error) {
	// 1. 调用“s.querier”获取或更新“conversation.queryStock”的业务数据
	q, err := s.querier(ctx)
	// 2. 在“conversation.queryStock”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 在“conversation.queryStock”中计算并保存业务中间结果
	query := `
		SELECT p.id AS product_id,
		       p.name AS product_name,
		       COALESCE(SUM(sm.qty_delta), 0) AS on_hand_qty
		FROM products p
		LEFT JOIN stock_movements sm ON sm.product_id = p.id
	`
	// 4. 调用“make”获取或更新“conversation.queryStock”的业务数据
	args := make([]any, 0, 4)
	// 5. 调用“strings.TrimSpace”校验“conversation.queryStock”的业务前置条件或分支条件
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		pattern := "%" + keyword + "%"
		args = append(args, pattern, pattern, pattern)
		query += `
			WHERE p.name LIKE $1 OR p.sku_code LIKE $2 OR p.barcode LIKE $3
		`
	}
	// 6. 调用“append”获取或更新“conversation.queryStock”的业务数据
	args = append(args, 5)
	// 7. 调用“fmt.Sprintf”获取或更新“conversation.queryStock”的业务数据
	query += fmt.Sprintf(`
		GROUP BY p.id, p.name
		ORDER BY on_hand_qty DESC, p.updated_at DESC
		LIMIT $%d
	`, len(args))

	// 8. 调用“q.Query”获取或更新“conversation.queryStock”的业务数据
	rows, err := q.Query(ctx, query, args...)
	// 9. 在“conversation.queryStock”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 10. 调用“rows.Close”获取或更新“conversation.queryStock”的业务数据
	defer rows.Close()

	// 11. 调用“make”获取或更新“conversation.queryStock”的业务数据
	items := make([]stockQueryItem, 0)
	// 12. 调用“rows.Next”遍历并处理“conversation.queryStock”的业务数据
	for rows.Next() {
		var item stockQueryItem
		if err := rows.Scan(&item.ProductID, &item.ProductName, &item.OnHandQty); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	// 13. 调用“rows.Err”生成并返回“conversation.queryStock”的业务处理结果
	return items, rows.Err()
}

type documentQueryItem struct {
	DocType          string
	DocID            string
	DocNo            string
	Status           string
	CounterpartyName string
	OccurredAt       time.Time
}

func (s *Service) queryDocuments(ctx context.Context, scope, status string, limit int) ([]documentQueryItem, error) {
	// 1. 调用“s.querier”获取或更新“conversation.queryDocuments”的业务数据
	q, err := s.querier(ctx)
	// 2. 在“conversation.queryDocuments”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 调用“q.Query”获取或更新“conversation.queryDocuments”的业务数据
	rows, err := q.Query(ctx, `
		SELECT *
		FROM (
			SELECT 'purchase_inbound' AS doc_type, id AS doc_id, no AS doc_no, status, supplier_name AS counterparty_name, occurred_at
			FROM purchase_inbounds
			UNION ALL
			SELECT 'purchase_return' AS doc_type, id AS doc_id, no AS doc_no, status, supplier_name AS counterparty_name, occurred_at
			FROM purchase_returns
			UNION ALL
			SELECT 'sales_outbound' AS doc_type, id AS doc_id, no AS doc_no, status, customer_name AS counterparty_name, occurred_at
			FROM sales_outbounds
			UNION ALL
			SELECT 'sales_return' AS doc_type, id AS doc_id, no AS doc_no, status, customer_name AS counterparty_name, occurred_at
			FROM sales_returns
			UNION ALL
			SELECT 'stock_count' AS doc_type, id AS doc_id, no AS doc_no, status, warehouse_name AS counterparty_name, occurred_at
			FROM stock_counts
			UNION ALL
			SELECT 'stock_adjust' AS doc_type, id AS doc_id, no AS doc_no, status, reason AS counterparty_name, occurred_at
			FROM stock_adjusts
		) docs
		ORDER BY occurred_at DESC
		LIMIT $1
	`, 30)
	// 4. 在“conversation.queryDocuments”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 5. 调用“rows.Close”获取或更新“conversation.queryDocuments”的业务数据
	defer rows.Close()

	// 6. 调用“make”获取或更新“conversation.queryDocuments”的业务数据
	items := make([]documentQueryItem, 0)
	// 7. 调用“rows.Next”遍历并处理“conversation.queryDocuments”的业务数据
	for rows.Next() {
		var item documentQueryItem
		if err := rows.Scan(&item.DocType, &item.DocID, &item.DocNo, &item.Status, &item.CounterpartyName, &item.OccurredAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	// 8. 调用“rows.Err”校验“conversation.queryDocuments”的业务前置条件或分支条件
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 9. 调用“make”获取或更新“conversation.queryDocuments”的业务数据
	filtered := make([]documentQueryItem, 0, limit)
	// 10. 调用“matchDocumentScope”遍历并处理“conversation.queryDocuments”的业务数据
	for _, item := range items {
		if status != "" && item.Status != status {
			continue
		}
		if !matchDocumentScope(item.DocType, scope) {
			continue
		}
		filtered = append(filtered, item)
		if len(filtered) >= limit {
			break
		}
	}
	// 11. 返回“conversation.queryDocuments”的业务处理结果
	return filtered, nil
}

func (s *Service) ensureMasterData(ctx context.Context, kind, name string) (string, error) {
	// 1. 调用“errors.New”校验“conversation.ensureMasterData”的业务前置条件或分支条件
	if s.txManager == nil {
		return "", errors.New("nil db")
	}
	// 2. 调用“strings.TrimSpace”获取或更新“conversation.ensureMasterData”的业务数据
	name = strings.TrimSpace(name)
	// 3. 调用“errors.New”校验“conversation.ensureMasterData”的业务前置条件或分支条件
	if name == "" {
		return "", errors.New("NAME_REQUIRED")
	}
	// 4. 在“conversation.ensureMasterData”中声明业务处理所需数据
	var text string
	// 5. 调用“s.txManager.Exec”获取或更新“conversation.ensureMasterData”的业务数据
	err := s.txManager.Exec(ctx, func(txCtx context.Context, tx repositories.Tx) error {
		q := shared.NewTxQuerier(tx)
		switch kind {
		case "product":
			existed, err := shared.GetOrCreateProduct(txCtx, q, name)
			if err != nil {
				return err
			}
			if existed.CreatedAt.IsZero() {
				text = "商品已存在"
				return nil
			}
			text = fmt.Sprintf("已准备商品档案：%s。", existed.Name)
		case "customer":
			existed, err := shared.GetOrCreateCustomer(txCtx, q, name)
			if err != nil {
				return err
			}
			text = fmt.Sprintf("已准备客户档案：%s。", existed.Name)
		case "supplier":
			existed, err := shared.GetOrCreateSupplier(txCtx, q, name)
			if err != nil {
				return err
			}
			text = fmt.Sprintf("已准备供应商档案：%s。", existed.Name)
		default:
			return errors.New("INVALID_MASTERDATA_KIND")
		}
		return nil
	})
	// 6. 在“conversation.ensureMasterData”中校验业务分支条件
	if err != nil {
		return "", err
	}
	// 7. 返回“conversation.ensureMasterData”的业务处理结果
	return text, nil
}

func extractStockKeyword(text string) string {
	// 1. 调用“strings.NewReplacer”获取或更新“conversation.extractStockKeyword”的业务数据
	replacer := strings.NewReplacer("查一下", "", "查查", "", "库存", "", "还有多少", "", "多少", "", "看看", "", "一下", "")
	// 2. 调用“strings.TrimSpace”获取或更新“conversation.extractStockKeyword”的业务数据
	cleaned := strings.TrimSpace(replacer.Replace(text))
	// 3. 调用“strings.Trim”获取或更新“conversation.extractStockKeyword”的业务数据
	cleaned = strings.Trim(strings.ReplaceAll(cleaned, "：", " "), " ")
	// 4. 调用“strings.Join”获取或更新“conversation.extractStockKeyword”的业务数据
	cleaned = strings.Join(strings.Fields(cleaned), " ")
	// 5. 调用“strings.TrimSpace”获取或更新“conversation.extractStockKeyword”的业务数据
	cleaned = strings.TrimSpace(strings.TrimPrefix(cleaned, "查询"))
	// 6. 调用“strings.TrimSpace”获取或更新“conversation.extractStockKeyword”的业务数据
	cleaned = strings.TrimSpace(strings.TrimPrefix(cleaned, "查"))
	// 7. 在“conversation.extractStockKeyword”中校验业务分支条件
	if cleaned == "库存" || cleaned == "" {
		return ""
	}
	// 8. 返回“conversation.extractStockKeyword”的业务处理结果
	return cleaned
}

func parseDocumentQuery(text string) (string, string) {
	// 1. 调用“strings.TrimSpace”获取或更新“conversation.parseDocumentQuery”的业务数据
	t := strings.TrimSpace(text)
	// 2. 在“conversation.parseDocumentQuery”中计算并保存业务中间结果
	scope := ""
	// 3. 调用“strings.Contains”获取或更新“conversation.parseDocumentQuery”的业务数据
	switch {
	case strings.Contains(t, "采购退货"):
		scope = "purchase_return"
	case strings.Contains(t, "销售退货"):
		scope = "sales_return"
	case strings.Contains(t, "退货"):
		scope = "return"
	case strings.Contains(t, "采购"):
		scope = "purchase"
	case strings.Contains(t, "销售") || strings.Contains(t, "出库"):
		scope = "sales"
	case strings.Contains(t, "盘点"):
		scope = "count"
	case strings.Contains(t, "调整"):
		scope = "adjust"
	}
	// 4. 在“conversation.parseDocumentQuery”中计算并保存业务中间结果
	status := ""
	// 5. 调用“strings.Contains”获取或更新“conversation.parseDocumentQuery”的业务数据
	switch {
	case strings.Contains(t, "待审核") || strings.Contains(t, "待审"):
		status = shared.DocStatusPendingReview
	case strings.Contains(t, "已完成") || strings.Contains(t, "完成"):
		status = shared.DocStatusCompleted
	case strings.Contains(t, "作废") || strings.Contains(t, "取消"):
		status = shared.DocStatusCanceled
	case strings.Contains(t, "草稿"):
		status = shared.DocStatusDraft
	}
	// 6. 返回“conversation.parseDocumentQuery”的业务处理结果
	return scope, status
}

func matchDocumentScope(docType, scope string) bool {
	// 1. 在“conversation.matchDocumentScope”中按业务条件选择处理分支
	switch scope {
	case "":
		return true
	case "purchase":
		return docType == "purchase_inbound"
	case "sales":
		return docType == "sales_outbound"
	case "return":
		return docType == "purchase_return" || docType == "sales_return"
	case "purchase_return":
		return docType == "purchase_return"
	case "sales_return":
		return docType == "sales_return"
	case "count":
		return docType == "stock_count"
	case "adjust":
		return docType == "stock_adjust"
	default:
		return true
	}
}

func parseMasterDataCreate(text string) (string, string) {
	// 1. 调用“strings.TrimSpace”获取或更新“conversation.parseMasterDataCreate”的业务数据
	t := strings.TrimSpace(strings.ReplaceAll(text, "：", " "))
	// 2. 调用“strings.Fields”获取或更新“conversation.parseMasterDataCreate”的业务数据
	parts := strings.Fields(t)
	// 3. 调用“len”校验“conversation.parseMasterDataCreate”的业务前置条件或分支条件
	if len(parts) == 0 {
		return "", ""
	}
	// 4. 在“conversation.parseMasterDataCreate”中计算并保存业务中间结果
	kind := ""
	// 5. 在“conversation.parseMasterDataCreate”中计算并保存业务中间结果
	nameStart := 0
	// 6. 调用“strings.Contains”获取或更新“conversation.parseMasterDataCreate”的业务数据
	switch {
	case strings.Contains(parts[0], "商品"):
		kind = "product"
		nameStart = 1
	case strings.Contains(parts[0], "客户"):
		kind = "customer"
		nameStart = 1
	case strings.Contains(parts[0], "供应商"):
		kind = "supplier"
		nameStart = 1
	case len(parts) >= 2 && (strings.Contains(parts[0], "建") || strings.Contains(parts[0], "新建")):
		switch {
		case strings.Contains(parts[1], "商品"):
			kind = "product"
		case strings.Contains(parts[1], "客户"):
			kind = "customer"
		case strings.Contains(parts[1], "供应商"):
			kind = "supplier"
		}
		nameStart = 2
	}
	// 7. 调用“len”校验“conversation.parseMasterDataCreate”的业务前置条件或分支条件
	if kind == "" || len(parts) <= nameStart {
		return "", ""
	}
	// 8. 调用“strings.Join”生成并返回“conversation.parseMasterDataCreate”的业务处理结果
	return kind, strings.Join(parts[nameStart:], " ")
}

func formatStockQueryReply(keyword string, items []stockQueryItem) string {
	// 1. 调用“make”获取或更新“conversation.formatStockQueryReply”的业务数据
	lines := make([]string, 0, len(items))
	// 2. 调用“append”遍历并处理“conversation.formatStockQueryReply”的业务数据
	for _, item := range items {
		lines = append(lines, fmt.Sprintf("%s：%d", item.ProductName, item.OnHandQty))
	}
	// 3. 调用“strings.Join”校验“conversation.formatStockQueryReply”的业务前置条件或分支条件
	if keyword == "" {
		return "当前库存摘要：" + strings.Join(lines, "；") + "。"
	}
	// 4. 调用“fmt.Sprintf”生成并返回“conversation.formatStockQueryReply”的业务处理结果
	return fmt.Sprintf("和“%s”相关的库存：%s。", keyword, strings.Join(lines, "；"))
}

func formatDocumentQueryReply(scope, status string, items []documentQueryItem) string {
	// 1. 调用“make”获取或更新“conversation.formatDocumentQueryReply”的业务数据
	lines := make([]string, 0, len(items))
	// 2. 调用“append”遍历并处理“conversation.formatDocumentQueryReply”的业务数据
	for _, item := range items {
		lines = append(lines, fmt.Sprintf("%s %s %s", item.DocNo, item.Status, item.CounterpartyName))
	}
	// 3. 在“conversation.formatDocumentQueryReply”中计算并保存业务中间结果
	prefix := "最近单据"
	// 4. 在“conversation.formatDocumentQueryReply”中校验业务分支条件
	if scope != "" || status != "" {
		prefix = "符合条件的单据"
	}
	// 5. 调用“strings.Join”生成并返回“conversation.formatDocumentQueryReply”的业务处理结果
	return prefix + "：" + strings.Join(lines, "；") + "。"
}

func (s *Service) findPurchaseInboundByNo(ctx context.Context, no string) (*entities.PurchaseInbound, error) {
	// 1. 调用“s.querier”获取或更新“conversation.findPurchaseInboundByNo”的业务数据
	q, err := s.querier(ctx)
	// 2. 在“conversation.findPurchaseInboundByNo”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 在“conversation.findPurchaseInboundByNo”中声明业务处理所需数据
	var doc entities.PurchaseInbound
	// 4. 调用“Scan”校验“conversation.findPurchaseInboundByNo”的业务前置条件或分支条件
	if err := q.QueryRow(ctx, `
		SELECT id, no, status
		FROM purchase_inbounds
		WHERE no = $1
	`, strings.TrimSpace(strings.ToUpper(no))).Scan(&doc.ID, &doc.No, &doc.Status); err != nil {
		if conversationNoRows(err) {
			return nil, errors.New("SOURCE_DOC_NOT_FOUND")
		}
		return nil, err
	}
	// 5. 返回“conversation.findPurchaseInboundByNo”的业务处理结果
	return &doc, nil
}

func (s *Service) findSalesOutboundByNo(ctx context.Context, no string) (*entities.SalesOutbound, error) {
	// 1. 调用“s.querier”获取或更新“conversation.findSalesOutboundByNo”的业务数据
	q, err := s.querier(ctx)
	// 2. 在“conversation.findSalesOutboundByNo”中校验业务分支条件
	if err != nil {
		return nil, err
	}
	// 3. 在“conversation.findSalesOutboundByNo”中声明业务处理所需数据
	var doc entities.SalesOutbound
	// 4. 调用“Scan”校验“conversation.findSalesOutboundByNo”的业务前置条件或分支条件
	if err := q.QueryRow(ctx, `
		SELECT id, no, status
		FROM sales_outbounds
		WHERE no = $1
	`, strings.TrimSpace(strings.ToUpper(no))).Scan(&doc.ID, &doc.No, &doc.Status); err != nil {
		if conversationNoRows(err) {
			return nil, errors.New("SOURCE_DOC_NOT_FOUND")
		}
		return nil, err
	}
	// 5. 返回“conversation.findSalesOutboundByNo”的业务处理结果
	return &doc, nil
}

func toPurchaseLine(item map[string]any) (piService.LineParam, error) {
	// 1. 在“conversation.toPurchaseLine”中计算并保存业务中间结果
	productName, _ := item["product_name"].(string)
	// 2. 调用“intValue”获取或更新“conversation.toPurchaseLine”的业务数据
	qty, ok := intValue(item["qty"])
	// 3. 调用“strings.TrimSpace”校验“conversation.toPurchaseLine”的业务前置条件或分支条件
	if strings.TrimSpace(productName) == "" {
		return piService.LineParam{}, errors.New("PRODUCT_REQUIRED")
	}
	// 4. 调用“errors.New”校验“conversation.toPurchaseLine”的业务前置条件或分支条件
	if !ok || qty <= 0 {
		return piService.LineParam{}, errors.New("INVALID_QTY")
	}
	// 5. 调用“intValue”获取或更新“conversation.toPurchaseLine”的业务数据
	unitPriceCents, _ := intValue(item["unit_price_cents"])
	// 6. 返回“conversation.toPurchaseLine”的业务处理结果
	return piService.LineParam{ProductName: productName, Qty: qty, UnitPriceCents: unitPriceCents}, nil
}

func toSalesLine(item map[string]any) (soService.LineParam, error) {
	// 1. 在“conversation.toSalesLine”中计算并保存业务中间结果
	productName, _ := item["product_name"].(string)
	// 2. 调用“intValue”获取或更新“conversation.toSalesLine”的业务数据
	qty, ok := intValue(item["qty"])
	// 3. 调用“strings.TrimSpace”校验“conversation.toSalesLine”的业务前置条件或分支条件
	if strings.TrimSpace(productName) == "" {
		return soService.LineParam{}, errors.New("PRODUCT_REQUIRED")
	}
	// 4. 调用“errors.New”校验“conversation.toSalesLine”的业务前置条件或分支条件
	if !ok || qty <= 0 {
		return soService.LineParam{}, errors.New("INVALID_QTY")
	}
	// 5. 调用“intValue”获取或更新“conversation.toSalesLine”的业务数据
	unitPriceCents, _ := intValue(item["unit_price_cents"])
	// 6. 返回“conversation.toSalesLine”的业务处理结果
	return soService.LineParam{ProductName: productName, Qty: qty, UnitPriceCents: unitPriceCents}, nil
}

func intValue(value any) (int64, bool) {
	// 1. 调用“int64”获取或更新“conversation.intValue”的业务数据
	switch v := value.(type) {
	case int:
		return int64(v), true
	case int64:
		return v, true
	case float64:
		return int64(v), true
	case string:
		return parseSignedInt64(v)
	default:
		return 0, false
	}
}

func stringSlot(slots map[string]any, key string) string {
	// 1. 在“conversation.stringSlot”中校验业务分支条件
	if slots == nil {
		return ""
	}
	// 2. 在“conversation.stringSlot”中计算并保存业务中间结果
	value, _ := slots[key].(string)
	// 3. 调用“strings.TrimSpace”生成并返回“conversation.stringSlot”的业务处理结果
	return strings.TrimSpace(value)
}

func parseMoneyToCents(s string) (int64, bool) {
	// 1. 调用“strings.TrimSpace”获取或更新“conversation.parseMoneyToCents”的业务数据
	s = strings.TrimSpace(strings.TrimPrefix(s, "¥"))
	// 2. 在“conversation.parseMoneyToCents”中校验业务分支条件
	if s == "" {
		return 0, false
	}
	// 3. 调用“strconv.ParseFloat”获取或更新“conversation.parseMoneyToCents”的业务数据
	f, err := strconv.ParseFloat(s, 64)
	// 4. 在“conversation.parseMoneyToCents”中校验业务分支条件
	if err != nil || f < 0 {
		return 0, false
	}
	// 5. 调用“int64”生成并返回“conversation.parseMoneyToCents”的业务处理结果
	return int64(f * 100), true
}

func parseSignedInt64(s string) (int64, bool) {
	// 1. 调用“strings.TrimSpace”获取或更新“conversation.parseSignedInt64”的业务数据
	s = strings.TrimSpace(s)
	// 2. 在“conversation.parseSignedInt64”中校验业务分支条件
	if s == "" {
		return 0, false
	}
	// 3. 调用“strconv.ParseInt”获取或更新“conversation.parseSignedInt64”的业务数据
	value, err := strconv.ParseInt(s, 10, 64)
	// 4. 在“conversation.parseSignedInt64”中校验业务分支条件
	if err != nil {
		return 0, false
	}
	// 5. 返回“conversation.parseSignedInt64”的业务处理结果
	return value, true
}
