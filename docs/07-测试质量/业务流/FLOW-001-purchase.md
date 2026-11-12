# FLOW-001 采购入库与未知结果恢复

类型：main / exception / recovery；状态 current；源码版本 `9622e650423cc6d9c58422af6071e69517cf08c0` + `task/YS-EX-008` 未提交候选（2026-10-25）。下列文件变化后须重新追踪。

目标：同一采购事实只增加一次库存和应付；失败无部分过账，重试可查询原单。触发者是有对应动态采购权限、仓库范围的用户，测试使用既有 `owner_a` / `owner` fixture。

入口：`backend/internal/interface/restful/router/routes/purchase_inbound.go:11`；Controller `backend/internal/interface/restful/controllers/purchase_inbound.go:13/106/124/141`。Web 入口经 `ui/src/lib/queries/documents.ts:33` 和 `ui/src/lib/api/client.ts:32`。

状态：DRAFT 经 submit 到 PENDING_REVIEW，经 approve 到 COMPLETED；DRAFT/PENDING_REVIEW 可 cancel 到 CANCELED。当前没有采购 reject 端点，未另造驳回分支。

节点源码（`main` = `backend/internal/usecase/purchaseinbound/main.go`）：

- N01 权限/参数/key/仓库范围：Controller 与 main:42/278/294/412，失败在写事务前返回。
- N02 持久幂等查询与指纹：main:109/222/575；创建按用户/key，动作按用户/key绑定单据/动作/指纹，重放返回原单当前数据。
- N03 合法状态与 CAS：main:321/439/539/638，CAS 必须影响恰好一行。
- P1/N04 单次写事务：main:99/325/450/549；创建写单据/行及 created 审计；提交/作废写状态、动作记录、审计；审批还写库存与应付。错误向外传播并回滚。
- 审计：`backend/internal/usecase/shared/documents.go:624`；应付：`backend/internal/usecase/shared/settlement.go:43`。不调用外部付款、队列或网络。
- P2 提交：`backend/internal/infrastructure/gateways/persistence/sqlite/transaction.go:19` 使用 GORM Transaction；PostgreSQL `backend/internal/infrastructure/gateways/persistence/postgres/repository/transaction.go:24` 使用 ReadCommitted，未提供死锁/序列化失败自动重试。
- N05/N06/N07 客户端响应：`ui/src/lib/api/client.ts:32` 只对携 key 的采购 POST 无响应错误重试一次；`ui/src/lib/queries/documents.ts:60` 保留当前 hook 的原内容 key，连续失败显式报错。

```mermaid
flowchart TD
S([start: 用户创建或操作采购单])
S --> N01{身份、范围、参数与 key 合法?}
N01 -->|B01 合法且有权限| N02{已有同 key 持久记录?}
N01 -->|B02 权限或参数不合法| T02([reject: 无业务写入并返回原因])
N02 -->|B01 同 key 同请求| T03([recovery: 返回原单当前数据])
N02 -->|B02 同 key 不同请求| T02
N02 -->|B03 无已有记录| N03{创建或源状态合法且 CAS 赢得状态?}
N03 -->|B01 新草稿或转换合法| P1[tx begin: 状态、动作记录、库存、应付、单据及审计]
N03 -->|B02 终态或并发转换已生效| T02
P1 --> N04{事务内写入全部成功?}
N04 -->|B01 所有写入完成| P2[tx commit: 持久采购事实]
N04 -->|B02 依赖写入返回错误| T04([failure: 回滚并暴露错误，可同 key 重试])
P2 --> N05{浏览器得到响应?}
N05 -->|B01 收到业务结果| T01([normal: 单据状态及账实可查询])
N05 -->|B02 响应丢失或超时| N06{原意图仍在当前 hook?}
N06 -->|B01 当前页面原输入| N07{同 key 有限重试得到结果?}
N06 -->|B02 刷新卸载或修改内容| T06([gap: 原意图未持久化，须先查询原单])
N07 -->|B01 自动或手动重试得到结果| T03
N07 -->|B02 自动重试仍失败| T05([failure: 页面显示错误并保留 key])
```

| 终点 | 结果 | 闭环 | 观测点 |
| --- | --- | --- | --- |
| FLOW-001-T01 | DRAFT/PENDING_REVIEW/COMPLETED/CANCELED，按合法动作查询 | 正常 | SQL 状态、库存、PAYABLE、审计 |
| FLOW-001-T02 | 权限/参数/状态/key 冲突，未重复过账 | 拒绝 | HTTP 400/403/404/409、SQL 前后差异 |
| FLOW-001-T03 | 原单当前数据，副作用不重复 | 恢复 | 单号/key 相同，库存/应付/审计次数 |
| FLOW-001-T04 | 事务回滚，保留失败前状态 | 失败 | SQL 状态、行数、动作记录；解除故障后重试 |
| FLOW-001-T05 | 结果未知，错误显式展示 | 失败 | 网络提示、按钮可再次操作、原 key |
| FLOW-001-T06 | 跨刷新恢复缺口 | 缺口 | 原 key 不持久化，不能承诺无重复创建 |

下表运行证据根目录为 `.arc/artifacts/`。`recovery` 是 `purchase-response-recovery`，`faults` 是 `purchase-fault-matrix`，`pg` 是 `purchase-postgres`。SQLite 与 PG 分别执行真实数据库用例，不能互相继承 PASS。PG 为授权远程 `.60` 的 rootless Podman PostgreSQL 18.6，loopback `25471`、专用 `yenseq_ys008_test` 库；源码为本卡未提交候选，生产主版本未知。

| 分支 | 条件 | 去向 | 闭环 | 风险 | 用例 | 绑定 | 判定 | 证据 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| FLOW-001-N01-B01 | 合法 owner 输入 | N02 | 正常 | High | 采购全链路 | purchase-recovery.spec.ts | PASS | recovery/logs/browser-recovery.txt |
| FLOW-001-N01-B02 | 非法权限/参数 | T02 | 拒绝 | High | 现有权限/参数回归，非本轮故障矩阵 | purchaseinbound/service_test.go、Controller suite | PASS | purchase-posting-integrity/reports/gate-20261025T040846Z.txt |
| FLOW-001-N02-B01 | 同 key 同请求 | T03 | 恢复 | High | 原单恢复、重放；PG 20 同 key 创建 | documents.test.tsx、purchase-recovery.spec.ts、sql_fault_test.go、TestPostgresPurchaseConcurrentCreateAndApprove | PASS | recovery/logs/browser-recovery.txt、faults/logs/sql-faults.txt、pg/logs/green-both-constraints.txt |
| FLOW-001-N02-B02 | 同 key 换 payload | T02 | 拒绝 | High | 409 IDEMPOTENCY_KEY_REUSED | purchase-recovery.spec.ts | PASS | recovery/logs/browser-recovery.txt |
| FLOW-001-N02-B03 | 新 key | N03 | 正常 | High | 新草稿 key 不同 | purchase-recovery.spec.ts | PASS | recovery/logs/browser-recovery.txt |
| FLOW-001-N03-B01 | 合法状态转换 | P1 | 正常 | High | 创建/提交/审核/作废 | purchase-recovery.spec.ts | PASS | recovery/logs/browser-recovery.txt |
| FLOW-001-N03-B02 | 并发审批/旧作废快照 | T02 | 拒绝 | High | SQLite 20 审批与 stale cancel；PG 20 并发审批只过账一次 | concurrency_test.go、TestPostgresPurchaseConcurrentCreateAndApprove | PASS | purchase-posting-integrity/reports/gate-20261025T040846Z.txt、pg/logs/green-both-constraints.txt |
| FLOW-001-N04-B01 | 写入无故障 | P2 | 正常 | High | 库存15、应付5000、唯一来源；PG 创建/审批同样核对 | purchase-recovery.spec.ts、TestPostgresPurchaseConcurrentCreateAndApprove | PASS | recovery/logs/browser-recovery.txt、pg/logs/green-both-constraints.txt |
| FLOW-001-N04-B02 | 状态后、库存后、应付写入、审计前 SQL 失败 | T04 | 失败 | High | SQLite 8 场景；PG 库存/应付/审计 3 处真实触发器故障及同 key 恢复 | sql_fault_test.go、TestPostgresPurchaseSQLFaultsRollbackAndRetry | PASS | faults/logs/sql-faults.txt、pg/logs/green-both-constraints.txt |
| FLOW-001-N05-B01 | 浏览器收到结果 | T01 | 正常 | High | 页面最终已完成/已作废 | purchase-recovery.spec.ts | PASS | recovery/logs/browser-recovery.txt |
| FLOW-001-N05-B02 | 后端提交后响应丢失 | N06 | 恢复 | High | route.fetch 后 connectionreset | purchase-recovery.spec.ts | PASS | recovery/logs/browser-recovery.txt |
| FLOW-001-N06-B01 | 原 hook/input 仍保留 | N07 | 恢复 | High | 创建连续失败两次后点击重试 | purchase-recovery.spec.ts | PASS | recovery/logs/browser-recovery.txt |
| FLOW-001-N06-B02 | 刷新/卸载或改输入 | T06 | 缺口 | High | 需持久原意图或查询原单后恢复 | 无跨刷新绑定 | NOT_RUN (当前 key 只保存在 hook ref) | docs/api.md 恢复边界 |
| FLOW-001-N07-B01 | 同 key 重试成功 | T03 | 恢复 | High | 创建/提交/审核/作废恢复 | purchase-recovery.spec.ts | PASS | recovery/logs/browser-recovery.txt |
| FLOW-001-N07-B02 | 自动重试用尽 | T05 | 失败 | High | 错误展示，按钮恢复，key 保留 | purchase-recovery.spec.ts、documents.test.tsx | PASS | recovery/logs/browser-recovery.txt |

补充数据库证据：`pg/logs/green-both-constraints.txt` 全部通过，含 default/by-ID 初始化的两读屏障、20 并发创建/审批、库存/应付/审计真实故障回滚；`000010` down/up 每步保留旧采购 5000 分和 1 行，恢复后核对 3 个索引；完整 10 个迁移 up/down 与 repository suite 通过。初始化修复为两函数 `ON CONFLICT DO NOTHING` 同时覆盖 id/name 唯一约束并强制重读；空结果分类同时识别 sql/pgx ErrNoRows；补齐 `000008` down 后仍保留回滚至零迁移记录断言。`pg/logs/race-current.txt` 记录采购/shared/Controller race 通过。

SQLite 八场景是审批 before_stock / before_payable / after_payable / before_audit，提交草稿、作废草稿、作废待审的审计故障，以及创建审计故障。`faults/logs/sensitivity-no-transaction.txt` 在临时工作树移除事务后出现目标状态/副作用断言失败，候选正常事务通过；历史失败日志保留。

未解决：生产 PG 主版本未知；死锁/序列化恢复、COMMIT 结果未知、物理 TCP 代理断线、跨刷新恢复、backup/restore 及其他单据完整可靠性未验。上述是采购特定 claims，不是 PG G0–G31 完整放行或生产发布批准。跨刷新恢复前不要盲目新建采购单。完整 Web E2E 尚在修复旧 selector/locator，不能以采购恢复专项通过声称全绿；懒猫升级尚未完成。任务保持 REVIEW / PARTIAL。
