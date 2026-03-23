# Implementation Plan

- task_name: v0.5-settlement-attachments
- generated_at: 2026-03-23T13:36:00+08:00

## Goal

- 为收款 / 付款登记补齐凭证附件录入与展示。
- 让附件信息进入事务写链路和审计摘要，增强对账与追溯说服力。

## Scope

- 后端新增结算交易附件字段，并在幂等校验中纳入附件内容。
- 前端结算页新增多行附件录入和流水展示。
- 自动化覆盖收款 / 付款附件录入、审计摘要和页面展示。

## Steps

1. 扩展结算交易实体和用例参数，支持附件数组落库。
2. 扩展结算写接口和审计 detail，记录附件数量。
3. 在结算页新增凭证附件输入、保存成功提示和流水展示。
4. 补齐 Go / Vitest / Playwright 回归并执行 `make verify`。

## Risks

- 若附件内容不参与幂等判断，重复请求会出现语义不一致。
- 若页面只支持备注不支持附件展示，审核链路仍然缺少证据感。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除结算交易附件字段和结算页附件输入区。
- 文档回滚：从任务记录和 arc 交付物中移除本轮附件能力描述。

## Verification Plan

- `cd backend && go test ./internal/usecase/shared ./internal/interfaces/rest/controllers ./internal/usecase/settlement`
- `cd ui && npm test -- src/workspace/hooks/useSettlementWorkspace.test.tsx src/workspace/pages.test.tsx src/workspace/helpers.test.ts`
- `cd ui && npm run test:e2e -- -g "create sales outbound and register receipt|register payable payment for supplier ledger"`
- `make verify`
