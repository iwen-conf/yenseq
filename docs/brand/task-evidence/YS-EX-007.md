# YS-EX-007 · 库存来源与重算夹具证据

- 状态：**REVIEW / PARTIAL**，2026-10-24；不是发布通过或全部库存来源已验。
- 基础：`9622e650423cc6d9c58422af6071e69517cf08c0`，独立分支 `task/YS-EX-007`，工作树 `yenseq-YS-EX-007`；本轮没有生产源码、迁移或依赖变更。
- 环境：Go `go1.27.3 darwin/arm64`；SQLite `3.49.1`，通过现有 `supplychaintest.OpenDB` + 生产 InitSchema/TxManager 创建 UUID 隔离内存库，测试结束关闭连接；不安装/启动本机数据库服务。
- 来源：[任务卡](../tasks/YS-EX-007.md)、[现行模型](../../domain.md)、[实际流程与分支](inventory-flows/FLOW-007-inventory.md)。

## 范围与独立 oracle

新增 [invariants_test.go](../../../backend/internal/usecase/inventory/invariants_test.go)。复用现有 fixture：任务示例的 SKU-001/W1/W2 对应 `SKU-ALPHA` / `wh_a` / `wh_b`，不新建领域标识键；第二商品为现有 SKU-BETA，两门店来自 stores / ActorScope。

主路径全部经过真实 usecase：用合法调整单建期初 A=10/B=7；A 采购 +5（同商品两条合法明细 3+2，同时包含 Beta）、销售 −6、按原销售行退货 +2、实盘 10 产生 −1。A 的 Alpha 最终 10，B 保持 7；Beta 的独立余额与零差异盘点另验。退货保留原销售及新的反向来源，不改写历史。

`inventorySourceSQL` 从本夹具五类来源头/明细中筛选 COMPLETED，派生期望流水；不调用 CurrentOnHand/GetInventory 计算期望。按来源类型/ID/单号/移动类型/仓库/商品/数量/OccurredAt 比较**完整多重集合**，再与手算值和生产 Summary 比较。额外校验每条流水的 StoreID/OrgNodeID 与仓库合同一致。它能识别重复、丢失、串仓、错数量及错来源，不只是 SUM 与 SUM 相等；同商品合法多明细不会被错误去重。

现有 StockMovement 没有来源明细 ID / event 唯一键。多重集合用于核对，不是新增数据库唯一约束，也不能声称解决并发重复审批。

## 来源何时有效（源码合同）

路径以 `backend/internal/usecase/` 为前缀。此表是只读事实，未测条目不因此 PASS。

| 业务来源 | 生效状态 / 动作 | doc_type / movement_type / 数量 | 定位与本轮范围 |
| --- | --- | --- | --- |
| 采购入库 | PENDING_REVIEW → COMPLETED，Approve 同事务落账 | PurchaseInbound / INBOUND_PURCHASE / +Qty | purchaseinbound/main.go:218；夹具已验 |
| 销售出库 | 同上 | SalesOutbound / OUTBOUND_SALE / −Qty | salesoutbound/main.go:198；夹具已验 |
| 采购退货 | 同上，来源采购须 COMPLETED | PurchaseReturn / OUTBOUND_PURCHASE_RETURN / −Qty | purchasereturn/main.go:186；专项运行 NOT_RUN |
| 销售退货 | 同上，来源销售须 COMPLETED | SalesReturn / INBOUND_SALES_RETURN / +Qty | salesreturn/main.go:176；部分退货夹具已验 |
| 盘点 | 同上；审批时读取账面并记录 snapshot/difference；零差异不产流水 | StockCount / COUNT_CORRECTION / CountQty−审批时余额 | stockcount/main.go:143；−1 与零差异已验 |
| 调整 / 期初 | 同上；负调整检查余额 | StockAdjust / ADJUST_UP 或 ADJUST_DOWN / QtyDelta | stockadjust/main.go:151；期初、非法数量、库存不足及回滚已验 |
| 报损 | submitted → approved | StockDamage / STOCK_DAMAGE / 负数量 | stockdamage/main.go:184；专项运行 NOT_RUN |
| 调拨出腿 | shipment Ship：allocating → shipped；父单 fulfilled 前已有效 | StoreTransfer / STORE_TRANSFER_OUT / −round(Quantity) | shipment/main.go:251；专项运行 NOT_RUN |
| 调拨入腿 | shipment Receive：shipped → received；父单 fulfilled | StoreTransfer / STORE_TRANSFER_IN / +round(Quantity) | shipment/main.go:362；专项运行 NOT_RUN |
| 临采采购 | 调用现有采购 CreateDraft / Submit / Approve；不是再加一笔临采库存 | 实际记账归 PurchaseInbound | adhocpurchase/main.go:356；桥接故障 / 重复专项 NOT_RUN |

六类传统单据 DRAFT / PENDING_REVIEW / CANCELED 均不应产有效流水。生产余额直接聚合全部 stock_movements，**没有**来源状态过滤；oracle 检测污染而不隐藏污染。调拨在途只有出腿，不能用父单必须 fulfilled 的统一过滤漏算。六类的时间取单据 OccurredAt，可回填；调拨取实际发运/接收时间。

盘点/调整按 warehouse_id 反查 stores 决定门店/组织；其余传统单据沿用来源头 scope。Summary 只取 actor 当前第一个可用仓库，不代表所有仓合计。数量和金额/成本不是同一不变量：本轮不验证成本结转、金额溢出、税率或舍入，不能将零成本调整解释为完整估值。

## 真实执行结果

全部日志保存在本地 `.arc/artifacts/inventory-invariants/`，不提交日志。测试代码与元数据指纹见该目录 `verification.json`。

| Claim / 用例 | 结果与 oracle |
| --- | --- |
| INV-01 `TestInventorySourceRecomputation` | PASS：五类来源多重集合、每步手算余额、两商品多明细、销退保留来源、盘点 snapshot=11/delta=−1，另一行零差异 |
| INV-02 同一测试的状态分支 | PASS：草稿/待审不入账；已完成采购/销售/销退/盘点重审批拒绝，完成采购不能取消，已取消调整不能批准；来源与余额仍一致 |
| INV-03 同一测试及 `TestInventoryQuantityBoundaries` | PASS：两仓/两门店隔离、空仓/空scope、商品停用仍可追溯；零调整与负实盘无半来源；余额不足不入账。跨日截止断言只针对离线 oracle，当前 Summary 无截止查询参数 |
| INV-04 `TestInventoryApprovalRollbackAndRecovery` | PASS：按实际明细顺序在末行触发 SQLite 1811；errors.As 确认触发器错误，EXISTS 守卫要求之前已有同单流水。故障后库存/账本/完成审计均无部分写入，来源仍 PENDING_REVIEW；移除故障后重试仅两条有效流水 |
| INV-05 `TestInventoryOracleDetectsCorruption` | PASS：比较器拒绝重复、丢失、错量、错仓、错来源五种已知坏输入 |
| INV-06 `TestInventoryQuantityBoundaries` | PASS：合法 +1 待审单在另一仓 scope 下审批拒绝，完整来源前后相等、全局审计数量不变，流水/余额重算不变 |

执行命令：

```bash
cd backend
go test ./internal/usecase/inventory ./internal/usecase/stockcount ./internal/usecase/stockadjust -count=1 -v
go test ./... -count=1
go test -race ./internal/usecase/inventory -run '^TestInventory' -count=1
```

以上最终候选均 exit 0，日志分别为 `logs/focused-final.txt`、`logs/backend-all.txt`、`logs/inventory-race.txt`。race 仅检查 Go 数据竞争，不能替代数据库并发一次记账证明。

敏感性实测：临时 detached 工作树中，移除 GetInventory 仓库过滤 → TestInventorySourceRecomputation 在 `warehouse leak` 断言失败；单独跳过 StockAdjust.Approve 的仓库检查 → TestInventoryQuantityBoundaries 在 `foreign warehouse approval accepted` 断言失败。两次都是 assertion-kind，exit 1，非编译/环境错误。临时工作树已移除，正式生产源码未改。这是检测能力校准，不是声称生产当前存在这两项已复现漏洞。

`flow_ledger.py check .../inventory-flows --json`：exit 0，1 个流、6 分支设计/绑定/执行，0 errors。独立只读代理复核指出的随机故障顺序和跨仓零副作用证据缺口已修正，并增加类型化触发器错误断言；代理不代签真实 PG 或发布。

## 未验证与后续

- NOT_RUN：同一来源并发审批、不同幂等 payload、提交结果未知。六类状态预检在事务外，仓储 Update 无状态 CAS；这是 YS-EX-008 等后续修复需验证的风险，顺序重试 PASS 不解锁此项。
- NOT_RUN：真实 PostgreSQL。未绑定该项目独立测试实例，禁止起本机服务器；下一阶段在项目明确的远程隔离实例上通过真实 PG 适配器运行同样 fixture/断言，再做 barrier 并发、写后失败、重启重算并保存 DB 版本/锁/SQL 证据。当前测试绑定为 SQLite，不能换 DSN 就宣称已支持 PG。
- NOT_RUN：采购退货、报损、临采桥接、调拨的独立 oracle/故障/并发运行；全量测试绿色只说明现有套件未回归，不填充这些证据缺口。
- NOT_RUN：HTTP / Web / 小程序端到端、真实客户历史、生产修复/迁移、恢复和正式发布；本轮没有上述目标的运行证据。
- 兼容/回滚：没有运行时或 schema 变化；回退本次新增测试与文档即可。没有重算/修正任何生产历史，未提交、推送或部署。

下一 owner：`arc-code` 在 YS-EX-008 先强制交错复现采购审批重复来源，再按共享不变量调查同类路径；范围扩展必须写影响面，不在采购任务中顺便重写所有库存。`arc-verify` 继续绑定上述未验证来源和真实数据库证据。
