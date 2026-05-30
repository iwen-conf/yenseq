package aiquery

import (
	"context"

	authdomain "cloudpsi-backend/internal/domain/auth"
)

type Contract interface {
	Run(ctx context.Context, actor *authdomain.ActorScope, userID, question string) (*Result, error)
}

type Result struct {
	Question string                   `json:"question"`
	SQL      string                   `json:"sql"`
	Columns  []string                 `json:"columns"`
	Rows     []map[string]interface{} `json:"rows"`
	RowCount int                      `json:"row_count"`
}
