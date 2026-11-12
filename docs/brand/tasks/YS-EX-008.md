# YS-EX-008 · 采购创建、审核、入库、应付的端到端幂等闭环

## 0. 直接照做：执行指令

先读 [统一执行手册](../17-no-questions-execution-handbook.md)，使用独立 `task/YS-EX-008` 分支和隔离数据库。**不要询问常规工程细节、不要触碰生产。**

**① 定位代码，仓库根目录：**
```bash
rg -n 'Create|Approve|txManager|ApplyTransaction|Audit' backend/internal/usecase/purchaseinbound backend/internal/usecase/shared
```

**② 先写测试（RED）：** 准备 W1 期初10，采购5件/5000分。写重复请求20次、审核驳回和业务提交后响应丢失的失败测试。确认合法采购状态机实际名称。

**③ 最小修改：** 如果 RED 证明重复入库或应付，复用现有 TxManager、状态版本检查、来源唯一约束、服务端幂等；要能查询原单号。不要创建第二套采购账本。

**④ 运行（每条记录实际结果）：**
```bash
(cd backend && go test ./internal/usecase/purchaseinbound -count=1)
(cd backend && go test ./... -count=1)
```

**⑤ 验收期望：** 库存最终15，仅一笔对应5000分应付和有效来源；异常重试不二次入账，审核未生效时不改账。

**⑥ 意外/阻断默认处理：** 若没有单独 Approve 状态，按已有状态机转换，不编造额外流程。 文件改名用 `git ls-files | rg '关键词'` 找现有入口。缺真实数据库或客户授权时完成离线部分，将剩余标为 BLOCKED，不报 PASS。

**⑦ PR 必填：** 改动文件、RED/GREEN、DB 版本、HTTP/SQL 断言、兼容迁移与回滚、独立复验人。未执行测试一律 NOT_RUN，不能标 DONE。

---

> 阶段：R1/W2；优先级：P0；建议责任：采购后端+QA；初估：L；**状态：REVIEW / PARTIAL**。
> 依赖：YS-EX-007；[总台账](../16-execution-task-register.md) · [正确性实施设计](../12-security-data-integrity-plan.md) · [发布质量门](../14-quality-operations-release-plan.md)。

## 目标与现有情况

已有 purchaseinbound 用例与 settlement ledger 来源映射，可能存在事务、审核和幂等基础。本任务关注采购业务**完整状态链**和网络未知结果，而非“新增采购功能”。

## 建议读取/修改的位置

- [`backend/internal/usecase/purchaseinbound/main.go`](../../../backend/internal/usecase/purchaseinbound/main.go)
- [`backend/internal/usecase/purchaseinbound/service_test.go`](../../../backend/internal/usecase/purchaseinbound/service_test.go)
- [`backend/internal/usecase/shared/settlement.go`](../../../backend/internal/usecase/shared/settlement.go)
- [`backend/internal/interface/restful/router/routes/purchase_inbound.go`](../../../backend/internal/interface/restful/router/routes/purchase_inbound.go)

> 路径是源码核查入口，不代表全部代码都需要修改，执行前核对 Contract、Repo 以及真实部署版本。

## 详细实施步骤

1. 从 Router/Controller 画出 create→submit→approve/confirm→inbound/post 的实际状态图、请求参数和权限角色。
2. 抽出采购业务不变量：有效入库仅产生一次库存变化；应付来源同一有效采购单且金额、币种、税率一致。
3. 复验当前事务边界与仓储唯一约束，注入“单据已保存/库存未写、库存已写/应付失败、审计失败、响应丢失”故障。
4. 若发现漏洞，只在采购事务/状态转移内加 CAS、来源约束及业务幂等记录；业务状态不允许靠 Controller 层重复重试解决。
5. 增加显示/接口语义：返回已经存在的业务单号、待审核状态或业务冲突，而不是用户无条件再点一次提交。采购创建现已要求 `Idempotency-Key`，同 key 换 payload 返回 `IDEMPOTENCY_KEY_REUSED`。

## 强制回归和失败注入

- [x] 同一采购提交 20 个并发请求，仅一份有效来源与应付；创建同 key 不同 payload 会冲突（`TestCreateDraftRejectsIdempotencyKeyReuse`）。
- [x] 驳回/草稿状态不改变库存与应付；审批成功后重复审批无额外动作（`TestPurchaseConcurrentApprovePostsOnce`、`TestApprovePurchaseInboundHTTPReplaysActionResponse`）。
- [x] 一单多 SKU、税率和金额舍入、退货关联均可用原始单据重算（`TestMultiLineTaxRoundingAndPartialPurchaseReturnReconcilesSource`）。
- [x] 模拟业务事务中途失败时状态、库存、应付和动作记录回滚（`TestPurchaseApproveRollsBackMovementAndActionRecordOnFailure`）。
- [x] commit 后丢弃浏览器响应，当前页面可恢复且审计完整；`purchase-recovery.spec.ts` 覆盖创建连续两次丢响应后的手动重试，以及提交/审核/作废自动恢复，独立 SQL 核对无重复库存、应付和审计。注入发生在 Playwright 浏览器请求边界，真实 TCP 代理断线及跨刷新恢复未验证。

## 完成判定

- [x] 至少一套真实数据库+客户端请求的全链路验收脚本存在且结果可复核。`ui/e2e/purchase-recovery.spec.ts` 使用真实后端、浏览器和 SQLite 文件数据库，覆盖未知结果恢复、409 key 冲突及库存/应付/审计 SQL 断言；并发由后端专项测试覆盖。远程授权 PG18.6 的采购专项、迁移与 repository 验证也已通过，生产版本一致性和完整发布资格另列缺口。
- [ ] 单据、库存与应付恒等式符合 YS-EX-007，异常时无不可恢复脏状态。采购并发、SQLite 八场景故障矩阵、远程 PG18.6 的并发/三处故障/迁移已有证据；COMMIT 未知、物理断线、跨刷新、死锁与备份恢复仍缺证据，不据局部通过关闭全部异常可靠性。
- [x] 外部 API 成功/冲突/待重试响应有固定合同并经前端回归。Controller 幂等响应、14 项客户端专项单测和采购恢复 Playwright 验收通过，合同与恢复边界见 `docs/api.md`。

## 输出物与兼容决策

- 采购场景故障注入与幂等测试 PR、改动合同/迁移、异常恢复操作说明。

本轮执行证据见 [`task-evidence/YS-EX-008.md`](../task-evidence/YS-EX-008.md)。采购创建与提交、审核、作废动作均持久绑定幂等 key，并以状态 CAS 保证副作用只发生一次；当前页面的客户端未知结果恢复已通过专项验收，SQLite 八场景和授权远程 PG18.6 的采购专项已通过，其他单据完整可靠性与剩余发布资格仍待后续阶段。

2026-10-25 复验：后端全量测试、竞态测试、`go vet`，Web lint / 单测（51）/ typecheck / build，以及 SQLite 文件数据库上的 Playwright capture、采购响应恢复专项均通过。补验的远程 PG18.6 覆盖两读屏障、20 并发创建/审批、三处真实 SQL 故障、000010 往返与全项目10迁移及 repository suite；采购/shared/Controller race 通过。物理 TCP 断线、跨刷新恢复、死锁与备份恢复仍未运行，生产 PG 主版本未知，不构成完整 G0–G31 放行。Web 当前51单测、typecheck、lint（0错误/19 warnings）通过，生产构建 E2E 已完成：34 passed / 38 skipped，另3项DEV sandbox测试在开发模式通过；38项历史skip不算PASS。懒猫0.5.5已按用户超限私有安装授权部署，OIDC登录、38页导航、采购草稿作废、重启持久性、云盘保存读回均通过。详见[私有升级验收](../../../.arc/artifacts/lazycat-upgrade/reports/verify.md)；整体仍为PARTIAL。严格门禁与历史失败记录见执行证据。

**注意**：不在采购 PR 中重写所有单据和资金模块；支付应付属于经营台账，不是银行付款事实。

> 所有实际结果必须注明 commit、DB 驱动/版本、fixture、断言与日志/SQL 证据、复测人、回滚方案。仅有实现代码或本文档不等于完成。
