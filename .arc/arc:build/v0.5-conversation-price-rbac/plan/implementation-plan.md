# Implementation Plan

- task_name: v0.5-conversation-price-rbac
- generated_at: 2026-03-23T18:05:00+08:00

## Goal

- 让采购 / 销售问答草稿在无改价权限时即时按默认价展示，避免“草稿看到一个价，提交落另一个价”。

## Scope

- `SendMessage` 传递 actor role 上下文。
- 对采购 / 销售草稿明细做价格权限归一化。
- 补齐 conversation service 单测和 Playwright chat 证据。

## Steps

1. 在 conversation controller 中把 `user_role` 注入 `SendMessage`。
2. 在 conversation service 中对采购 / 销售草稿行按默认价同步，必要时回写提示文案。
3. 新增 conversation service 测试，覆盖买手 / 销售无改价权限时的草稿单价回写。
4. 新增 chat E2E，覆盖无权限角色在问答录单里输入自定义单价后的草稿与落库结果。
5. 执行局部回归与全量 `make verify`。

## Risks

- 如果草稿回写默认价依赖未建档商品，会出现默认价缺失场景。
- 如果提示文案改动过大，现有 Chat 页断言可能需要同步。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：撤回对 `SendMessage` 的 role 注入和草稿单价同步逻辑。
- 文档回滚：移除本轮 `.arc/arc:build/v0.5-conversation-price-rbac/` 交付物与 `tasks/todo.md` 记录。

## Verification Plan

- `cd backend && go test ./internal/usecase/conversation`
- `cd ui && npx playwright test e2e/smoke.spec.ts --grep "chat price"`
- `make verify`
