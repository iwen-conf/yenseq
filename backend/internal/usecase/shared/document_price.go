package shared

import (
	"errors"
	"strings"
)

func ResolveDocumentUnitPrice(settings *AdminConsoleSettings, role, capability string, requestedCents, defaultCents int64) (int64, error) {
	if requestedCents < 0 {
		return 0, errors.New("INVALID_UNIT_PRICE")
	}
	if role = strings.TrimSpace(role); role == "" || settings == nil {
		return requestedCents, nil
	}
	if defaultCents < 0 {
		defaultCents = 0
	}
	if HasAdminConsolePermission(settings, role, capability) {
		return requestedCents, nil
	}
	if requestedCents == 0 || requestedCents == defaultCents {
		return defaultCents, nil
	}
	return 0, errors.New("FORBIDDEN")
}
