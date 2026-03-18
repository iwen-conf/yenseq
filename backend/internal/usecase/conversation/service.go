package conversation

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	piUC "cloudpsi-backend/internal/usecase/purchaseinbound"
	soUC "cloudpsi-backend/internal/usecase/salesoutbound"
	saUC "cloudpsi-backend/internal/usecase/stockadjust"
	scUC "cloudpsi-backend/internal/usecase/stockcount"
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
	purchaseInbound piUC.Contract
	salesOutbound   soUC.Contract
	stockCount      scUC.Contract
	stockAdjust     saUC.Contract
}

func NewService(
	purchaseInbound piUC.Contract,
	salesOutbound soUC.Contract,
	stockCount scUC.Contract,
	stockAdjust saUC.Contract,
) Contract {
	return &Service{
		sessions:        map[string]*session{},
		purchaseInbound: purchaseInbound,
		salesOutbound:   salesOutbound,
		stockCount:      stockCount,
		stockAdjust:     stockAdjust,
	}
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
		d := ss.Draft
		s.mu.Unlock()
		if d.Intent == "" {
			return &Reply{Type: "QUESTION", Text: "我没理解你的意图。你可以说：入库 / 出库 / 盘点 / 调整 / 查库存。"}, &d, nil
		}
		return &Reply{Type: "QUESTION", Text: firstQuestionForIntent(d.Intent)}, &d, nil
	}

	reply, updated := advanceDraft(ss.Draft, text)
	ss.Draft = updated
	ss.UpdatedAt = time.Now().UTC()
	d := ss.Draft
	s.mu.Unlock()
	return reply, &d, nil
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
		lines := make([]piUC.LineParam, 0, len(draft.Lines))
		for _, ln := range draft.Lines {
			line, err := toPurchaseLine(ln)
			if err != nil {
				return nil, err
			}
			lines = append(lines, line)
		}
		doc, err := s.purchaseInbound.CreateDraft(ctx, piUC.CreateDraftParams{
			CreatedBy:    userID,
			SupplierName: supplierName,
			Remark:       stringSlot(draft.Slots, "remark"),
			Lines:        lines,
		})
		if err != nil {
			return nil, err
		}
		if _, err := s.purchaseInbound.Submit(ctx, doc.ID, userID); err != nil {
			return nil, err
		}
		doc, err = s.purchaseInbound.Approve(ctx, doc.ID, userID)
		if err != nil {
			return nil, err
		}
		return &CommitResult{DocType: "purchase_inbound", DocID: doc.ID, DocNo: doc.No, Status: doc.Status}, nil
	case "sales_outbound.create":
		customerName, _ := draft.Slots["customer_name"].(string)
		if strings.TrimSpace(customerName) == "" {
			return nil, errors.New("CUSTOMER_REQUIRED")
		}
		lines := make([]soUC.LineParam, 0, len(draft.Lines))
		for _, ln := range draft.Lines {
			line, err := toSalesLine(ln)
			if err != nil {
				return nil, err
			}
			lines = append(lines, line)
		}
		doc, err := s.salesOutbound.CreateDraft(ctx, soUC.CreateDraftParams{
			CreatedBy:    userID,
			CustomerName: customerName,
			Remark:       stringSlot(draft.Slots, "remark"),
			Lines:        lines,
		})
		if err != nil {
			return nil, err
		}
		if _, err := s.salesOutbound.Submit(ctx, doc.ID, userID); err != nil {
			return nil, err
		}
		doc, err = s.salesOutbound.Approve(ctx, doc.ID, userID)
		if err != nil {
			return nil, err
		}
		return &CommitResult{DocType: "sales_outbound", DocID: doc.ID, DocNo: doc.No, Status: doc.Status}, nil
	case "stock.count":
		lines := make([]scUC.LineParam, 0, len(draft.Lines))
		for _, ln := range draft.Lines {
			productName, _ := ln["product_name"].(string)
			countQty, ok := intValue(ln["count_qty"])
			if strings.TrimSpace(productName) == "" {
				return nil, errors.New("PRODUCT_REQUIRED")
			}
			if !ok || countQty < 0 {
				return nil, errors.New("INVALID_QTY")
			}
			lines = append(lines, scUC.LineParam{ProductName: productName, CountQty: countQty})
		}
		doc, err := s.stockCount.CreateDraft(ctx, scUC.CreateDraftParams{
			CreatedBy: userID,
			Remark:    stringSlot(draft.Slots, "remark"),
			Lines:     lines,
		})
		if err != nil {
			return nil, err
		}
		if _, err := s.stockCount.Submit(ctx, doc.ID, userID); err != nil {
			return nil, err
		}
		doc, err = s.stockCount.Approve(ctx, doc.ID, userID)
		if err != nil {
			return nil, err
		}
		return &CommitResult{DocType: "stock_count", DocID: doc.ID, DocNo: doc.No, Status: doc.Status}, nil
	case "stock.adjust":
		reason, _ := draft.Slots["reason"].(string)
		if strings.TrimSpace(reason) == "" {
			return nil, errors.New("REASON_REQUIRED")
		}
		lines := make([]saUC.LineParam, 0, len(draft.Lines))
		for _, ln := range draft.Lines {
			productName, _ := ln["product_name"].(string)
			qtyDelta, ok := intValue(ln["qty_delta"])
			if strings.TrimSpace(productName) == "" {
				return nil, errors.New("PRODUCT_REQUIRED")
			}
			if !ok || qtyDelta == 0 {
				return nil, errors.New("INVALID_QTY")
			}
			lines = append(lines, saUC.LineParam{ProductName: productName, QtyDelta: qtyDelta})
		}
		doc, err := s.stockAdjust.CreateDraft(ctx, saUC.CreateDraftParams{
			CreatedBy: userID,
			Reason:    reason,
			Remark:    stringSlot(draft.Slots, "remark"),
			Lines:     lines,
		})
		if err != nil {
			return nil, err
		}
		if _, err := s.stockAdjust.Submit(ctx, doc.ID, userID); err != nil {
			return nil, err
		}
		doc, err = s.stockAdjust.Approve(ctx, doc.ID, userID)
		if err != nil {
			return nil, err
		}
		return &CommitResult{DocType: "stock_adjust", DocID: doc.ID, DocNo: doc.No, Status: doc.Status}, nil
	default:
		return nil, errors.New("UNSUPPORTED_INTENT")
	}
}

func classifyIntent(text string) string {
	t := strings.ToLower(strings.TrimSpace(text))
	switch {
	case strings.Contains(t, "入库"):
		return "purchase_inbound.create"
	case strings.Contains(t, "出库"):
		return "sales_outbound.create"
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
	case "stock.count":
		return "要盘点哪种商品？请按 `商品名 实盘数量` 输入，例如：`可乐 68`。"
	case "stock.adjust":
		return "要调整哪种商品？请按 `商品名 调整数` 输入，例如：`可乐 -5` 或 `可乐 8`。"
	case "stock.query":
		return "库存查询请先使用右侧库存页；聊天查询会在下一轮补齐。"
	default:
		return "你想做什么？可以说：入库 / 出库 / 盘点 / 调整 / 查库存。"
	}
}

func advanceDraft(d Draft, text string) (*Reply, Draft) {
	switch d.Intent {
	case "purchase_inbound.create":
		return advancePurchaseInbound(d, text)
	case "sales_outbound.create":
		return advanceSalesOutbound(d, text)
	case "stock.count":
		return advanceStockCount(d, text)
	case "stock.adjust":
		return advanceStockAdjust(d, text)
	default:
		return &Reply{Type: "INFO", Text: "当前会话还没有可执行的录单流程，请重新开始。"}, d
	}
}

func advancePurchaseInbound(d Draft, text string) (*Reply, Draft) {
	initDraft(&d)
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

func advanceStockCount(d Draft, text string) (*Reply, Draft) {
	initDraft(&d)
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

func toPurchaseLine(item map[string]any) (piUC.LineParam, error) {
	productName, _ := item["product_name"].(string)
	qty, ok := intValue(item["qty"])
	if strings.TrimSpace(productName) == "" {
		return piUC.LineParam{}, errors.New("PRODUCT_REQUIRED")
	}
	if !ok || qty <= 0 {
		return piUC.LineParam{}, errors.New("INVALID_QTY")
	}
	unitPriceCents, _ := intValue(item["unit_price_cents"])
	return piUC.LineParam{ProductName: productName, Qty: qty, UnitPriceCents: unitPriceCents}, nil
}

func toSalesLine(item map[string]any) (soUC.LineParam, error) {
	productName, _ := item["product_name"].(string)
	qty, ok := intValue(item["qty"])
	if strings.TrimSpace(productName) == "" {
		return soUC.LineParam{}, errors.New("PRODUCT_REQUIRED")
	}
	if !ok || qty <= 0 {
		return soUC.LineParam{}, errors.New("INVALID_QTY")
	}
	unitPriceCents, _ := intValue(item["unit_price_cents"])
	return soUC.LineParam{ProductName: productName, Qty: qty, UnitPriceCents: unitPriceCents}, nil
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
