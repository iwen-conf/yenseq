package aiquery

import "context"

type LLMClient interface {
	GenerateSQL(ctx context.Context, question string, schemaHint string) (string, error)
}
