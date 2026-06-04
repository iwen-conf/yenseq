package shared

import (
	"errors"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
)

func EnsureActorRole(actor *authdomain.ActorScope, allowed ...string) error {
	if actor == nil {
		return errors.New("FORBIDDEN")
	}
	role := strings.TrimSpace(actor.BaseRole)
	if role == "" {
		return errors.New("ROLE_REQUIRED")
	}
	for _, item := range allowed {
		if role == strings.TrimSpace(item) {
			return nil
		}
	}
	return errors.New("FORBIDDEN")
}
