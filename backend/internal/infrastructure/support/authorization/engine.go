package authorization

type Engine interface {
	AddPolicy(subject, orgNodeID, resource, action, effect string) error
	RemovePolicy(subject, orgNodeID, resource, action, effect string) error
	Enforce(subject, orgNodeID, resource, action string) (bool, error)
	Policies() [][]string
}
