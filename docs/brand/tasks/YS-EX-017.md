# YS-EX-017 · SKU、条码、名称、规格与单位身份规则 ADR

## 0. 直接执行（不要再提常规确认问题）

> 按 [执行手册](../17-no-questions-execution-handbook.md) 用独立 `task/YS-EX-017` 分支和隔离样本。源码已有功能就补最小缺口，不重复实现。

1. 在根目录运行 `rg -n 'uniqueIndex|SKUCode|Barcode|Name|Unit' backend/internal/domain/entities/product.go backend/internal/usecase/masterdata`，记录当前数据库约束和商品 DTO。
2. 先写隔离商品 fixtures：同名不同规格、同条码、空 SKU、条码前导0、同 ProductID 改名称、已有历史单据引用。
3. 默认**保留旧 ProductID、历史引用及 Name 唯一约束**，先提交可重算冲突扫描/业务矩阵和 ADR；没有真实商品规则签字不得直接删索引。
4. 为已确定的无歧义错误补服务端校验和测试；涉及字段变更另立 migration PR 并写兼容与回滚。

**执行回归：**
```bash
(cd backend && go test ./internal/usecase/masterdata -count=1)
(cd backend && go test ./... -count=1)
```

**通过时必须看见：** 历史单据不漂移，重复 SKU/条码冲突可定位，未确定业务规则显式 BLOCKED 而非暗改表。

**异常流程：** 文件改名 `git ls-files | rg '关键方法名'`；发现线上业务规则与默认值冲突，先保留现状并以 ADR+负例交付可做部分，规则签收阻断保持 BLOCKED，不擅自破坏数据。测试未实际运行标 NOT_RUN。

**提交材料：** PR、现状/RED 和 GREEN 日志、DTO/数据迁移/回滚、前端提示（适用时）、真实 DB 断言与独立复验人。

---

> 版本/阶段：R2/W6 · 优先级：P1 · 建议负责岗位：产品+主数据后端 · 粗估：M · 状态：**PLANNED（未编码/未验）**
> 依赖：YS-EX-007。索引：[任务台账](../16-execution-task-register.md) / [体验方案](../13-onboarding-and-experience-plan.md)。

## 业务场景与现状

[Product](../../../backend/internal/domain/entities/product.go) 的 Name 标为 uniqueIndex，SKUCode/Barcode 是普通索引。是否允许同名不同规格、同条码多包装、箱/件换算未见当前产品级合同。本任务先做数据库资产盘点与决策，绝不能直接删唯一约束造成历史商品错并。

## 核查和代码落点（路径待分配 PR 时复核）

- [`backend/internal/domain/entities/product.go`](../../../backend/internal/domain/entities/product.go)
- [`backend/internal/usecase/masterdata/main.go`](../../../backend/internal/usecase/masterdata/main.go)
- [`backend/internal/infrastructure/gateways/persistence/sqlite/schema.go`](../../../backend/internal/infrastructure/gateways/persistence/sqlite/schema.go)
- [`backend/internal/infrastructure/gateways/persistence/postgres/migrations`](../../../backend/internal/infrastructure/gateways/persistence/postgres/migrations)

## 分步工作（建议每项形成可审的 PR）

1. 生成当前测试/合法历史数据的商品重复检测：归一化名称、SKU 空值/大小写、同条码、同名不同规格、停用引用和单据快照。
2. 与实际商贸仓管确认商品身份字段：内部 ProductID 不变，销售单位、库存基础单位和换算精度，条码与包装规格关系。
3. 制定字段/唯一性/索引/默认值 ADR，特别说明价格和税率只是单据建议值，历史交易保留确认时快照。
4. 给现存冲突数据制定分批人工选择/数据修复和可回滚 migration，避免自动合并历史商品和往来单据。
5. 把业务语义映射到前端创建/编辑/扫码/批量导入校验和服务端错误码；批准后再进入 018/019 开发。

## 测试与失败分支

- [ ] 同名不同规格、空 SKU、重复 SKU、同条码不同包装/同仓重复产品的数据决策有明确期望。
- [ ] 商品停用后历史单据继续可读，已有 ProductID 与单据明细绑定不漂移。
- [ ] 如允许单位换算，箱↔件和不可整除数量的舍入/拒绝有规则；未实现换算时前端不误导。

## 可操作的验收标准

- [ ] ADR 有产品、领域开发、QA 的规则批准、变更/迁移影响与备选方案。
- [ ] 历史数据库脏数据报告只读且可脱敏，潜在冲突不会被隐式 UPDATE 清除。
- [ ] 规则可以转为校验自动化与 API 契约。

## 必须交付 / 暂不覆盖

- 字段语义表与类型/约束 ADR、重复扫描 SQL、兼容/回滚计划。

**变更/兼容风险**：商品主键不能因改名称/条码规则变化；兼容旧输入类型、前导0条码和历史成本。

**不做**：独立完整 MRP、批次效期/序列号与复杂会计成本模型。

> 完成状态必须附当前提交 SHA、隔离/目标 DB、用户角色、前后端版本、测试样本、实际结果、异常恢复录像或日志、迁移回滚和独立复验人；完成任务卡≠功能已实现。
