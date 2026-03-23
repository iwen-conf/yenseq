# Implementation Brief: v0.5-settlement-attachments

- generated_at: 2026-03-23T13:36:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户持续要求“继续”，当前阶段继续补齐结算闭环中的凭证附件能力。
- notes:
  - 结算模块已支持应收 / 应付台账、收款 / 付款登记和对账导出。
  - 当前缺口是收付款流水缺少凭证附件，审计说服力不足。
  - 这轮目标是补齐附件录入、落库、展示、审计和自动化验证。
- scope_hint:
  - 后端：`settlement_transaction` 实体、结算 controller / service / shared
  - 前端：`ui/src/api.ts`、`useSettlementWorkspace`、`SettlementPage`
  - 验证：Go 单测、Vitest、Playwright、`make verify`
