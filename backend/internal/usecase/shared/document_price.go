package shared

import (
	"errors"
	"strings"
)

func ResolveDocumentUnitPrice(settings *AdminConsoleSettings, role, capability string, requestedCents, defaultCents int64) (int64, error) {
	// 1. 调用“errors.New”校验“shared.ResolveDocumentUnitPrice”的业务前置条件或分支条件
	if requestedCents < 0 {
		return 0, errors.New("INVALID_UNIT_PRICE")
	}
	// 2. 调用“strings.TrimSpace”校验“shared.ResolveDocumentUnitPrice”的业务前置条件或分支条件
	if role = strings.TrimSpace(role); role == "" || settings == nil {
		return requestedCents, nil
	}
	// 3. 在“shared.ResolveDocumentUnitPrice”中校验业务分支条件
	if defaultCents < 0 {
		defaultCents = 0
	}
	// 4. 调用“HasAdminConsolePermission”校验“shared.ResolveDocumentUnitPrice”的业务前置条件或分支条件
	if HasAdminConsolePermission(settings, role, capability) {
		return requestedCents, nil
	}
	// 5. 在“shared.ResolveDocumentUnitPrice”中校验业务分支条件
	if requestedCents == 0 || requestedCents == defaultCents {
		return defaultCents, nil
	}
	// 6. 调用“errors.New”生成并返回“shared.ResolveDocumentUnitPrice”的业务处理结果
	return 0, errors.New("FORBIDDEN")
}
