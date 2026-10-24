# YS-EX-019 · 期初库存/往来凭证与合法更正

## 0. 直接执行（不要再提常规确认问题）

> 按 [执行手册](../17-no-questions-execution-handbook.md) 用独立 `task/YS-EX-019` 分支和隔离样本。源码已有功能就补最小缺口，不重复实现。

1. 运行 `rg -n 'Opening|StockAdjust|Ledger|Outstanding|CreateLedger' backend/internal/usecase/stockadjust backend/internal/usecase/settlement backend/internal/usecase/shared` 查现有期初/调整能力。
2. 使用 SKU×W1 期初100件、采购20件、销售5件测试，期望库存115；另建客户期初应收20000分，收款6000分后未结14000。
3. 默认期初是一条独立有来源的受控凭证，不伪装采购/销售；先复用现有合法调整与来源类型，只有不能表达时再提最小迁移。
4. 实现试算→明确确认→入账→合法冲正（创建新记录）和权限审计，禁止直接 UPDATE 余额覆盖历史。

**执行回归：**
```bash
(cd backend && go test ./internal/usecase/stockadjust ./internal/usecase/stockcount ./internal/usecase/settlement -count=1)
```

**通过时必须看见：** 库存115件/应收未结14000分，期初没有虚增销售收入，旧历史可追溯。

**异常流程：** 文件改名 `git ls-files | rg '关键方法名'`；发现线上业务规则与默认值冲突，先保留现状并以 ADR+负例交付可做部分，规则签收阻断保持 BLOCKED，不擅自破坏数据。测试未实际运行标 NOT_RUN。

**提交材料：** PR、现状/RED 和 GREEN 日志、DTO/数据迁移/回滚、前端提示（适用时）、真实 DB 断言与独立复验人。

---

> 版本/阶段：R2/W7 · 优先级：P1 · 建议负责岗位：领域 BE+QA+财务产品 · 粗估：L · 状态：**PLANNED（未编码/未验）**
> 依赖：YS-EX-017、YS-EX-007。索引：[任务台账](../16-execution-task-register.md) / [体验方案](../13-onboarding-and-experience-plan.md)。

## 业务场景与现状

商贸客户常有旧库存/欠款，期初不是采购单、销售单，也不能直接 UPDATE 余额。先核查已有盘点/调整和往来模型是否适合承载期初凭证。

## 核查和代码落点（路径待分配 PR 时复核）

- [`backend/internal/usecase/stockadjust/main.go`](../../../backend/internal/usecase/stockadjust/main.go)
- [`backend/internal/usecase/stockcount/main.go`](../../../backend/internal/usecase/stockcount/main.go)
- [`backend/internal/usecase/settlement/main.go`](../../../backend/internal/usecase/settlement/main.go)
- [`backend/internal/domain/entities/stock_movement.go`](../../../backend/internal/domain/entities/stock_movement.go)
- [`backend/internal/domain/entities/settlement_ledger.go`](../../../backend/internal/domain/entities/settlement_ledger.go)

## 分步工作（建议每项形成可审的 PR）

1. 定义首次启用的截止日期/时区、SKU×仓库数量、客户/供应商往来金额、来源文件和确认人；区分测试/演示与正式账簿。
2. 调研是否能复用现有库存调整与往来来源表；如不能，通过经评审的数据迁移新增独立期初来源类型，防止被错误算成销售收入。
3. 建立 preview/试算、双人确认（按金额阈值）、正式提交、合法更正/冲正四种动作的状态与权限。
4. 验证跨仓、多币种限制、期初零量/负量/欠款方向、前导零条码和重复批次的业务语义。
5. 设计已生效期初的补充或纠错途径，要求有审计与原记录，不允许覆盖早期凭证隐藏差异。

## 测试与失败分支

- [ ] 客户有期初库存100，首日采购20、销售5；余额与来源为115，收入不含期初金额。
- [ ] 期初应收200、收款60 后余额140，期初欠款和业务销售分开展示。
- [ ] 重复导入同批次、操作无权限、失败半提交、修改确认时点均拒绝或有恢复。
- [ ] 期初确认后改旧商品名称或单位，历史凭证仍能解释。

## 可操作的验收标准

- [ ] 真实数据库能够重算期初→当前库存与往来，日期、币种和来源无歧义。
- [ ] 只有具备授权岗位可以生效或冲正期初，且改动可审计。
- [ ] 演示/测试初始数不会混入正式客户账簿。

## 必须交付 / 暂不覆盖

- 期初状态/来源 ADR、DTO/迁移、服务/前端单据、数据库断言及用户操作说明。

**变更/兼容风险**：期初余额既不同于交易流水，又需参与余额计算；随意复用采购单可能虚增经营数据。

**不做**：全会计总账期初科目、银行真实余额导入。

> 完成状态必须附当前提交 SHA、隔离/目标 DB、用户角色、前后端版本、测试样本、实际结果、异常恢复录像或日志、迁移回滚和独立复验人；完成任务卡≠功能已实现。
