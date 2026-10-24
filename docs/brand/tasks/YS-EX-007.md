# YS-EX-007 · 库存流水/余额/来源不变量与可重算测试夹具

> 阶段：R1/W2；优先级：P0；建议责任：领域后端+QA；初估：M；**状态：PLANNED / NOT_RUN**。
> 依赖：无；与 YS-EX-028 用户研究并行；[总台账](../16-execution-task-register.md) · [正确性实施设计](../12-security-data-integrity-plan.md) · [发布质量门](../14-quality-operations-release-plan.md)。

## 目标与现有情况

已有 StockMovement（WarehouseID、ProductID、QtyDelta、DocType/DocID、OccurredAt），采购/销售/盘点等用例。缺的是按商品/仓库/范围可独立证明余额等于有效来源流水、能识别重复入账的标准测试数据。此任务先建立**Oracle/测试基线**，不是重写库存模型。

## 建议读取/修改的位置

- [`backend/internal/domain/entities/stock_movement.go`](../../../backend/internal/domain/entities/stock_movement.go)
- [`backend/internal/usecase/inventory/main.go`](../../../backend/internal/usecase/inventory/main.go)
- [`backend/internal/usecase/purchaseinbound/main.go`](../../../backend/internal/usecase/purchaseinbound/main.go)
- [`backend/internal/usecase/stockcount/main.go`](../../../backend/internal/usecase/stockcount/main.go)
- [`backend/internal/infrastructure/gateways/persistence/sqlite/schema.go`](../../../backend/internal/infrastructure/gateways/persistence/sqlite/schema.go)

> 路径是源码核查入口，不代表全部代码都需要修改，执行前核对 Contract、Repo 以及真实部署版本。

## 详细实施步骤

1. 盘点实际库存余额计算 SQL/缓存路径，列出入/出库、报损、盘点、退货、调拨的有效状态与库存生效时点。
2. 以 SKU×WarehouseID×Store/Org Scope×截止时间为计数维度，写出 `期初+有效 QtyDelta = 当前余额` 不变量；若系统维护库存快照，需要定义与流水的校核方式。
3. 建立固定 fixture（2 SKU、2 仓、2 门店）含采购10、销售6、退货2、盘盈/盘亏、同动作重复请求和跨门店查询；保存预期库存 SQL 结果。
4. 定义来源唯一业务身份：doc_type + doc_id + item_id + movement_event/方向；注意一张单多条明细/调拨出入两腿不能被错误去重。
5. 在业务 E2E 里加入独立 `recompute` 校验，生成不一致时按 SKU/仓库/来源分类的安全差异报告。

## 强制回归和失败注入

- [ ] 相同来源业务动作重复提交不应生成重复有效流水；不同合法明细不能被误判。
- [ ] 两个仓库同 SKU 独立计算，不因查询缺少 scope 产生虚假余额。
- [ ] 撤销/退货/盘点使用合法反向流水，已记账历史保留可追溯。
- [ ] 空仓、停用商品、金额字段/数量边界和跨日截止时点都有数据断言。

## 完成判定

- [ ] 库存余额 Oracle 可在现有 SQLite fixture 运行，真实 PostgreSQL 环境计划明确。
- [ ] 每类业务动作有“何时记账、哪些数据算有效”的合同表。
- [ ] 差异出现时能输出最小业务来源及失败 case ID，而不只显示布尔失败。

## 输出物与兼容决策

- 库存不变量及来源唯一规则说明、固定 SQL/fixtures、`inventory` 集成/性质测试 PR。
- 当前无法验证的多门店/成本算法单列缺口，不假设已经实现。

**注意**：未确定期初/退货状态规则前不能硬写 SQL 为生产事实；不要把简单 SUM 结果称为完整成本结转。

> 所有实际结果必须注明 commit、DB 驱动/版本、fixture、断言与日志/SQL 证据、复测人、回滚方案。仅有实现代码或本文档不等于完成。
