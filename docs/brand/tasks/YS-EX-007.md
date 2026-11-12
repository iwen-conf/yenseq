# YS-EX-007 · 库存流水/余额/来源不变量与可重算测试夹具

> 本轮交付：[SQLite 重算夹具与实际证据](../task-evidence/YS-EX-007.md)、[业务流与分支](../task-evidence/inventory-flows/README.md)。库存来源/余额、故障回滚与跨仓零副作用已验；并发、真实 PG 与其余来源专项未验。

## 0. 直接照做：执行指令

先读 [统一执行手册](../17-no-questions-execution-handbook.md)，使用独立 `task/YS-EX-007` 分支和隔离数据库。**不要询问常规工程细节、不要触碰生产。**

**① 定位代码，仓库根目录：**
```bash
arc-idx search 'f:backend/internal/usecase/inventory|backend/internal/domain/entities StockMovement|QtyDelta|WarehouseID|ProductID' --format ai-md --context 2
```

**② 先写测试（RED）：** 在隔离测试库建立 SKU-001×W1 期初10、采购+5、销售-6、销售退货+2、盘亏-1，期望最终10；W2 初始7且不受影响。先写库存来源流水的独立重算测试。

**③ 最小修改：** 在现有 inventory/stockcount/stockadjust 测试补来源状态过滤、重复来源拒绝、跨仓隔离、历史可追溯断言。仅在可复现失效时修事务/来源唯一约束，不重写全部库存。

**④ 运行（每条记录实际结果）：**
```bash
(cd backend && go test ./internal/usecase/inventory ./internal/usecase/stockcount ./internal/usecase/stockadjust -count=1)
(cd backend && go test ./... -count=1)
```

**⑤ 验收期望：** W1 最终10，W2仍7；一个有效业务动作只能影响库存一次，金额和数量来源可重算。

**⑥ 意外/阻断默认处理：** 若已有库存计算与预期口径不同，先保留现有规则与真实结果，补 ADR，不允许直接改生产历史流水。 文件改名用 `git ls-files | rg '关键词'` 找现有入口。缺真实数据库或客户授权时完成离线部分，将剩余标为 BLOCKED，不报 PASS。

**⑦ PR 必填：** 改动文件、RED/GREEN、DB 版本、HTTP/SQL 断言、兼容迁移与回滚、独立复验人。未执行测试一律 NOT_RUN，不能标 DONE。

---

> 阶段：R1/W2；优先级：P0；建议责任：领域后端+QA；初估：M；**状态：REVIEW / PARTIAL**（2026-10-24，SQLite 验证切片通过，未关闭完整验收）。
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
- [x] SQLite 两仓同 SKU 独立计算，跨仓拒绝后来源/流水/审计不变；见 TestInventorySourceRecomputation / TestInventoryQuantityBoundaries 与本轮证据。
- [ ] 撤销/退货/盘点使用合法反向流水，已记账历史保留可追溯。
- [ ] 空仓、停用商品、数量边界及离线跨日截止已验；金额/溢出与所有来源边界仍 NOT_RUN，详见证据。

## 完成判定

- [ ] 库存余额 Oracle 可在现有 SQLite fixture 运行，真实 PostgreSQL 环境计划明确。
- [x] 已核对采购/销售/退货/盘点/调整/报损/调拨/临采来源的记账合同，见本轮证据“来源何时有效”；源码合同不等于各来源运行通过。
- [x] 测试错误输出来源类型/ID/单号、仓库、商品、数量、时间的期望/实际多重集合；坏输入自检和两次 assertion-kind mutation RED 已验，日志见本轮证据。

## 输出物与兼容决策

- 库存不变量及来源唯一规则说明、固定 SQL/fixtures、`inventory` 集成/性质测试 PR。
- 当前无法验证的多门店/成本算法单列缺口，不假设已经实现。

**注意**：未确定期初/退货状态规则前不能硬写 SQL 为生产事实；不要把简单 SUM 结果称为完整成本结转。

> 所有实际结果必须注明 commit、DB 驱动/版本、fixture、断言与日志/SQL 证据、复测人、回滚方案。仅有实现代码或本文档不等于完成。

## 本轮执行与剩余门禁

- 环境：Go 1.27.3，SQLite 3.49.1，复用 UUID 隔离 supplychaintest fixture，未修改生产源码/迁移/依赖；D3，原因是来源/状态/仓库/历史时间共用一个库存不变量。
- `go test ./internal/usecase/inventory ./internal/usecase/stockcount ./internal/usecase/stockadjust -count=1 -v`、`go test ./... -count=1`、`go test -race ./internal/usecase/inventory -run '^TestInventory' -count=1`：最终候选均 PASS。
- 新增四个库存测试；独立来源 oracle、手算余额、末行触发器事务回滚/恢复、完整跨仓拒绝快照；flow ledger 1流/6分支、0 errors。详见上方证据，不以此声称完整 E2E。
- NOT_RUN：并发一次记账、提交未知、真实 PG、采购退货/报损/调拨/临采专项、金额与客户端 E2E，原因和远程隔离验证步骤已写入证据。
- 下一步：YS-EX-008 从已可执行的来源/余额 Oracle 开始复现采购并发重复审批；本卡继续 REVIEW，不把真实 PG 或未测来源冒充通过。无运行时改动，回滚只移除新增测试与文档；未提交、推送或发布。
