# YS-EX-035 · 多门店库存归属、在途数量、部分签收的正式业务合同

> 阶段：R4（R3 之后） · 优先级：P2 / 条件性任务 · 建议负责人：供应链 BE+产品+QA · 规模初估：XL / 必须拆分 · 状态：**PLANNED，启动条件未证明达标**
> 前置：R1 可信经营通过；真实轻连锁客户验证 · [总台账](../16-execution-task-register.md) · [版本路线](../08-product-roadmap.md) · [客户试点](../15-pilot-and-commercial-plan.md)。

## 立项目的与启动条件

仓库已有 StoreTransfer/Shipment/Workflow 和门店组织模型，但正式可交付的“总部发货→在途→门店实收→差异处理”必须对库存所有权/可用量/往来影响有可重算合同。不能仅以菜单已存在当完成。

**必须满足启动检查**：
- [ ] 有 R1 库存/往来/审批/数据域正确性 PASS 证据。
- [ ] 至少一家真实 2～10 店客户能提供业务步骤、实际单据和试点授权。
- [ ] 产品已明确门店=库存责任主体还是仓库子层，调拨与销售何时移转所有权。

## 当前源码/方案入口

- [`backend/internal/usecase/storetransfer/main.go`](../../../backend/internal/usecase/storetransfer/main.go)
- [`backend/internal/usecase/shipment/main.go`](../../../backend/internal/usecase/shipment/main.go)
- [`backend/internal/usecase/workflow/main.go`](../../../backend/internal/usecase/workflow/main.go)
- [`backend/internal/domain/entities/stock_movement.go`](../../../backend/internal/domain/entities/stock_movement.go)
- [`miniapp/README.md`](../../../miniapp/README.md)

## 具体实施计划（不允许在本轮直接开工）

1. 用一单10件的业务例写事件表：发起/批准/分配/发运/在途/实收8件/差异2件/补发或退回，分阶段记录调出、在途和调入库存。
2. 确定各事件的业务所有者、经办角色、仓库/组织 Scope、数量来源与是否形成往来台账；创建明确的状态机与守恒方程。
3. 基于现有代码与 Repo 优先补阶段性不变量、CAS/幂等及部分签收异常任务；必要时引入明确在途模型，不把在途误记成已入库。
4. 联动 Web 与小程序提供可追踪单据编号、差异留证、待复核/退回和对账视图。
5. 以完整门店/总部真实场景跑 E2E，使用数据库重算替代只看 UI。

## 风险与测试矩阵

- [ ] 并发重复签收同一运输单只生成一次正确入库；差异数量守恒。
- [ ] 司机/店长篡改目标门店或替换 ID 被服务端 Scope 拒绝。
- [ ] 发运后服务重启/消息失败不会造成永久不可恢复在途状态。
- [ ] 跨仓调拨和本店报损等其他业务保持独立状态机，不混记来源。

## 交付与退出标准

- [ ] 经客户业务人员确认的门店库存与在途定义、图和差异处理规格。
- [ ] 两门店一总部+部分签收的 SQL/HTTP 自动化与真设备场景通过。
- [ ] 产品/技术/运维对门店版是否可交付作独立批准。

## 限制与决策

门店版不能自动理解为独立租户 SaaS；组织范围和法人主体影响往来账/跨企业结算，必须另议。

**不包含**：跨企业税务清算与无限通用供应链优化。任务完成必须附申请方、预算、人力、commit、实际环境、测试和业务签收材料；未达到启动条件时保持 BLOCKED/PLANNED，不视为缺陷。
