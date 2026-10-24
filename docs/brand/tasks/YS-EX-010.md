# YS-EX-010 · 往来登记：部分收付、超额、并发与幂等审计

## 0. 直接照做：零询问施工单

> 执行前读 [手册](../17-no-questions-execution-handbook.md)，使用隔离数据与分支 `task/YS-EX-010`；不对生产跑故障注入。

**① 查当前实现：**
```bash
rg -n 'registerTx|TxManager|ApplyTransaction|AmountOutstanding|IdempotencyKey' backend/internal/usecase/settlement/main.go backend/internal/usecase/shared/settlement.go
```

**② 先写失败测试：** 应收10000分，先收4000分得到未结6000；模拟两笔不同收款各6000分并发，另测相同 key 不同 body。

**③ 做最小修复：** 现有 `TxManager.Exec` 已包住收付与审计：优先复用。若并发使余额负数，补事务内原子余额条件更新/唯一约束，其他模块不用新建结算事务管理器。

**④ 依次执行并记录真实退出码：**
```bash
(cd backend && go test ./internal/usecase/settlement ./internal/usecase/shared -count=1)
(cd backend && go test ./... -count=1)
```

**⑤ 正确结果：** 并发两笔6000只能按现有预收规则合法处理，否则只成功一笔，未结0；同 key 重试不重复生成账务。

**⑥ 异常默认处理：** 预收/折让/冲销已有业务模型不同则先记录事实并验证，拒绝用隐藏负余额表示预收。 文件改名用 `git ls-files | rg 关键词` 查当前调用链，环境缺失记录 NOT_RUN/BLOCKED，不反复追问。

**⑦ 提交**：PR 必须包含当前 SHA、失败及修复前后日志、DB版本、独立 SQL/HTTP 断言、回滚和审阅人；仅修复了代码不标 DONE。

---

> 阶段：R1/W3；优先级：P0；建议责任：结算后端+QA；初估：L；**状态：PLANNED / NOT_RUN**。
> 依赖：YS-EX-007；[总台账](../16-execution-task-register.md) · [正确性实施设计](../12-security-data-integrity-plan.md) · [发布质量门](../14-quality-operations-release-plan.md)。

## 目标与现有情况

`settlement.registerTx` **已经使用 TxManager.Exec** 将 ApplyTransaction 与 WriteAuditLog 纳入同一事务；要检查的是事务是否能正确阻止超额并发、幂等重放、来源与金额不守恒，不能重新造一套账。

## 建议读取/修改的位置

- [`backend/internal/usecase/settlement/main.go`](../../../backend/internal/usecase/settlement/main.go)
- [`backend/internal/usecase/settlement/service_test.go`](../../../backend/internal/usecase/settlement/service_test.go)
- [`backend/internal/usecase/shared/settlement.go`](../../../backend/internal/usecase/shared/settlement.go)
- [`backend/internal/domain/entities/settlement_ledger.go`](../../../backend/internal/domain/entities/settlement_ledger.go)
- [`backend/internal/domain/entities/settlement_transaction.go`](../../../backend/internal/domain/entities/settlement_transaction.go)

> 路径是源码核查入口，不代表全部代码都需要修改，执行前核对 Contract、Repo 以及真实部署版本。

## 详细实施步骤

1. 核对 ApplyTransaction 实际 SQL、余额更新与幂等 key 查询/约束、审计失败回滚条件。
2. 冻结金额守恒：AmountDue = Settled + Outstanding（若减免/冲销存在则明确独立凭证项）；厘清入账时点、币种与退款语义。
3. 建立应收100元→登记40元→登记60元、并发两次60元、同 key 相同/不同 body 的真实数据库 fixture。
4. 检查超额收款与预收账款的产品政策：当前若不支持预收，应明确拒绝并给业务错误码，不默默记负余额。
5. 对账视图关联业务来源、凭证、操作者与时间；模拟审计失败及提交响应丢失，检验事务回滚/幂等取回。

## 强制回归和失败注入

- [ ] 并发部分收款两笔合计超过应收，系统不会留下负未结或超额有效入账。
- [ ] 同 key 相同请求重放返回原操作，同 key 改金额冲突，合法不同 key 不误去重。
- [ ] 非授权财务角色/跨店不能创建或读取往来账，审计与主账事务一致。
- [ ] 缺少凭证/非法负金额/退款或冲销边界返回明确业务错误。

## 完成判定

- [ ] 真实库跑完收付/退款/并发及审计测试，金额最小单位精确、来源可重算。
- [ ] 前端显示“人工登记收款”而非“银行款项已到账”；状态可下钻。
- [ ] 保留现有事务内核，变更有性能和错误映射回归。

## 输出物与兼容决策

- `settlement` 并发与超额测试、必要唯一/条件更新修复、金额语义与对账合同。

**注意**：不是开发新在线支付网关、支付清算或全会计复式账本；不要用事务接口存在推断所有竞态已解决。

> 所有实际结果必须注明 commit、DB 驱动/版本、fixture、断言与日志/SQL 证据、复测人、回滚方案。仅有实现代码或本文档不等于完成。
