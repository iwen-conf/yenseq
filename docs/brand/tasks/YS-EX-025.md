# YS-EX-025 · 老板工作台从统计图到可行动经营待办

> 版本/阶段：R2/W9–W10 · 优先级：P1 · 建议负责岗位：Web+Dashboard BE+产品 · 粗估：L · 状态：**PLANNED（未编码/未验）**
> 依赖：YS-EX-010、014。索引：[任务台账](../16-execution-task-register.md) / [体验方案](../13-onboarding-and-experience-plan.md)。

## 业务场景与现状

已有 Dashboard/BI 和告警入口；应当优先使经营者看清“逾期欠款、缺货、待审批及数据更新时间”，不是叠加无来源的动态图。

## 核查和代码落点（路径待分配 PR 时复核）

- [`ui/src/features/dashboard/pages/dashboard-page.tsx`](../../../ui/src/features/dashboard/pages/dashboard-page.tsx)
- [`backend/internal/usecase/dashboard/main.go`](../../../backend/internal/usecase/dashboard/main.go)
- [`backend/internal/usecase/bi`](../../../backend/internal/usecase/bi)
- [`backend/internal/usecase/settlement/main.go`](../../../backend/internal/usecase/settlement/main.go)
- [`backend/internal/interface/restful/router/routes/dashboard.go`](../../../backend/internal/interface/restful/router/routes/dashboard.go)

## 分步工作（建议每项形成可审的 PR）

1. 与老板/财务确认三个高频决策问题，记录当前手工处理方式和所需字段/权限。
2. 明确每个经营指标统计口径：时间区间、门店/仓库、含税口径、退货/作废处理、收付款登记与真实到账的区别。
3. 在首页按优先级先显示“待处理异常”而非装饰 BI：逾期应收、库存低于阈值、待审/待收货；每卡可下钻原单据和责任人。
4. 增加可理解的操作入口：跳结算登记、待审核列表、库存盘点；没有权限/无数据/计算滞后与安全超时分别显示。
5. 对每个数字建立独立 SQL/流水 Oracle 检查与缓存过期说明，指标异常不能伪装0或营销“AI 预测”。

## 测试与失败分支

- [ ] 应收100、已收40，老板在卡片看到60及来源销售单而非把60叫现金。
- [ ] 过期/待审/低库存数据与基础库存、往来、Workflow 一致，审计与权限不越域。
- [ ] 没有期初数据时页面指导创建首单，而不是满屏0或虚构业务。
- [ ] 查询超时或聚合权限不足时明确错误，不返回误导成功数据。

## 可操作的验收标准

- [ ] 目标经营者独立完成查三项异常/来源和下一步的 2 分钟任务测试。
- [ ] 所有展示数字均有来源、时间范围、权限 scope 与可重算验收。
- [ ] 历史 dashboard 路由兼容且性能基线可接受。

## 必须交付 / 暂不覆盖

- 老板首页信息架构/前后端改动、统计口径表、经营用户测试报告。

**变更/兼容风险**：不能用企业级财务总账口径包装简单应收台账；采集经营数据需要授权和保密。

**不做**：无数据就宣称收益提升、复杂 BI 可视化平台。

> 完成状态必须附当前提交 SHA、隔离/目标 DB、用户角色、前后端版本、测试样本、实际结果、异常恢复录像或日志、迁移回滚和独立复验人；完成任务卡≠功能已实现。
