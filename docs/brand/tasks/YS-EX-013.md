# YS-EX-013 · 审批并发与发运/部分签收/调拨的可靠恢复

## 0. 一步一步执行（无须再问）

阅读 [统一手册](../17-no-questions-execution-handbook.md)，在独立 `task/YS-EX-013` 分支和隔离库操作。

1. 根目录运行 `rg -n 'func .*Act|func .*Ship|func .*Receive|status' backend/internal/usecase/workflow backend/internal/usecase/shipment backend/internal/usecase/storetransfer`，找到当前真实状态机。
2. 准备发货 10 件、门店实际签收 8 件、差异 2 件的测试数据；再构造两名审批人同时批准/拒绝同一任务。先写负例，记录 RED。
3. 只在测试发现缺口时修复：状态版本 CAS、有效库存腿、审批副作用幂等、签收差异持久记录以及重复通知时不重新入账。
4. 运行以下命令：

```bash
(cd backend && go test ./internal/usecase/workflow ./internal/usecase/shipment ./internal/usecase/storetransfer -count=1)
(cd backend && go test ./... -count=1)
```

5. 通过标准：并发审批只产生一个合法终态；收货 8 件，差异 2 件不会作为已收商品入账；重试不会多生成库存流水。
6. 若当前签收 API 不支持部分数量，先提交当前接口的错误场景与最小兼容扩展 PR，门店正式发布保持 BLOCKED，不能擅自按 10 件处理。
7. PR 必填 RED/GREEN、状态流转表、SQL 对账、权限测试、回滚和独立验收；所有未运行测试标 NOT_RUN。

---

> 阶段：R1/W4；优先级：P0；建议责任：供应链后端+QA；初估：XL（拆审批/发运/签收三 PR）；**状态：PLANNED / NOT_RUN**。
> 依赖：YS-EX-012；[总台账](../16-execution-task-register.md) · [正确性实施设计](../12-security-data-integrity-plan.md) · [发布质量门](../14-quality-operations-release-plan.md)。

## 目标与现有情况

已有 workflow、shipment、storetransfer 和供应链写路由。核心缺口是多主体并发、终态重入、部分实收/丢件时的库存时间线一致性，而不是重新开发全部供应链流程。

## 建议读取/修改的位置

- [`backend/internal/usecase/workflow/main.go`](../../../backend/internal/usecase/workflow/main.go)
- [`backend/internal/usecase/shipment/main.go`](../../../backend/internal/usecase/shipment/main.go)
- [`backend/internal/usecase/storetransfer/main.go`](../../../backend/internal/usecase/storetransfer/main.go)
- [`backend/internal/interface/restful/router/routes/supply_chain.go`](../../../backend/internal/interface/restful/router/routes/supply_chain.go)

> 路径是源码核查入口，不代表全部代码都需要修改，执行前核对 Contract、Repo 以及真实部署版本。

## 详细实施步骤

1. 按每种业务单类型画状态机：申请→审核→配货→发运→在途→实收/差异→完成/取消，定义库存变动发生在哪个转换点。
2. 用 CAS/状态前置约束同一任务的通过/驳回冲突，确保回调、库存副作用和审计只执行一次。
3. 定义部分签收：发出数量、实收数量、差异数量的守恒，未收部分保持在途/异常而不是自动进入门店库存。
4. 考虑通知失败、物流单号修改、原单驳回、跨门店权限、工作流进程重启后恢复，必要时建立人工修复工单。
5. 将两个门店+总部 fixture 挂进 DB 集成测试，端到端比较调出仓、在途、调入仓与应收/应付（若有）对应关系。

## 强制回归和失败注入

- [ ] 两个审批人同时通过/驳回同任务，只有一个终态和一次副作用。
- [ ] 发运10件实收8件：未收2件明确在途/损失待处理，不自动入目标仓。
- [ ] 签收结果丢响应重试、同单重复签收、改单商品/数量越权均拒绝或查回原结果。
- [ ] 流程回调成功但发送订阅消息失败不会再次扣库存。

## 完成判定

- [ ] 状态迁移表及拒绝码和恢复入口可供小程序/Web 一致使用。
- [ ] 真实库中所有调拨库存腿与单据来源保持可重算，异常任务可清单化处理。
- [ ] 审批/签收并发及异常测试稳定通过，原已有门店业务回归不受损。

## 输出物与兼容决策

- 状态机 ADR、供应链数据库测试/故障注入、异常工作台与可操作恢复说明。

**注意**：R1 只加固已有模块，R4 才决定是否对外承诺完整多门店交付。

> 所有实际结果必须注明 commit、DB 驱动/版本、fixture、断言与日志/SQL 证据、复测人、回滚方案。仅有实现代码或本文档不等于完成。
