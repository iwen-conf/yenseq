package conversation

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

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
	mu       sync.Mutex
	sessions map[string]*session
}

func NewService() Contract {
	return &Service{sessions: map[string]*session{}}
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
	_ = ctx
	if userID == "" {
		return nil, errors.New("MISSING_USER")
	}
	if conversationID == "" {
		return nil, errors.New("MISSING_CONVERSATION_ID")
	}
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
	ss.Status = "committed"
	ss.UpdatedAt = time.Now().UTC()
	s.mu.Unlock()

	docNo := "PI-" + time.Now().UTC().Format("20060102") + "-" + strings.ToUpper(uuid.NewString()[:4])
	return &CommitResult{DocNo: docNo}, nil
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
	qty, err := strconv.ParseFloat(parts[1], 64)
	if err != nil || qty <= 0 {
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
