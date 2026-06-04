package conversation

import "context"

type Contract interface {
	CreateConversation(ctx context.Context, userID string) (*Conversation, error)
	SendMessage(ctx context.Context, userID, conversationID, text string) (*Reply, *Draft, error)
	Commit(ctx context.Context, userID, conversationID string) (*CommitResult, error)
	Cancel(ctx context.Context, userID, conversationID string) error
}
