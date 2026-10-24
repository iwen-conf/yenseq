# YS-EX-012 · 调拨单创建→工作流启动的故障注入与原子性 ADR

## 0. 直接照做：零询问施工单

> 执行前读 [手册](../17-no-questions-execution-handbook.md)，使用隔离数据与分支 `task/YS-EX-012`；不对生产跑故障注入。

**① 查当前实现：**
```bash
rg -n 'workflow.Start|docs.Create|func .*Start|txManager' backend/internal/usecase/storetransfer/main.go backend/internal/usecase/workflow/main.go
```

**② 先写失败测试：** 调拨单 A仓→B仓 5件，故障注入 `workflow.Start` 失败与写任务中途失败，记录业务单与工作流是否一致。

**③ 做最小修复：** 先测试证明是否已有共同事务；真实存在孤儿时，优先复用同 DB 事务，不能同事务时设计 durable intent/outbox+幂等重试和人工可见的修复状态。

**④ 依次执行并记录真实退出码：**
```bash
(cd backend && go test ./internal/usecase/storetransfer ./internal/usecase/workflow -count=1)
(cd backend && go test ./... -count=1)
```

**⑤ 正确结果：** 事务失败可回滚或有持久恢复任务；同意图不会产生第二条有效审批流，审批审计不丢。

**⑥ 异常默认处理：** 若当前已有事务保护，保留实现并提交可靠故障注入证明，不为追求架构新奇新建队列。 文件改名用 `git ls-files | rg 关键词` 查当前调用链，环境缺失记录 NOT_RUN/BLOCKED，不反复追问。

**⑦ 提交**：PR 必须包含当前 SHA、失败及修复前后日志、DB版本、独立 SQL/HTTP 断言、回滚和审阅人；仅修复了代码不标 DONE。

---

> 阶段：R1/W4；优先级：P0；建议责任：工作流/持久化后端；初估：M（先诊断再实现）；**状态：PLANNED / NOT_RUN**。
> 依赖：YS-EX-007；[总台账](../16-execution-task-register.md) · [正确性实施设计](../12-security-data-integrity-plan.md) · [发布质量门](../14-quality-operations-release-plan.md)。

## 目标与现有情况

`storetransfer.Create` 当前先 `s.docs.Create`，后 `s.workflow.Start`；可见方法中未显式显示共同事务。先确认仓储及上下文传播，不得凭代码顺序断言线上已产生孤儿单。

## 建议读取/修改的位置

- [`backend/internal/usecase/storetransfer/main.go`](../../../backend/internal/usecase/storetransfer/main.go)
- [`backend/internal/usecase/workflow/main.go`](../../../backend/internal/usecase/workflow/main.go)
- [`backend/internal/usecase/workflow/service_test.go`](../../../backend/internal/usecase/workflow/service_test.go)
- [`backend/internal/infrastructure/gateways/persistence/sqlite/transaction.go`](../../../backend/internal/infrastructure/gateways/persistence/sqlite/transaction.go)

> 路径是源码核查入口，不代表全部代码都需要修改，执行前核对 Contract、Repo 以及真实部署版本。

## 详细实施步骤

1. 画出 transfer.Create、workflow.Start、任务生成、审计与后续发运的持久化写序和责任边界。
2. 准备 fake/fault injection Repo：在单据写后让 workflow.Start 故障，记录数据库实际剩余单据/实例/任务；分别测开始前/中/commit 后断开。
3. 核查是否已有 Unit-of-Work/TxManager Context 传播能力；比较同 DB 单事务、待启动 durable intent/Outbox 两种方案的复杂度与部署限制。
4. 形成 ADR：选择的原子边界、失败/重试策略、人工恢复入口、幂等业务键、通知侧事件交付；不能选择“记录日志后丢弃”。
5. 如果当前确有可复现不一致，按 ADR 小步实现修复与数据库巡检脚本，独立 PR 与变更回滚方案。

## 强制回归和失败注入

- [ ] 单据已写但流程定义缺失/启动失败后不会存在不可见无法处理的提交结果。
- [ ] 重复启动相同业务 ID 不生成两个可审批的有效流程。
- [ ] 启动期间进程崩溃/DB commit 成功但响应丢失，重试可恢复。
- [ ] 审计失败与外部通知失败分别按持久化边界回滚或补偿，不双触发。

## 完成判定

- [ ] 可复现故障注入报告与明确 ADR，而不是猜测生产风险。
- [ ] 所有重要失败路径都有状态、补偿/回滚、监控和责任人。
- [ ] 源码/数据库改变时同一业务多条路径都通过回归。

## 输出物与兼容决策

- 故障矩阵、同事务 vs Outbox ADR、必要 P0 修复 PR、状态修复 Runbook。

**注意**：不要未经验证引入跨网络全局事务，也不要将 workflow 的外部微信通知放入本地 SQL 长事务。

> 所有实际结果必须注明 commit、DB 驱动/版本、fixture、断言与日志/SQL 证据、复测人、回滚方案。仅有实现代码或本文档不等于完成。
