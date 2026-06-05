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
	"github.com/jackc/pgx/v5"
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
	q := repositories.QuerierFromContext(ctx, s.q)
	if q == nil {
		return nil, errors.New("nil db")
	}
	return q, nil
}

func conversationNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows)
}

func (s *Service) CreateConversation(ctx context.Context, userID string) (*Conversation, error) {
	_ = ctx
	if userID == "" {
		return nil, errors.New("MISSING_USER")
	}
	id := uuid.NewString()
	now := time.Now().UTC()
	s.mu.Lock()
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
	s.mu.Unlock()
	return &Conversation{ID: id}, nil
}

func (s *Service) SendMessage(ctx context.Context, userID, conversationID, text string) (*Reply, *Draft, error) {
	_ = ctx
	text = strings.TrimSpace(text)
	if userID == "" {
		return nil, nil, errors.New("MISSING_USER")
	}
	if conversationID == "" {
		return nil, nil, errors.New("MISSING_CONVERSATION_ID")
	}
	if text == "" {
		return &Reply{Type: "QUESTION", Text: "你想做什么？可以说：入库 / 出库 / 盘点 / 调整 / 查库存。"}, &Draft{Intent: "", Slots: map[string]any{}}, nil
	}

	s.mu.Lock()
	ss := s.sessions[conversationID]
	if ss == nil {
		s.mu.Unlock()
		return nil, nil, errors.New("CONVERSATION_NOT_FOUND")
	}
	if ss.UserID != userID {
		s.mu.Unlock()
		return nil, nil, errors.New("CONVERSATION_FORBIDDEN")
	}
	if ss.Status != "active" {
		d := ss.Draft
		s.mu.Unlock()
		return &Reply{Type: "INFO", Text: "该会话已结束，请新建会话继续。"}, &d, nil
	}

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

	reply, updated, err := s.advanceDraft(ctx, ss.Draft, text)
	ss.Draft = updated
	ss.UpdatedAt = time.Now().UTC()
	d := ss.Draft
	s.mu.Unlock()
	return reply, &d, err
}

func (s *Service) Commit(ctx context.Context, userID, conversationID string) (*CommitResult, error) {
	if userID == "" {
		return nil, errors.New("MISSING_USER")
	}
	if conversationID == "" {
		return nil, errors.New("MISSING_CONVERSATION_ID")
	}

	var draft Draft
	s.mu.Lock()
	ss := s.sessions[conversationID]
	if ss == nil {
		s.mu.Unlock()
		return nil, errors.New("CONVERSATION_NOT_FOUND")
	}
	if ss.UserID != userID {
		s.mu.Unlock()
		return nil, errors.New("CONVERSATION_FORBIDDEN")
	}
	if ss.Status != "active" {
		s.mu.Unlock()
		return nil, errors.New("CONVERSATION_ENDED")
	}
	draft = ss.Draft
	s.mu.Unlock()

	result, err := s.commitDraft(ctx, userID, draft)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	if ss = s.sessions[conversationID]; ss != nil {
		ss.Status = "committed"
		ss.UpdatedAt = time.Now().UTC()
	}
	s.mu.Unlock()

	return result, nil
}

func (s *Service) Cancel(ctx context.Context, userID, conversationID string) error {
	_ = ctx
	if userID == "" {
		return errors.New("MISSING_USER")
	}
	if conversationID == "" {
		return errors.New("MISSING_CONVERSATION_ID")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ss := s.sessions[conversationID]
	if ss == nil {
		return errors.New("CONVERSATION_NOT_FOUND")
	}
	if ss.UserID != userID {
		return errors.New("CONVERSATION_FORBIDDEN")
	}
	ss.Status = "canceled"
	ss.UpdatedAt = time.Now().UTC()
	return nil
}

func (s *Service) commitDraft(ctx context.Context, userID string, draft Draft) (*CommitResult, error) {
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
	t := strings.ToLower(strings.TrimSpace(text))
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
	switch intent {
	case "purchase_return.create", "sales_return.create", "stock.query", "document.query", "masterdata.create":
		return true
	default:
		return false
	}
}

func (s *Service) advanceDraft(ctx context.Context, d Draft, text string) (*Reply, Draft, error) {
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
	initDraft(&d)
	if handled := applyDraftRemarkCommand(&d, text); handled {
		return purchaseInboundProgressReply(d), d
	}
	if handled := applyLineAppendCommand(&d, text, parsePriceLine); handled {
		return purchaseInboundProgressReply(d), d
	}
	if handled := applyLineDeleteCommand(&d, text); handled {
		return purchaseInboundProgressReply(d), d
	}
	if handled := applyLineStringCommand(&d, text, "product_name", []string{"改商品", "商品改成"}); handled {
		return purchaseInboundProgressReply(d), d
	}
	if handled := applyLineIntCommand(&d, text, "qty", []string{"改数量", "数量改成"}); handled {
		return purchaseInboundProgressReply(d), d
	}
	if handled := applyLineMoneyCommand(&d, text, "unit_price_cents", []string{"改单价", "单价改成"}); handled {
		return purchaseInboundProgressReply(d), d
	}
	if handled := applySlotCommand(&d, text, "supplier_name", []string{"改供应商", "供应商改成"}); handled {
		return purchaseInboundProgressReply(d), d
	}
	if len(d.Lines) == 0 {
		line, ok := parsePriceLine(text)
		if !ok {
			return &Reply{Type: "QUESTION", Text: "没解析到商品行。请按 `商品名 数量 单价` 输入，例如：`可乐 24 3.2`。"}, d
		}
		d.Lines = append(d.Lines, line)
		return &Reply{Type: "QUESTION", Text: "供应商是谁？例如：`老王`。"}, d
	}
	if _, ok := d.Slots["supplier_name"]; !ok {
		supplier := strings.TrimSpace(text)
		if supplier == "" {
			return &Reply{Type: "QUESTION", Text: "供应商是谁？例如：`老王`。"}, d
		}
		d.Slots["supplier_name"] = supplier
		return confirmReply("采购入库", d), d
	}
	return finalizeDraftReply(d)
}

func advanceSalesOutbound(d Draft, text string) (*Reply, Draft) {
	initDraft(&d)
	if handled := applyDraftRemarkCommand(&d, text); handled {
		return salesOutboundProgressReply(d), d
	}
	if handled := applyLineAppendCommand(&d, text, parsePriceLine); handled {
		return salesOutboundProgressReply(d), d
	}
	if handled := applyLineDeleteCommand(&d, text); handled {
		return salesOutboundProgressReply(d), d
	}
	if handled := applyLineStringCommand(&d, text, "product_name", []string{"改商品", "商品改成"}); handled {
		return salesOutboundProgressReply(d), d
	}
	if handled := applyLineIntCommand(&d, text, "qty", []string{"改数量", "数量改成"}); handled {
		return salesOutboundProgressReply(d), d
	}
	if handled := applyLineMoneyCommand(&d, text, "unit_price_cents", []string{"改单价", "单价改成"}); handled {
		return salesOutboundProgressReply(d), d
	}
	if handled := applySlotCommand(&d, text, "customer_name", []string{"改客户", "客户改成"}); handled {
		return salesOutboundProgressReply(d), d
	}
	if len(d.Lines) == 0 {
		line, ok := parsePriceLine(text)
		if !ok {
			return &Reply{Type: "QUESTION", Text: "没解析到商品行。请按 `商品名 数量 单价` 输入，例如：`纸巾 10 12.5`。"}, d
		}
		d.Lines = append(d.Lines, line)
		return &Reply{Type: "QUESTION", Text: "客户是谁？例如：`张三商贸`。"}, d
	}
	if _, ok := d.Slots["customer_name"]; !ok {
		customer := strings.TrimSpace(text)
		if customer == "" {
			return &Reply{Type: "QUESTION", Text: "客户是谁？例如：`张三商贸`。"}, d
		}
		d.Slots["customer_name"] = customer
		return confirmReply("销售出库", d), d
	}
	return finalizeDraftReply(d)
}

func (s *Service) advancePurchaseReturn(ctx context.Context, d Draft, text string) (*Reply, Draft, error) {
	initDraft(&d)
	if handled := applyDraftRemarkCommand(&d, text); handled {
		return purchaseReturnProgressReply(d), d, nil
	}
	if loaded, err := s.tryLoadReturnSource(ctx, &d, text, "purchase"); loaded || err != nil {
		if err != nil {
			return nil, d, err
		}
		return purchaseReturnProgressReply(d), d, nil
	}
	if handled := applyReturnQuantityCommand(&d, text); handled {
		return purchaseReturnProgressReply(d), d, nil
	}
	if _, ok := d.Slots["source_doc_no"]; !ok {
		return &Reply{Type: "QUESTION", Text: "要退哪张采购单？请输入原单号，例如：`PI-20260323-ABCD`。"}, d, nil
	}
	reply, updated := finalizeDraftReply(d)
	return reply, updated, nil
}

func (s *Service) advanceSalesReturn(ctx context.Context, d Draft, text string) (*Reply, Draft, error) {
	initDraft(&d)
	if handled := applyDraftRemarkCommand(&d, text); handled {
		return salesReturnProgressReply(d), d, nil
	}
	if loaded, err := s.tryLoadReturnSource(ctx, &d, text, "sales"); loaded || err != nil {
		if err != nil {
			return nil, d, err
		}
		return salesReturnProgressReply(d), d, nil
	}
	if handled := applyReturnQuantityCommand(&d, text); handled {
		return salesReturnProgressReply(d), d, nil
	}
	if _, ok := d.Slots["source_doc_no"]; !ok {
		return &Reply{Type: "QUESTION", Text: "要退哪张销售单？请输入原单号，例如：`SO-20260323-ABCD`。"}, d, nil
	}
	reply, updated := finalizeDraftReply(d)
	return reply, updated, nil
}

func advanceStockCount(d Draft, text string) (*Reply, Draft) {
	initDraft(&d)
	if handled := applyDraftRemarkCommand(&d, text); handled {
		return stockCountProgressReply(d), d
	}
	if handled := applyLineAppendCommand(&d, text, parseCountLine); handled {
		return stockCountProgressReply(d), d
	}
	if handled := applyLineDeleteCommand(&d, text); handled {
		return stockCountProgressReply(d), d
	}
	if handled := applyLineStringCommand(&d, text, "product_name", []string{"改商品", "商品改成"}); handled {
		return stockCountProgressReply(d), d
	}
	if handled := applyLineIntCommand(&d, text, "count_qty", []string{"改数量", "数量改成", "改实盘", "实盘改成"}); handled {
		return stockCountProgressReply(d), d
	}
	if len(d.Lines) == 0 {
		line, ok := parseCountLine(text)
		if !ok {
			return &Reply{Type: "QUESTION", Text: "没解析到盘点内容。请按 `商品名 实盘数量` 输入，例如：`可乐 68`。"}, d
		}
		d.Lines = append(d.Lines, line)
		return confirmReply("盘点单", d), d
	}
	return finalizeDraftReply(d)
}

func advanceStockAdjust(d Draft, text string) (*Reply, Draft) {
	initDraft(&d)
	if handled := applyDraftRemarkCommand(&d, text); handled {
		return stockAdjustProgressReply(d), d
	}
	if handled := applyLineAppendCommand(&d, text, parseAdjustLine); handled {
		return stockAdjustProgressReply(d), d
	}
	if handled := applyLineDeleteCommand(&d, text); handled {
		return stockAdjustProgressReply(d), d
	}
	if handled := applyLineStringCommand(&d, text, "product_name", []string{"改商品", "商品改成"}); handled {
		return stockAdjustProgressReply(d), d
	}
	if handled := applyLineIntCommand(&d, text, "qty_delta", []string{"改数量", "数量改成", "改调整", "调整改成"}); handled {
		return stockAdjustProgressReply(d), d
	}
	if handled := applySlotCommand(&d, text, "reason", []string{"改原因", "原因改成"}); handled {
		return stockAdjustProgressReply(d), d
	}
	if len(d.Lines) == 0 {
		line, ok := parseAdjustLine(text)
		if !ok {
			return &Reply{Type: "QUESTION", Text: "没解析到调整内容。请按 `商品名 调整数` 输入，例如：`可乐 -5` 或 `可乐 8`。"}, d
		}
		d.Lines = append(d.Lines, line)
		return &Reply{Type: "QUESTION", Text: "调整原因是什么？例如：`报损`、`报溢`、`样品领用`。"}, d
	}
	if _, ok := d.Slots["reason"]; !ok {
		reason := strings.TrimSpace(text)
		if reason == "" {
			return &Reply{Type: "QUESTION", Text: "调整原因是什么？例如：`报损`、`报溢`、`样品领用`。"}, d
		}
		d.Slots["reason"] = reason
		return confirmReply("调整单", d), d
	}
	return finalizeDraftReply(d)
}

func purchaseInboundProgressReply(d Draft) *Reply {
	if len(d.Lines) == 0 {
		return &Reply{Type: "QUESTION", Text: "请先补一条商品行，格式：`商品名 数量 单价`。"}
	}
	if stringSlot(d.Slots, "supplier_name") == "" {
		return &Reply{Type: "QUESTION", Text: "供应商是谁？例如：`老王`。"}
	}
	return confirmReply("采购入库", d)
}

func salesOutboundProgressReply(d Draft) *Reply {
	if len(d.Lines) == 0 {
		return &Reply{Type: "QUESTION", Text: "请先补一条商品行，格式：`商品名 数量 单价`。"}
	}
	if stringSlot(d.Slots, "customer_name") == "" {
		return &Reply{Type: "QUESTION", Text: "客户是谁？例如：`张三商贸`。"}
	}
	return confirmReply("销售出库", d)
}

func stockCountProgressReply(d Draft) *Reply {
	if len(d.Lines) == 0 {
		return &Reply{Type: "QUESTION", Text: "请先补一条盘点行，格式：`商品名 实盘数量`。"}
	}
	return confirmReply("盘点单", d)
}

func stockAdjustProgressReply(d Draft) *Reply {
	if len(d.Lines) == 0 {
		return &Reply{Type: "QUESTION", Text: "请先补一条调整行，格式：`商品名 调整数`。"}
	}
	if stringSlot(d.Slots, "reason") == "" {
		return &Reply{Type: "QUESTION", Text: "调整原因是什么？例如：`报损`。"}
	}
	return confirmReply("调整单", d)
}

func purchaseReturnProgressReply(d Draft) *Reply {
	if stringSlot(d.Slots, "source_doc_no") == "" {
		return &Reply{Type: "QUESTION", Text: "要退哪张采购单？请输入原单号，例如：`PI-20260323-ABCD`。"}
	}
	if len(d.Lines) == 0 {
		return &Reply{Type: "INFO", Text: "这张采购单当前没有可退明细。"}
	}
	return confirmReply("采购退货", d)
}

func salesReturnProgressReply(d Draft) *Reply {
	if stringSlot(d.Slots, "source_doc_no") == "" {
		return &Reply{Type: "QUESTION", Text: "要退哪张销售单？请输入原单号，例如：`SO-20260323-ABCD`。"}
	}
	if len(d.Lines) == 0 {
		return &Reply{Type: "INFO", Text: "这张销售单当前没有可退明细。"}
	}
	return confirmReply("销售退货", d)
}

func (s *Service) syncDraftPricePermission(ctx context.Context, d *Draft) (string, error) {
	if d == nil {
		return "", nil
	}
	q, err := s.querier(ctx)
	if err != nil {
		return "", nil
	}
	role := shared.ActorRoleFromContext(ctx)
	if role == "" {
		return "", nil
	}
	initDraft(d)

	var (
		capability  string
		noteText    string
		missingText string
		priceColumn string
	)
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

	settings, err := shared.LoadAdminConsoleSettings(ctx, q)
	if err != nil {
		return "", err
	}
	if shared.HasAdminConsolePermission(settings, role, capability) {
		return "", nil
	}

	changed := false
	missingDefault := false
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

	if missingDefault {
		return missingText, nil
	}
	if changed {
		return noteText, nil
	}
	return "", nil
}

func appendReplyNote(reply *Reply, note string) *Reply {
	if reply == nil || strings.TrimSpace(note) == "" {
		return reply
	}
	reply.Text = strings.TrimSpace(reply.Text + "\n" + note)
	return reply
}

func finalizeDraftReply(d Draft) (*Reply, Draft) {
	text := strings.TrimSpace(strings.ToLower(strings.ReplaceAll(draftText(d), "，", " ")))
	_ = text
	return &Reply{Type: "CONFIRM", Text: "信息已齐，回复“确认”提交，或继续输入补充说明。"}, d
}

func confirmReply(docLabel string, d Draft) *Reply {
	return &Reply{
		Type: "CONFIRM",
		Text: docLabel + "信息已齐，回复“确认”提交，或继续输入补充说明。",
	}
}

func draftText(d Draft) string {
	return d.Intent
}

func initDraft(d *Draft) {
	if d.Slots == nil {
		d.Slots = map[string]any{}
	}
	if d.Lines == nil {
		d.Lines = []map[string]any{}
	}
	if d.Meta == nil {
		d.Meta = map[string]interface{}{}
	}
}

func parsePriceLine(text string) (map[string]any, bool) {
	parts := strings.Fields(strings.ReplaceAll(text, "，", " "))
	if len(parts) < 2 {
		return nil, false
	}
	productName := strings.TrimSpace(parts[0])
	qty, ok := parseSignedInt64(parts[1])
	if !ok || qty <= 0 {
		return nil, false
	}
	var unitPriceCents int64
	if len(parts) >= 3 {
		if cents, ok := parseMoneyToCents(parts[2]); ok {
			unitPriceCents = cents
		}
	}
	return map[string]any{
		"product_name":     productName,
		"qty":              qty,
		"unit_price_cents": unitPriceCents,
	}, true
}

func parseCountLine(text string) (map[string]any, bool) {
	parts := strings.Fields(strings.ReplaceAll(text, "，", " "))
	if len(parts) < 2 {
		return nil, false
	}
	productName := strings.TrimSpace(parts[0])
	countQty, ok := parseSignedInt64(parts[1])
	if !ok || countQty < 0 {
		return nil, false
	}
	return map[string]any{
		"product_name": productName,
		"count_qty":    countQty,
	}, true
}

func parseAdjustLine(text string) (map[string]any, bool) {
	parts := strings.Fields(strings.ReplaceAll(text, "，", " "))
	if len(parts) < 2 {
		return nil, false
	}
	productName := strings.TrimSpace(parts[0])
	qtyDelta, ok := parseSignedInt64(parts[1])
	if !ok || qtyDelta == 0 {
		return nil, false
	}
	return map[string]any{
		"product_name": productName,
		"qty_delta":    qtyDelta,
	}, true
}

func extractDocNo(text string, prefix string) string {
	for _, token := range strings.Fields(strings.ToUpper(strings.ReplaceAll(text, "，", " "))) {
		token = strings.TrimSpace(strings.Trim(token, "。,."))
		if strings.HasPrefix(token, prefix) {
			return token
		}
	}
	upper := strings.ToUpper(strings.TrimSpace(text))
	if strings.HasPrefix(upper, prefix) {
		return upper
	}
	return ""
}

func applyReturnQuantityCommand(d *Draft, text string) bool {
	if len(d.Lines) == 0 {
		return false
	}
	trimmed := strings.TrimSpace(strings.ReplaceAll(text, "：", " "))
	if strings.EqualFold(trimmed, "全部") {
		for _, line := range d.Lines {
			line["qty"] = line["max_qty"]
		}
		return true
	}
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
	parts := strings.Fields(trimmed)
	if len(parts) < 2 {
		return false
	}
	qty, valid := parseSignedInt64(parts[len(parts)-1])
	if !valid {
		return false
	}
	name := strings.TrimSpace(strings.Join(parts[:len(parts)-1], " "))
	if name == "" {
		return false
	}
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
	return false
}

func (s *Service) tryLoadReturnSource(ctx context.Context, d *Draft, text, kind string) (bool, error) {
	docNo := extractReturnSourceDocNo(text, kind)
	if docNo == "" {
		return false, nil
	}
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
	trimmed := strings.TrimSpace(text)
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
	q, err := s.querier(ctx)
	if err != nil {
		return nil, "", err
	}
	source, err := s.findPurchaseInboundByNo(ctx, docNo)
	if err != nil {
		return nil, "", err
	}
	if source.Status != shared.DocStatusCompleted {
		return nil, "", errors.New("SOURCE_DOC_STATUS_INVALID")
	}
	remaining, err := s.remainingReturnQty(ctx, "purchase", source.ID)
	if err != nil {
		return nil, "", err
	}
	rows, err := q.Query(ctx, `
		SELECT id, product_name, qty, unit_price_cents
		FROM purchase_inbound_lines
		WHERE purchase_inbound_id = $1
		ORDER BY created_at ASC, id ASC
	`, source.ID)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	result := make([]map[string]any, 0)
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
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	if len(result) == 0 {
		return nil, "", errors.New("NOTHING_TO_RETURN")
	}
	return result, source.No, nil
}

func (s *Service) loadSalesReturnSource(ctx context.Context, docNo string) ([]map[string]any, string, error) {
	q, err := s.querier(ctx)
	if err != nil {
		return nil, "", err
	}
	source, err := s.findSalesOutboundByNo(ctx, docNo)
	if err != nil {
		return nil, "", err
	}
	if source.Status != shared.DocStatusCompleted {
		return nil, "", errors.New("SOURCE_DOC_STATUS_INVALID")
	}
	remaining, err := s.remainingReturnQty(ctx, "sales", source.ID)
	if err != nil {
		return nil, "", err
	}
	rows, err := q.Query(ctx, `
		SELECT id, product_name, qty, unit_price_cents
		FROM sales_outbound_lines
		WHERE sales_outbound_id = $1
		ORDER BY created_at ASC, id ASC
	`, source.ID)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	result := make([]map[string]any, 0)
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
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	if len(result) == 0 {
		return nil, "", errors.New("NOTHING_TO_RETURN")
	}
	return result, source.No, nil
}

func (s *Service) remainingReturnQty(ctx context.Context, kind, sourceDocID string) (map[string]int64, error) {
	q, err := s.querier(ctx)
	if err != nil {
		return nil, err
	}
	type row struct {
		SourceLineID string
		Qty          int64
	}
	var rows []row
	var query string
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
	resultRows, err := q.Query(ctx, query, sourceDocID, shared.DocStatusCanceled)
	if err != nil {
		return nil, err
	}
	defer resultRows.Close()
	for resultRows.Next() {
		var item row
		if err := resultRows.Scan(&item.SourceLineID, &item.Qty); err != nil {
			return nil, err
		}
		rows = append(rows, item)
	}
	if err := resultRows.Err(); err != nil {
		return nil, err
	}
	result := map[string]int64{}
	for _, item := range rows {
		result[item.SourceLineID] = item.Qty
	}
	return result, nil
}

func applyDraftRemarkCommand(d *Draft, text string) bool {
	value, ok := extractPrefixedValue(text, []string{"加备注", "改备注", "备注"})
	if !ok {
		return false
	}
	if strings.TrimSpace(value) == "" {
		delete(d.Slots, "remark")
		return true
	}
	d.Slots["remark"] = strings.TrimSpace(value)
	return true
}

func applySlotCommand(d *Draft, text, slotKey string, prefixes []string) bool {
	value, ok := extractPrefixedValue(text, prefixes)
	if !ok {
		return false
	}
	if strings.TrimSpace(value) == "" {
		delete(d.Slots, slotKey)
		return true
	}
	d.Slots[slotKey] = strings.TrimSpace(value)
	return true
}

func applyLineStringCommand(d *Draft, text, field string, prefixes []string) bool {
	value, ok := extractPrefixedValue(text, prefixes)
	if !ok || len(d.Lines) == 0 {
		return false
	}
	d.Lines[len(d.Lines)-1][field] = strings.TrimSpace(value)
	return true
}

func applyLineIntCommand(d *Draft, text, field string, prefixes []string) bool {
	value, ok := extractPrefixedValue(text, prefixes)
	if !ok || len(d.Lines) == 0 {
		return false
	}
	n, valid := parseSignedInt64(value)
	if !valid {
		return false
	}
	d.Lines[len(d.Lines)-1][field] = n
	return true
}

func applyLineMoneyCommand(d *Draft, text, field string, prefixes []string) bool {
	value, ok := extractPrefixedValue(text, prefixes)
	if !ok || len(d.Lines) == 0 {
		return false
	}
	cents, valid := parseMoneyToCents(value)
	if !valid {
		return false
	}
	d.Lines[len(d.Lines)-1][field] = cents
	return true
}

func applyLineDeleteCommand(d *Draft, text string) bool {
	if len(d.Lines) == 0 {
		return false
	}
	switch strings.TrimSpace(text) {
	case "删除一行", "删掉一行", "删除商品", "删掉商品":
		d.Lines = d.Lines[:len(d.Lines)-1]
		return true
	default:
		return false
	}
}

func applyLineAppendCommand(d *Draft, text string, parser func(string) (map[string]any, bool)) bool {
	rest, ok := extractPrefixedValue(text, []string{"再来一行", "新增", "加一行"})
	if !ok {
		return false
	}
	line, valid := parser(rest)
	if !valid {
		return false
	}
	d.Lines = append(d.Lines, line)
	return true
}

func extractPrefixedValue(text string, prefixes []string) (string, bool) {
	trimmed := strings.TrimSpace(strings.ReplaceAll(text, "：", " "))
	for _, prefix := range prefixes {
		if strings.HasPrefix(trimmed, prefix+" ") {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, prefix+" ")), true
		}
		if strings.HasPrefix(trimmed, prefix) && len(trimmed) > len(prefix) {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, prefix)), true
		}
	}
	return "", false
}

func (s *Service) advanceStockQuery(ctx context.Context, d Draft, text string) (*Reply, Draft, error) {
	initDraft(&d)
	keyword := extractStockKeyword(text)
	if keyword != "" {
		d.Slots["keyword"] = keyword
	}
	items, err := s.queryStock(ctx, keyword)
	if err != nil {
		return nil, d, err
	}
	d.Meta["query_type"] = "stock"
	d.Meta["result_count"] = len(items)
	if len(items) == 0 {
		if keyword == "" {
			return &Reply{Type: "INFO", Text: "当前还没有库存记录。"}, d, nil
		}
		return &Reply{Type: "INFO", Text: fmt.Sprintf("没有找到和“%s”相关的库存记录。", keyword)}, d, nil
	}
	return &Reply{Type: "INFO", Text: formatStockQueryReply(keyword, items)}, d, nil
}

func (s *Service) advanceDocumentQuery(ctx context.Context, d Draft, text string) (*Reply, Draft, error) {
	initDraft(&d)
	scope, status := parseDocumentQuery(text)
	if scope != "" {
		d.Slots["scope"] = scope
	}
	if status != "" {
		d.Slots["status"] = status
	}
	items, err := s.queryDocuments(ctx, scope, status, 5)
	if err != nil {
		return nil, d, err
	}
	d.Meta["query_type"] = "document"
	d.Meta["result_count"] = len(items)
	if len(items) == 0 {
		return &Reply{Type: "INFO", Text: "当前没有符合条件的单据。"}, d, nil
	}
	return &Reply{Type: "INFO", Text: formatDocumentQueryReply(scope, status, items)}, d, nil
}

func (s *Service) advanceMasterDataCreate(ctx context.Context, d Draft, text string) (*Reply, Draft, error) {
	initDraft(&d)
	kind, name := parseMasterDataCreate(text)
	if kind == "" || name == "" {
		return &Reply{Type: "QUESTION", Text: "请输入 `商品 名称`、`客户 名称` 或 `供应商 名称`。例如：`商品 燕麦奶`。"}, d, nil
	}
	resultText, err := s.ensureMasterData(ctx, kind, name)
	if err != nil {
		return nil, d, err
	}
	d.Slots["kind"] = kind
	d.Slots["name"] = name
	d.Meta["created"] = true
	return &Reply{Type: "INFO", Text: resultText}, d, nil
}

type stockQueryItem struct {
	ProductID   string
	ProductName string
	OnHandQty   int64
}

func (s *Service) queryStock(ctx context.Context, keyword string) ([]stockQueryItem, error) {
	q, err := s.querier(ctx)
	if err != nil {
		return nil, err
	}
	query := `
		SELECT p.id AS product_id,
		       p.name AS product_name,
		       COALESCE(SUM(sm.qty_delta), 0) AS on_hand_qty
		FROM products p
		LEFT JOIN stock_movements sm ON sm.product_id = p.id
	`
	args := make([]any, 0, 4)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		pattern := "%" + keyword + "%"
		args = append(args, pattern, pattern, pattern)
		query += `
			WHERE p.name LIKE $1 OR p.sku_code LIKE $2 OR p.barcode LIKE $3
		`
	}
	args = append(args, 5)
	query += fmt.Sprintf(`
		GROUP BY p.id, p.name
		ORDER BY on_hand_qty DESC, p.updated_at DESC
		LIMIT $%d
	`, len(args))

	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]stockQueryItem, 0)
	for rows.Next() {
		var item stockQueryItem
		if err := rows.Scan(&item.ProductID, &item.ProductName, &item.OnHandQty); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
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
	q, err := s.querier(ctx)
	if err != nil {
		return nil, err
	}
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
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]documentQueryItem, 0)
	for rows.Next() {
		var item documentQueryItem
		if err := rows.Scan(&item.DocType, &item.DocID, &item.DocNo, &item.Status, &item.CounterpartyName, &item.OccurredAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	filtered := make([]documentQueryItem, 0, limit)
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
	return filtered, nil
}

func (s *Service) ensureMasterData(ctx context.Context, kind, name string) (string, error) {
	if s.txManager == nil {
		return "", errors.New("nil db")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("NAME_REQUIRED")
	}
	var text string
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
	if err != nil {
		return "", err
	}
	return text, nil
}

func extractStockKeyword(text string) string {
	replacer := strings.NewReplacer("查一下", "", "查查", "", "库存", "", "还有多少", "", "多少", "", "看看", "", "一下", "")
	cleaned := strings.TrimSpace(replacer.Replace(text))
	cleaned = strings.Trim(strings.ReplaceAll(cleaned, "：", " "), " ")
	cleaned = strings.Join(strings.Fields(cleaned), " ")
	cleaned = strings.TrimSpace(strings.TrimPrefix(cleaned, "查询"))
	cleaned = strings.TrimSpace(strings.TrimPrefix(cleaned, "查"))
	if cleaned == "库存" || cleaned == "" {
		return ""
	}
	return cleaned
}

func parseDocumentQuery(text string) (string, string) {
	t := strings.TrimSpace(text)
	scope := ""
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
	status := ""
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
	return scope, status
}

func matchDocumentScope(docType, scope string) bool {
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
	t := strings.TrimSpace(strings.ReplaceAll(text, "：", " "))
	parts := strings.Fields(t)
	if len(parts) == 0 {
		return "", ""
	}
	kind := ""
	nameStart := 0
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
	if kind == "" || len(parts) <= nameStart {
		return "", ""
	}
	return kind, strings.Join(parts[nameStart:], " ")
}

func formatStockQueryReply(keyword string, items []stockQueryItem) string {
	lines := make([]string, 0, len(items))
	for _, item := range items {
		lines = append(lines, fmt.Sprintf("%s：%d", item.ProductName, item.OnHandQty))
	}
	if keyword == "" {
		return "当前库存摘要：" + strings.Join(lines, "；") + "。"
	}
	return fmt.Sprintf("和“%s”相关的库存：%s。", keyword, strings.Join(lines, "；"))
}

func formatDocumentQueryReply(scope, status string, items []documentQueryItem) string {
	lines := make([]string, 0, len(items))
	for _, item := range items {
		lines = append(lines, fmt.Sprintf("%s %s %s", item.DocNo, item.Status, item.CounterpartyName))
	}
	prefix := "最近单据"
	if scope != "" || status != "" {
		prefix = "符合条件的单据"
	}
	return prefix + "：" + strings.Join(lines, "；") + "。"
}

func (s *Service) findPurchaseInboundByNo(ctx context.Context, no string) (*entities.PurchaseInbound, error) {
	q, err := s.querier(ctx)
	if err != nil {
		return nil, err
	}
	var doc entities.PurchaseInbound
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
	return &doc, nil
}

func (s *Service) findSalesOutboundByNo(ctx context.Context, no string) (*entities.SalesOutbound, error) {
	q, err := s.querier(ctx)
	if err != nil {
		return nil, err
	}
	var doc entities.SalesOutbound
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
	return &doc, nil
}

func toPurchaseLine(item map[string]any) (piService.LineParam, error) {
	productName, _ := item["product_name"].(string)
	qty, ok := intValue(item["qty"])
	if strings.TrimSpace(productName) == "" {
		return piService.LineParam{}, errors.New("PRODUCT_REQUIRED")
	}
	if !ok || qty <= 0 {
		return piService.LineParam{}, errors.New("INVALID_QTY")
	}
	unitPriceCents, _ := intValue(item["unit_price_cents"])
	return piService.LineParam{ProductName: productName, Qty: qty, UnitPriceCents: unitPriceCents}, nil
}

func toSalesLine(item map[string]any) (soService.LineParam, error) {
	productName, _ := item["product_name"].(string)
	qty, ok := intValue(item["qty"])
	if strings.TrimSpace(productName) == "" {
		return soService.LineParam{}, errors.New("PRODUCT_REQUIRED")
	}
	if !ok || qty <= 0 {
		return soService.LineParam{}, errors.New("INVALID_QTY")
	}
	unitPriceCents, _ := intValue(item["unit_price_cents"])
	return soService.LineParam{ProductName: productName, Qty: qty, UnitPriceCents: unitPriceCents}, nil
}

func intValue(value any) (int64, bool) {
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
	if slots == nil {
		return ""
	}
	value, _ := slots[key].(string)
	return strings.TrimSpace(value)
}

func parseMoneyToCents(s string) (int64, bool) {
	s = strings.TrimSpace(strings.TrimPrefix(s, "¥"))
	if s == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f < 0 {
		return 0, false
	}
	return int64(f * 100), true
}

func parseSignedInt64(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	value, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}
	return value, true
}
