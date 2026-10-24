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

> 阶段：R1/W2；优先级：P0；建议责任：采购后端+QA；初估：L；**状态：PLANNED / NOT_RUN**。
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
5. 增加显示/接口语义：返回已经存在的业务单号、待审核状态或业务冲突，而不是用户无条件再点一次提交。

## 强制回归和失败注入

- [ ] 同一采购提交 20 个并发请求，仅一份有效来源与应付；同 key 不同 payload 应冲突。
- [ ] 驳回/草稿状态不改变库存与应付；审批成功后重复审批无额外动作。
- [ ] 一单多 SKU、税率和金额舍入、退货关联均可用原始单据重算。
- [ ] 模拟业务事务中途失败、commit 后断网，状态可恢复且审计完整。

## 完成判定

- [ ] 至少一套真实数据库+客户端请求的全链路验收脚本存在且结果可复核。
- [ ] 单据、库存与应付恒等式符合 YS-EX-007，异常时无不可恢复脏状态。
- [ ] 外部 API 成功/冲突/待重试响应有固定合同并经前端回归。

## 输出物与兼容决策

- 采购场景故障注入与幂等测试 PR、改动合同/迁移、异常恢复操作说明。

**注意**：不在采购 PR 中重写所有单据和资金模块；支付应付属于经营台账，不是银行付款事实。

> 所有实际结果必须注明 commit、DB 驱动/版本、fixture、断言与日志/SQL 证据、复测人、回滚方案。仅有实现代码或本文档不等于完成。
