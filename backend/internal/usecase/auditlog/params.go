package auditlog

type ListParams struct {
	DocType string
	DocID   string
	ActorID string
	Limit   int
}
