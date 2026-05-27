package workflow

import "context"

type AssigneeResolver interface {
	Resolve(ctx context.Context, node NodeDef, inst *Instance) ([]string, error)
}
