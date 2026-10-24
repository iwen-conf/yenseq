# 文档导航 · 营序 YENSEQ（工程代号 cloudpsi）

> 2026-10-22：已经建立新品牌与产品定义。历史 CloudPSI / 懒猫进销存文档按产生时的版本保留，**不能自动作为当前对外承诺**。

## 先读：最新产品战略（本轮新增）

1. [营序品牌与产品化总入口](brand/README.md)
2. [产品定位与价值主张](brand/01-positioning-and-brand.md)
3. [用户画像、用户痛点、爽点和任务旅程](brand/02-personas-and-experience.md)
4. [现有功能证据、缺失点、质量与体验差距审计](brand/03-capability-gap-audit.md)
5. [按风险与用户价值排序的 P0/P1/P2 任务清单](brand/04-delivery-backlog.md)
6. [更名兼容、应用包升级和发布准入](brand/05-rename-migration.md)
7. [第二轮升级审计与安全发布阻断](brand/06-second-round-product-audit.md)
8. **[营序产品战略与缺口裁决](brand/07-product-strategy-and-gap-decisions.md)**
9. **[营序产品路线图：安全→可信→好用→试点→扩展](brand/08-product-roadmap.md)**
10. **[核心用户旅程和发布门](brand/09-core-experience-and-release-gates.md)**
11. **[研发改造代码落点与测试清单](brand/10-engineering-work-packages.md)**
12. **[16 周详细执行总计划](brand/11-execution-master-plan-2026Q4-2027Q1.md)**
13. **[身份安全、库存与往来一致性专项](brand/12-security-data-integrity-plan.md)**
14. **[主数据导入、录单、老板工作台体验](brand/13-onboarding-and-experience-plan.md)**
15. **[测试矩阵、部署、备份恢复和发布](brand/14-quality-operations-release-plan.md)**
16. **[客户试点、定位验证、定价与售后](brand/15-pilot-and-commercial-plan.md)**
17. **[39 张详细任务台账及 ADR](brand/16-execution-task-register.md)**
18. **[39 张可直接领取的完整任务卡](brand/tasks/README.md)**
19. **[不需反复询问的执行规则](brand/17-no-questions-execution-handbook.md)** · [任务命令工具](../scripts/yenseq-task.sh)
20. **[交给 Coding Agent 的一次性施工指令](brand/18-autonomous-agent-task-prompt.md)**

## 工程契约与历史需求（仍需保留）

- [名称/代号/部署标识](naming.md)：正式品牌名与历史工程名严格分离。
- [早期 MVP 需求](requirements.md)：小团队/基础进销存，属历史阶段。
- [v4 连锁门店需求](requirements-v4-full.md)：多门店/供应链设计资料，待核实最新验收。
- [产品历史介绍](project-intro.md)、[原始定位分析](positioning.md)：供追溯，非新品牌对外事实源。
- [领域模型](domain.md)、[问答向导](conversation.md)、[API 草案](api.md)、[权限模型](permissions.md)。
- [供应链扩展](supply-chain-extension.md)、[前端重写规范](rewrite-frontend/README.md)、[原里程碑](roadmap.md)。
- [Nexus / BanyanHub 激活](nexus-activation.md)。
- [0.5.0 历史提审摘要](release-prep/v0.5.0-summary.md)、[当时的提交清单](release-prep/submit-now-v0.5.0.md)、[提审记录](release-prep/submission-log.md)。

## 证据与优先级

- **实现入口**：代码/接口存在；**历史验收**：历史时间点存在测试；**当前已验**：必须带 commit、环境、可复现结果；**已商用**：需要正式发布与真实用户证据。
- 旧 PRD 中的“不做”和后来实现中的“已做”可能互相冲突；如「单仓」与后续门店调货，必须拆成门店、仓库、跨仓计账不同能力，不可直接抹平。
- 用户痛点/爽点是待验证假设；不要当作真实客户引述。
- 库存变化原则上通过单据与流水记录，不能随意改写历史数量。
