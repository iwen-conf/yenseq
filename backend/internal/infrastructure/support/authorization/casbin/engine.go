package casbin

import (
	"strings"
	"sync"

	casbinlib "github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
)

const modelText = `
[request_definition]
r = sub, dom, obj, act

[policy_definition]
p = sub, dom, obj, act, eft

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = (p.sub == "*" || r.sub == p.sub) && (p.dom == "*" || r.dom == p.dom) && (p.obj == "*" || r.obj == p.obj) && (p.act == "*" || r.act == p.act)
`

type Engine struct {
	mu       sync.RWMutex
	enforcer *casbinlib.Enforcer
}

func NewEngine() (*Engine, error) {
	model, err := model.NewModelFromString(modelText)
	if err != nil {
		return nil, err
	}
	enforcer, err := casbinlib.NewEnforcer(model)
	if err != nil {
		return nil, err
	}
	return &Engine{enforcer: enforcer}, nil
}

func (e *Engine) AddPolicy(subject, orgNodeID, resource, action, effect string) error {
	if e == nil || e.enforcer == nil {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()

	_, err := e.enforcer.AddPolicy(normalizePolicyField(subject), normalizePolicyField(orgNodeID), normalizePolicyField(resource), normalizePolicyField(action), normalizeEffect(effect))
	return err
}

func (e *Engine) RemovePolicy(subject, orgNodeID, resource, action, effect string) error {
	if e == nil || e.enforcer == nil {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()

	_, err := e.enforcer.RemovePolicy(normalizePolicyField(subject), normalizePolicyField(orgNodeID), normalizePolicyField(resource), normalizePolicyField(action), normalizeEffect(effect))
	return err
}

func (e *Engine) Enforce(subject, orgNodeID, resource, action string) (bool, error) {
	if e == nil || e.enforcer == nil {
		return false, nil
	}
	e.mu.RLock()
	defer e.mu.RUnlock()

	return e.enforcer.Enforce(normalizePolicyField(subject), normalizePolicyField(orgNodeID), normalizePolicyField(resource), normalizePolicyField(action))
}

func (e *Engine) Policies() [][]string {
	if e == nil || e.enforcer == nil {
		return nil
	}
	e.mu.RLock()
	defer e.mu.RUnlock()

	policies, _ := e.enforcer.GetPolicy()
	return policies
}

func normalizePolicyField(value string) string {
	if v := strings.TrimSpace(value); v != "" {
		return v
	}
	return "*"
}

func normalizeEffect(value string) string {
	if v := strings.TrimSpace(value); v != "" {
		return v
	}
	return "allow"
}
