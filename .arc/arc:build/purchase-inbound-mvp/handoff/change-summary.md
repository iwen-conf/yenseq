# Change Summary

- task_name: purchase-inbound-mvp
- generated_at: 2026-03-12T06:54:08.293491+00:00

## What Changed
- 新增采购入库、库存流水、主数据（仓库/商品/供应商）实体与迁移
- 新增采购入库用例（MVP：直接落账）
- 新增库存查询与流水查询 API
- 对话 commit 调用采购入库用例完成落账
- UI 增加库存刷新与展示便于验收

## Why
- 按最简 MVP 先跑通“采购入库 -> 库存台账”闭环，确保交互式问答能驱动真实落账

## Validation
- - cd backend && gofmt -w . && go test ./... && go build ./...
- cd ui && npm run build
- sh build.sh

## Next Steps
1. 补齐幂等：commit 与 purchase-inbounds 支持 Idempotency-Key
2. 实现销售出库（含库存不足校验）
3. 补齐盘点/调整单与审计日志
4. UI：草稿结构化编辑面板 + 单据列表/详情页
