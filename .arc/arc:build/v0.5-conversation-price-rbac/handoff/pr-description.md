# What

- 给 conversation `SendMessage` 注入角色上下文。
- 在采购 / 销售聊天草稿中同步改价权限和默认价回写。
- 修正 chat 提交成功后无审计权限角色的误报刷新。
- 新增 conversation 单测和 chat E2E。

# Why

- 当前采购 / 销售建单页已经按改价权限收敛，但问答录单还存在草稿价格和落库价格不一致的问题。
- 成功提交后额外出现 `FORBIDDEN` 会破坏录单完成感，这里需要一起收口。

# Testing done

- `cd backend && GOCACHE=/tmp/cloudpsi-gocache GOTMPDIR=/tmp/cloudpsi-gotmp go test ./internal/usecase/conversation`
- `cd ui && npx playwright test e2e/smoke.spec.ts --grep "chat price"`
- `make verify`
