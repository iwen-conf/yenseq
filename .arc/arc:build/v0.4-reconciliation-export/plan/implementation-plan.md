# Implementation Plan

- task_name: v0.4-reconciliation-export
- generated_at: 2026-03-23T17:40:00+08:00

## Goal

- 为结算页新增客户 / 供应商对账单 Excel 导出能力。
- 保持现有结算与摘要逻辑兼容，同时把汇总口径补成更适合正式对账单的结构。

## Scope

- 扩展结算摘要结构，输出应收、应付、净未结等字段。
- 新增两个下载端点，返回 `.xlsx` 文件。
- 前端结算页接入导出按钮。
- 增加控制器测试、前端单测和下载 E2E。

## Steps

1. 扩展 `CounterpartySummary` 的方向拆分字段。
2. 新增导出控制器与路由，生成 Excel 工作簿。
3. 前端增加下载 API、Hook 和按钮入口。
4. 增补单测、E2E 和发布说明。
5. 执行 `make verify`。

## Risks

- Excel 文件生成依赖新库 `excelize`，需要确认 API 与现有 Go 版本兼容。
- 汇总口径如果只给总额，不拆应收 / 应付，会让正式对账单失真。
- 浏览器下载链路既涉及前端按钮，也涉及响应头，缺少 E2E 时容易漏问题。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 依赖回滚：移除 `excelize` 相关代码和 `go.mod` 依赖。
- 功能回滚：撤掉结算页导出按钮，保留原有查询与登记能力。

## Verification Plan

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
