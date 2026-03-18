package conversation

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"cloudpsi-backend/internal/usecase/purchaseinbound"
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
	purchaseInbound purchaseinbound.Contract
}

func NewService(purchaseInbound purchaseinbound.Contract) Contract {
	return &Service{sessions: map[string]*session{}, purchaseInbound: purchaseInbound}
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
		return &Reply{Type: "QUESTION", Text: "你想做什么？可以说：入库 / 出库 / 盘点 / 查库存。"}, &Draft{Intent: "", Slots: map[string]any{}}, nil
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
			return &Reply{Type: "QUESTION", Text: "我没理解你的意图。你可以说：入库 / 出库 / 盘点 / 查库存。"}, &d, nil
		}
		if d.Intent == "purchase_inbound.create" {
			return &Reply{Type: "QUESTION", Text: "要入库哪些商品？请按 `商品名 数量 单价` 输入，例如：`可乐 24 3.2`。"}, &d, nil
		}
		return &Reply{Type: "INFO", Text: "该意图的对话流程 MVP 还未实现，请先用“入库”。"}, &d, nil
	}

	reply, updated := advancePurchaseInbound(ss.Draft, text)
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

	if draft.Intent != "purchase_inbound.create" {
		return nil, errors.New("UNSUPPORTED_INTENT")
	}
	supplierName, _ := draft.Slots["supplier_name"].(string)
	if strings.TrimSpace(supplierName) == "" {
		return nil, errors.New("SUPPLIER_REQUIRED")
	}
	if len(draft.Lines) == 0 {
		return nil, errors.New("LINES_REQUIRED")
	}

	lines := make([]purchaseinbound.LineParam, 0, len(draft.Lines))
	for _, ln := range draft.Lines {
		productName, _ := ln["product_name"].(string)
		qty, _ := ln["qty"].(int64)
		if qty == 0 {
			// backward compatibility: if parsed as float64
			if f, ok := ln["qty"].(float64); ok {
				qty = int64(f)
			}
		}
		unitPriceCents, _ := ln["unit_price_cents"].(int64)
		if unitPriceCents == 0 {
			if f, ok := ln["unit_price_cents"].(float64); ok {
				unitPriceCents = int64(f)
			}
		}
		lines = append(lines, purchaseinbound.LineParam{
			ProductName:    strings.TrimSpace(productName),
			Qty:            qty,
			UnitPriceCents: unitPriceCents,
		})
	}

	if s.purchaseInbound == nil {
		return nil, errors.New("PURCHASE_INBOUND_DISABLED")
	}
	doc, err := s.purchaseInbound.CreateDraft(ctx, purchaseinbound.CreateDraftParams{
		CreatedBy:    userID,
		SupplierName: supplierName,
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

	s.mu.Lock()
	ss = s.sessions[conversationID]
	if ss != nil {
		ss.Status = "committed"
		ss.UpdatedAt = time.Now().UTC()
	}
	s.mu.Unlock()

	return &CommitResult{DocNo: doc.No}, nil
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

func classifyIntent(text string) string {
	t := strings.ToLower(text)
	if strings.Contains(t, "入库") {
		return "purchase_inbound.create"
	}
	if strings.Contains(t, "出库") {
		return "sales_outbound.create"
	}
	if strings.Contains(t, "盘点") {
		return "stock.count"
	}
	if strings.Contains(t, "查") || strings.Contains(t, "库存") {
		return "stock.query"
	}
	return ""
}

func advancePurchaseInbound(d Draft, text string) (*Reply, Draft) {
	intent := d.Intent
	if intent != "purchase_inbound.create" {
		return &Reply{Type: "INFO", Text: "当前仅支持入库对话，请重新开始会话。"}, d
	}

	if d.Slots == nil {
		d.Slots = map[string]any{}
	}
	if d.Lines == nil {
		d.Lines = []map[string]any{}
	}

	if len(d.Lines) == 0 {
		line, ok := parseLine(text)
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
		return &Reply{Type: "CONFIRM", Text: "信息已齐，是否确认生成采购入库单？请回复：确认 / 取消。"}, d
	}

	return &Reply{Type: "CONFIRM", Text: "请回复：确认 / 取消。"}, d
}

func parseLine(text string) (map[string]any, bool) {
	parts := strings.Fields(strings.ReplaceAll(text, "，", " "))
	if len(parts) < 2 {
		return nil, false
	}
	productName := strings.TrimSpace(parts[0])
	if productName == "" {
		return nil, false
	}
	qty, ok := parseInt64(parts[1])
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
		"product_name":      productName,
		"qty":               qty,
		"unit_price_cents":  unitPriceCents,
		"unit_price_input":  partsValue(parts, 2),
		"line_source_input": text,
	}, true
}

func partsValue(parts []string, idx int) string {
	if idx < 0 || idx >= len(parts) {
		return ""
	}
	return parts[idx]
}

func parseMoneyToCents(s string) (int64, bool) {
	s = strings.TrimSpace(strings.TrimPrefix(s, "¥"))
	if s == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	if f < 0 {
		return 0, false
	}
	return int64(f * 100), true
}

func parseInt64(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	var n int64
	for i, r := range s {
		if r < '0' || r > '9' {
			if i == 0 && r == '+' {
				continue
			}
			return 0, false
		}
		n = n*10 + int64(r-'0')
	}
	return n, true
}
