# FLOW-007 · 单据记账与余额重算

- 类型：main；revision `9622e650423cc6d9c58422af6071e69517cf08c0` + 新增 `inventory/invariants_test.go`；状态 current。
- 目标：合法业务变化有完整来源；无效动作不写库存；故障回滚后可重试；用户看到的仓库余额与来源一致。
- 触发、参与者：已有 owner 角色、ActorScope 的 StoreIDs / WarehouseIDs；使用 supplychaintest 原有两门店、两商品，不推断新组织键。
- 入口（`backend/internal/usecase/`）：`purchaseinbound/main.go:218`、`salesoutbound/main.go:198`、`salesreturn/main.go:176`、`stockcount/main.go:143`、`stockadjust/main.go:151`；查询 `inventory/main.go:28`。
- 状态：`DRAFT → PENDING_REVIEW → COMPLETED`，完成前可取消为 CANCELED；完成后重复审批 / 取消拒绝。盘点零差异完成但无流水。
- 依赖 / 存储：真实 SQLite 初始化与 GORM TxManager；来源头/明细、stock_movements、audit_logs；采购 / 销售 / 销退还写 settlement_ledgers。无外部 API / 消息队列。

```mermaid
flowchart TD
  S([start: 参与者审批库存单据]) --> N01{角色与仓库范围允许?}
  N01 -->|B01 授权角色且属于可见仓库| P1[读取来源单据与明细]
  N01 -->|B02 角色或仓库拒绝| T01([reject: 无库存写入])
  P1 --> N02{来源状态是否 PENDING_REVIEW?}
  N02 -->|B01 待审批| P2[tx begin: 计算数量并写各行流水]
  N02 -->|B02 草稿已取消或已完成| T01
  P2 --> P3[tx: 写账本及完成状态和审计]
  P3 --> N03{事务所有步骤提交成功?}
  N03 -->|B01 提交成功| P4[按仓库查询余额并独立核对来源多重集合]
  N03 -->|B02 写入失败回滚| T02([failure: 无部分流水且来源保持待审批])
  P4 --> T03([normal: 来源完成且余额可追溯])
```

节点事实：N01 / N02 在上述 Approve 的事务前检查；P2 / P3 是同一 TxManager callback；`sqlite/transaction.go:19` 错误返回使事务回滚。盘点 `stockcount/main.go:179` 在事务内读取当前余额，保存 snapshot/difference；P4 `sqlite/repository/stock_movement_repository.go:92` SUM 全部流水，生产查询没有按来源状态过滤。独立 oracle 从来源头明细派生期望，比较完整多重集合，因此不会用过滤来隐藏幽灵流水。

当前并发边界有缺口：状态预检在事务外、Update 无状态 CAS；本图表示单次尝试，不声称同一业务源并发只生效一次。后续 YS-EX-008 要强制交错验证。提交响应丢失、事务提交结果未知、真实 PG 隔离也未由本夹具证明。

| 终点 | 结果 | 闭环 | 观测点 |
| --- | --- | --- | --- |
| FLOW-007-T01 | 权限 / 状态拒绝，零新流水 | 拒绝 | usecase error + 来源/流水前后不变 |
| FLOW-007-T02 | 第二行插入故障，首行回滚，仍待审批；故障撤销后可完成 | 失败 | DB 流水/账本/完成审计均空，状态 PENDING_REVIEW |
| FLOW-007-T03 | 来源多重集合等于实际流水，余额符合手算 | 正常 | 来源 SQL、实际流水与 Summary 三路断言 |

| 分支 | 条件 | 去向 | 闭环 | 风险 | 用例 | 绑定 | 判定 | 证据 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| FLOW-007-N01-B01 | 有权限且限定仓库 | P1 | 正常 | High | INV-01 / INV-03 | TestInventorySourceRecomputation | PASS | focused-final.txt；主仓最终10、另仓7 |
| FLOW-007-N01-B02 | 跨仓审批拒绝 | T01 | 拒绝 | High | INV-06 | TestInventoryQuantityBoundaries；既有 stockcount/stockadjust 跨仓负例 | PASS | focused-final.txt；新用例独立比较完整来源、审计数量与流水/余额 |
| FLOW-007-N02-B01 | 来源待审批 | P2 | 正常 | High | INV-01 | TestInventorySourceRecomputation | PASS | focused-final.txt；每步独立来源与余额断言 |
| FLOW-007-N02-B02 | 来源已完成或已取消 | T01 | 拒绝 | High | INV-02 | TestInventorySourceRecomputation | PASS | focused-final.txt；重复审批和取消完成单拒绝 |
| FLOW-007-N03-B01 | 全部提交成功 | P4 | 正常 | High | INV-01 / INV-04 | TestInventorySourceRecomputation / TestInventoryApprovalRollbackAndRecovery | PASS | focused-final.txt；回滚后恢复仅两条流水 |
| FLOW-007-N03-B02 | 第二行插入失败 | T02 | 失败 | High | INV-04 | TestInventoryApprovalRollbackAndRecovery | PASS | focused-final.txt；SQLite TEMP trigger + EXISTS 守卫 + errors.As 核对1811；实际生产 TxManager 回滚 |

证据根：`.arc/artifacts/inventory-invariants/logs/`（本地，不提交日志）。维度：A正常、B数量边界、C状态、D事务、G权限适用；E顺序重试已验，E并发与F提交未知 NOT_RUN；H恢复只覆盖故障撤销后的显式重试；没有异步、外部调用、迁移或长连接。

断言来源：任务卡的 W1 `10+5−6+2−1=10`，W2 7；`shared/documents.go:19` 现行状态；`docs/domain.md` 的流水事实源原则。INV-05 `TestInventoryOracleDetectsCorruption` 以重复、丢失、错数量、错仓、错来源的已知坏输入校准比较器。另在临时工作树移除 GetInventory 仓库过滤，`TestInventorySourceRecomputation` 在 `warehouse leak` 断言失败；正式候选恢复后通过。它证明检测能力，不是修复了一个本轮生产缺陷。

独立 oracle 的边界：只覆盖本夹具五类来源；不推导成本估值、不重写历史，不把销售退货抵销为删除原销售流水；截止时间为 OccurredAt，当前 Summary 没有截止参数，跨日断言仅验证离线重算。现有 StockMovement 无 source line ID，完整多重集合保留同商品合法多行；不能凭 doc_type+doc_id+product 去重。
