package shared

import (
	"errors"
	"strings"

	authdomain "cloudpsi-backend/internal/domain/auth"
)

func EnsureActorRole(actor *authdomain.ActorScope, allowed ...string) error {
	// 1. 调用“errors.New”校验“shared.EnsureActorRole”的业务前置条件或分支条件
	if actor == nil {
		return errors.New("FORBIDDEN")
	}
	// 2. 调用“strings.TrimSpace”获取或更新“shared.EnsureActorRole”的业务数据
	role := strings.TrimSpace(actor.BaseRole)
	// 3. 调用“errors.New”校验“shared.EnsureActorRole”的业务前置条件或分支条件
	if role == "" {
		return errors.New("ROLE_REQUIRED")
	}
	// 4. 调用“strings.TrimSpace”遍历并处理“shared.EnsureActorRole”的业务数据
	for _, item := range allowed {
		if role == strings.TrimSpace(item) {
			return nil
		}
	}
	// 5. 调用“errors.New”生成并返回“shared.EnsureActorRole”的业务处理结果
	return errors.New("FORBIDDEN")
}
