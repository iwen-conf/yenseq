# Implementation Plan

- task_name: purchase-inbound-mvp
- generated_at: 2026-03-12T06:36:46.255815+00:00

## Goal
- 实现“采购入库闭环”（最简 MVP）：创建采购入库单 → 生成库存流水 → 库存查询可对账。
- 将对话接口的 `commit` 从“仅返回单号”升级为“真实落库并返回单号”。

## Scope
- 后端：新增 `Warehouse/Product/Supplier/PurchaseInbound/StockMovement` 等实体与仓库实现；新增/完善 usecase 与 REST API。
- 前端：保持现有聊天联调页为主，可选增加“库存查询”按钮与展示。
- 不做：销售出库、盘点调整、成本估值、复杂权限。

## Steps
1. 定义并迁移数据模型（AutoMigrate）
2. 实现主数据最小接口（商品/供应商/仓库）与自动建档（按 name upsert）
3. 实现采购入库用例（create/confirm 或 create-complete），落库并写入 StockMovement
4. 实现库存查询（按商品汇总 on_hand）与流水查询（StockMovement list）
5. 对话 commit 调用采购入库用例，完成真实落账
6. 验证构建与基本请求路径，输出交付报告

## Risks
- 并发与幂等：commit 目前未实现强幂等键，重试可能重复入账；MVP 先通过 UI/提示规避，后续补齐。
- 以流水汇总库存的查询在数据量大时需索引/物化；MVP SQLite 单机可接受。

## Rollback
- 本次主要是新增表与代码；回滚策略：
  - 代码回滚：`git revert` 本次提交（或重置到上一版本）
  - 数据回滚：删除测试数据库文件（MVP SQLite 文件模式）

## Verification Plan
- `cd backend && gofmt -w . && go test ./... && go build ./...`
- `cd ui && npm run build`
- `sh build.sh`（产出 dist/backend + dist/web）
