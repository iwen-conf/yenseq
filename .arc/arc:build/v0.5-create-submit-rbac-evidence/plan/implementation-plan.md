# Implementation Plan

- task_name: v0.5-create-submit-rbac-evidence
- generated_at: 2026-03-23T16:16:00+08:00

## Goal

- 为录单、提交、作废三条分离权限补齐真实端到端证据。
- 让控制台矩阵的差异化权限具备可演示、可回归的证明。

## Scope

- 新增 warehouse clerk 录单被禁的 E2E。
- 新增 seller 提交被禁的 E2E。
- 保留并验证 admin 作废被禁的 E2E。

## Steps

1. 新增基于控制台矩阵的三条权限分离 E2E。
2. 确认前端按钮和后端 API 都同步受限。
3. 执行 `make verify`。

## Risks

- 若页面断言只看文案，容易命中控制台表头或其他同名文本。
- 若只验证按钮消失而不验证 API 403，证据链不完整。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 测试回滚：移除新增 E2E 用例。
- 文档回滚：从任务清单和 arc 交付物移除本轮描述。

## Verification Plan

- `cd ui && npm run test:e2e -- -g "admin console can disable admin document cancellation end to end|admin console can disable warehouse clerk document creation end to end|admin console can disable seller document submit end to end"`
- `make verify`
