# YS-EX-020 · 新企业四步开通与首单引导

## 0. 直接执行的施工步骤

> 先照 [执行手册](../17-no-questions-execution-handbook.md) 在独立 `task/YS-EX-020` 分支和隔离样本操作；不要先问常规工程选型。

1. 运行 `rg -n 'onboard|setup|Dashboard|empty|first' ui/src/features/dashboard ui/src/lib/router.tsx backend/internal/usecase/masterdata` 找首次进入与空态逻辑。
2. 默认首发单企业/主仓模式：企业→商品客户导入→期初确认→首单，默认**不创建真实经营演示单据**，演示数据必须隔离并标记。
3. 给前端增加进度状态和恢复入口，旧客户已有单据时不能再次初始化；期初确认仅管理角色可点。
4. 编写 UI/E2E：空库完成首单、半途关闭后恢复、旧客户登录不重置、低权限无法确认期初。

**照原样运行可用的现有校验命令：**
```bash
(cd ui && npm run typecheck && npm test && npm run build && npm run test:e2e)
```

**明确验收：** 非开发者在测试样本完成首单，旧客户数据不动；浏览器刷新后能继续上次向导。

**失败时默认选择**：沿当前 Router→Usecase→Repo 查缺失路径，优先复用现有接口。遇真实客户业务规则歧义，保持旧数据/协议并提交兼容 ADR；没有真机/授权环境时做离线用例并将对应环节标 BLOCKED，不能猜测已通过。

**PR 最小交付**：变更文件、RED/GREEN、页面错误状态、数据/权限/幂等校验、回滚、测试环境、复验人；缺证明一律 NOT_RUN。

---

> 版本/阶段：R2/W7–W8 · 优先级：P1 · 建议负责岗位：Web+产品+UX · 粗估：L · 状态：**PLANNED（未编码/未验）**
> 依赖：YS-EX-018、019。索引：[任务台账](../16-execution-task-register.md) / [体验方案](../13-onboarding-and-experience-plan.md)。

## 业务场景与现状

当前导航功能较多，新客户第一次进入可能看到空看板和复杂配置。改造目标是由空环境自助完成公司/仓库、主数据、期初及首单，而不是隐藏未做完的业务。

## 核查和代码落点（路径待分配 PR 时复核）

- [`ui/src/features/dashboard/pages/dashboard-page.tsx`](../../../ui/src/features/dashboard/pages/dashboard-page.tsx)
- [`ui/src/lib/router.tsx`](../../../ui/src/lib/router.tsx)
- [`ui/src/features/master-data`](../../../ui/src/features/master-data)
- [`backend/internal/usecase/orgmanagement`](../../../backend/internal/usecase/orgmanagement)
- [`backend/internal/usecase/masterdata/main.go`](../../../backend/internal/usecase/masterdata/main.go)

## 分步工作（建议每项形成可审的 PR）

1. 画出新客户与旧账号激活路径，区分已初始化企业/历史安装/首次管理员；不得在旧版本升级时重复执行引导。
2. 设计四步清晰向导：确认企业与主仓→导入或手动创建主数据→试算并确认期初→第一张真实/模拟业务单。
3. 通过服务端可恢复 setup_state 控制继续/跳过/撤回，只允许有权限的负责人确认期初，其他角色看到对应任务说明。
4. 空态显示“先建商品/客户/第一张单”，清楚标识演示数据；每一步有加载/校验失败/断线重试/重复提交与帮助文本。
5. 定义完成后的到达页面和新手反馈，增加最低必要的事件指标及告知，先对 8–12 人做任务测试再根据结果优化。

## 测试与失败分支

- [ ] 空库新组织管理员完成开通并首次入账；二次登录不会重复生成库存。
- [ ] 已有真实数据企业升级后不会被强制跑向导或被覆盖。
- [ ] 导入一半中断/浏览器刷新可恢复映射和进度，无权限员工无法改期初。
- [ ] 样例数据与真实账簿隔离，恢复/清理演示不会影响真实业务。

## 可操作的验收标准

- [ ] 非开发者在预置样本下独立完成首单，成功率与耗时取得真实基线。
- [ ] 所有关键步骤有错误与恢复说明，服务端状态与前端展示一致。
- [ ] 无异常脚本自动改库存或授权范围。

## 必须交付 / 暂不覆盖

- 可操作向导前端、初始化 Contract、E2E 录像/用例、用户帮助内容。

**变更/兼容风险**：新/旧客户状态迁移必须保护历史数据；不要用“跳过校验”提高表面完成率。

**不做**：复杂 SaaS 在线开企业计费、额外身份平台。

> 完成状态必须附当前提交 SHA、隔离/目标 DB、用户角色、前后端版本、测试样本、实际结果、异常恢复录像或日志、迁移回滚和独立复验人；完成任务卡≠功能已实现。
