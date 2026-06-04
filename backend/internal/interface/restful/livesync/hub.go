package livesync

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
)

const serverSource = "server"

type Event struct {
	ID     string   `json:"id"`
	Source string   `json:"source"`
	Scopes []string `json:"scopes"`
	At     int64    `json:"at"`
}

type Bus interface {
	Subscribe(ctx context.Context) (<-chan Event, func())
	Publish(scopes ...string)
}

type Hub struct {
	mu          sync.RWMutex
	nextID      int64
	subscribers map[int64]chan Event
}

var _ Bus = (*Hub)(nil)

func NewHub() *Hub {
	return &Hub{
		subscribers: make(map[int64]chan Event),
	}
}

func (h *Hub) Subscribe(ctx context.Context) (<-chan Event, func()) {
	if h == nil {
		ch := make(chan Event)
		close(ch)
		return ch, func() {}
	}

	ch := make(chan Event, 16)

	h.mu.Lock()
	id := h.nextID
	h.nextID++
	h.subscribers[id] = ch
	h.mu.Unlock()

	var once sync.Once
	unsubscribe := func() {
		once.Do(func() {
			h.mu.Lock()
			delete(h.subscribers, id)
			h.mu.Unlock()
		})
	}

	if ctx != nil {
		go func() {
			<-ctx.Done()
			unsubscribe()
		}()
	}

	return ch, unsubscribe
}

func (h *Hub) Publish(scopes ...string) {
	if h == nil {
		return
	}

	unique := normalizeScopes(scopes)
	if len(unique) == 0 {
		return
	}

	event := Event{
		ID:     uuid.NewString(),
		Source: serverSource,
		Scopes: unique,
		At:     time.Now().UTC().UnixMilli(),
	}

	h.dispatch(event)
}

func (h *Hub) dispatch(event Event) {
	if h == nil {
		return
	}

	h.mu.RLock()
	subscribers := make([]chan Event, 0, len(h.subscribers))
	for _, ch := range h.subscribers {
		subscribers = append(subscribers, ch)
	}
	h.mu.RUnlock()

	for _, ch := range subscribers {
		select {
		case ch <- event:
		default:
		}
	}
}

func normalizeScopes(scopes []string) []string {
	seen := make(map[string]struct{}, len(scopes))
	items := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		if scope == "" {
			continue
		}
		if _, ok := seen[scope]; ok {
			continue
		}
		seen[scope] = struct{}{}
		items = append(items, scope)
	}
	return items
}
