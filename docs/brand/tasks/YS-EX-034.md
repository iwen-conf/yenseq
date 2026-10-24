# YS-EX-034 · R3 受控扩量 Go/No-Go 四方发布裁决

## 0. 零询问发布裁决执行清单

1. 阅读 [通用执行手册](../17-no-questions-execution-handbook.md) 与 [发布门](../14-quality-operations-release-plan.md)，冻结候选版本、commit、部署环境与正式承诺能力。
2. 运行 `git rev-parse HEAD`、`cat package.yml`；确认该版本与安全、账实、备份恢复测试证据一致。证据不匹配直接记 FAIL，不使用其他版本的测试冒充。
3. 检查 YS-EX-001～033 适用任务、P0 Issue #1、权限负例、并发错账与回滚是否实际 VERIFIED；NOT_RUN/BLOCKED 不计 PASS。
4. 填发布清单：安全、数据、产品体验、交付恢复、品牌/商务五个维度，各标 PASS/FAIL/BLOCKED 和证据链接。
5. 如果任一严重认证漏洞、越权、重复入账或不可恢复的数据故障存在，直接裁决 **NO-GO**，写入必须完成的唯一阻断清单。
6. 只有独立产品/安全/技术/运维与适用商务审批实际齐全，才允许受控扩量；审批不可代签，缺失时标 BLOCKED_EXTERNAL。
7. 交付裁决纪要、候选制品 hash、上线影响范围、回滚与事故处理人；不能仅以文档完成将任务标 DONE。

---

> 阶段：R3/W15；优先级：P0；建议岗位：产品+安全+技术+运维/商务；工作量初估：M；状态：**PLANNED / 未执行**。
> 前置依赖：YS-EX-027～033 及全部适用 P0 · [任务索引](../16-execution-task-register.md) · [试点运营计划](../15-pilot-and-commercial-plan.md) · [质量发布门](../14-quality-operations-release-plan.md)。

## 业务背景和目标

把“工程上线”“用户试用”“正式商用”分开，防止只因 roadmap 到期或某个演示成功就向所有客户开放。此卡不是改功能，而是统一真实证据并批准/拒绝商业扩量。

## 现有依据/材料入口（执行前复核）

- [`docs/brand/14-quality-operations-release-plan.md`](../../../docs/brand/14-quality-operations-release-plan.md)
- [`docs/brand/15-pilot-and-commercial-plan.md`](../../../docs/brand/15-pilot-and-commercial-plan.md)
- [`docs/brand/16-execution-task-register.md`](../../../docs/brand/16-execution-task-register.md)
- [`package.yml`](../../../package.yml)
- [`docs/release-prep/submission-log.md`](../../../docs/release-prep/submission-log.md)

## 具体实施步骤

1. 冻结候选 release commit、数据库驱动/版本、Web/小程序交付范围、已部署/未部署模块和全部 P0 列表。
2. 汇集安全审计、身份会话、数据一致性、库存/往来对账、状态机幂等、真实备份恢复、升级回滚证据并复核失败项。
3. 汇集真实用户首次任务/使用率、至少两团队试点业务周期、客服与迁移成本、品牌和合同状态。
4. 开展产品+后端安全+QA/运维+商务/法务独立问责会议；不达标项目标 FAIL/NOT_RUN/BLOCKED，不允许以未来补做换 PASS。
5. 形成明确裁决：继续内部测试/受控试点/有限扩量/拒绝发布；写出范围、负责人、观察窗口、触发回滚条件。

## 关键测试、异常和反例

- [ ] 模拟存在一个未关闭高危认证问题时，结果必为 NO-GO。
- [ ] 模拟有未解释库存差异、不可恢复备份、跨门店数据越权时必为 NO-GO。
- [ ] 版本号/构建 hash 与测试 commit 不一致时不能复用旧批准。
- [ ] 未正式发布小程序时，Web 单实例试点裁决不暗含微信正式可用。

## 验收标准（不满足不得 DONE）

- [ ] 四方签字结论与原始证据可以独立验证，所有阻断真实为零方可准予扩量。
- [ ] 裁决范围明确到用户、环境、渠道和版本，失败后撤回/恢复计划可操作。
- [ ] 所有尚未确认的用户价值或商业假设显式标识为待验证。

## 交付物

- Release Candidate 验收包、Go/No-Go 会议记录、风险接受/拒绝清单、扩量/回滚计划。

**兼容/合规风险**：安全或账实问题不可由商业人员单方面‘风险接受’绕过，拒绝发布是正常业务决策。

**本任务明确不做**：自动宣布 1.0 GA 或用旧版通过记录给新版背书。

> 状态与证据：实际执行时记录仓库 SHA、产品版本/客户或匿名样本、明确授权、环境、脚本/录像许可、可复核结果、异常与恢复、签收人和回滚路径。用户访谈目标不等于已获得客户。
