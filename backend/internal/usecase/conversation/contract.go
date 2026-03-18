package conversation

import "context"

type Contract interface {
	CreateConversation(ctx context.Context, userID string) (*Conversation, error)
	SendMessage(ctx context.Context, userID, conversationID, text string) (*Reply, *Draft, error)
	Commit(ctx context.Context, userID, conversationID string) (*CommitResult, error)
	Cancel(ctx context.Context, userID, conversationID string) error
}

type Conversation struct {
	ID string `json:"id"`
}

type Reply struct {
	Type    string   `json:"type"`
	Text    string   `json:"text"`
	Options []Option `json:"options,omitempty"`
}

type Option struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type Draft struct {
	Intent string                 `json:"intent"`
	Slots  map[string]any         `json:"slots"`
	Lines  []map[string]any       `json:"lines,omitempty"`
	Meta   map[string]interface{} `json:"meta,omitempty"`
}

type CommitResult struct {
	DocType string `json:"doc_type"`
	DocID   string `json:"doc_id"`
	DocNo   string `json:"doc_no"`
	Status  string `json:"status"`
}
