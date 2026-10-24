# YS-EX-022 · 对话录单的持久草稿和崩溃恢复

## 0. 直接执行的施工步骤

> 先照 [执行手册](../17-no-questions-execution-handbook.md) 在独立 `task/YS-EX-022` 分支和隔离样本操作；不要先问常规工程选型。

1. 运行 `rg -n 'sessions|map\[string\]|Draft|Expires|sync.Mutex' backend/internal/usecase/conversation/main.go` 观察内存状态和现有清理规则。
2. 先建已授权用户草稿：SKU-001 2 行；写重启后草稿丢失的 RED 场景，以及同 draft_id 两次提交与越权读取负例。
3. 默认采用当前首发数据库持久化 Draft Repo（非 Redis/NATS），字段包含 owner/scope、version、expires_at、last_result_doc_id；事务 CAS 防并发覆盖。
4. 前端提供刷新后恢复/丢弃，已提交返回原单据引用；清理只删除过期且不影响已过账业务。

**照原样运行可用的现有校验命令：**
```bash
(cd backend && go test ./internal/usecase/conversation -count=1)
(cd ui && npm run typecheck && npm test)
```

**明确验收：** 刷新、单实例后端重启后草稿可按期限恢复；旧版本/越权/重复提交不丢数据和不重入账。

**失败时默认选择**：沿当前 Router→Usecase→Repo 查缺失路径，优先复用现有接口。遇真实客户业务规则歧义，保持旧数据/协议并提交兼容 ADR；没有真机/授权环境时做离线用例并将对应环节标 BLOCKED，不能猜测已通过。

**PR 最小交付**：变更文件、RED/GREEN、页面错误状态、数据/权限/幂等校验、回滚、测试环境、复验人；缺证明一律 NOT_RUN。

---

> 版本/阶段：R2/W8 · 优先级：P1 · 建议负责岗位：BE+Web · 粗估：L · 状态：**PLANNED（未编码/未验）**
> 依赖：YS-EX-021。索引：[任务台账](../16-execution-task-register.md) / [体验方案](../13-onboarding-and-experience-plan.md)。

## 业务场景与现状

`conversation/main.go` 当前 `sessions map[string]*session` 和 `sync.Mutex` 保存在进程内，后端重启会话草稿可能失去连续性；需要持久业务草稿，且不能把临时文本当成正式已过账单据。

## 核查和代码落点（路径待分配 PR 时复核）

- [`backend/internal/usecase/conversation/main.go`](../../../backend/internal/usecase/conversation/main.go)
- [`backend/internal/usecase/conversation/contract.go`](../../../backend/internal/usecase/conversation/contract.go)
- [`backend/internal/infrastructure/gateways/persistence/sqlite/schema.go`](../../../backend/internal/infrastructure/gateways/persistence/sqlite/schema.go)
- [`ui/src/features/chat/pages/chat-page.tsx`](../../../ui/src/features/chat/pages/chat-page.tsx)

## 分步工作（建议每项形成可审的 PR）

1. 确认现有 session 生命周期、草稿字段、序列化方式及敏感数据（客户联系方式/说明），写清需保存的最小业务字段和保留期限。
2. 设计持久 Draft Repository：owner、org/scope、doc_type、payload_version、revision、status、expires_at、last_confirmed_doc_id；需升级/回滚策略。
3. 将开始/更新/取消/预览保存为原子版本更新；并发同 draft revision 只允许一次更新，旧版本冲突应可刷新。
4. 提交后保留原业务结果引用，重启或客户端重复点击只回原单据号；清理过期草稿要避开已过账数据。
5. Web 刷新/后端重启后展示恢复/丢弃选择，无法恢复时给明确告知而不是伪称成功。

## 测试与失败分支

- [ ] 编辑两行后刷新浏览器、重启后端仍恢复未提交草稿。
- [ ] 同 draft 两设备并发更新只有合法版本变更，过期/越权无草稿内容泄露。
- [ ] 已提交草稿重复提交/HTTP 丢响应不会生成新单；过期清理不删除正式业务。
- [ ] 草稿 schema 变更时可迁移旧草稿或明确拒绝并保留原文。

## 可操作的验收标准

- [ ] 目标单实例环境有真实持久性测试，数据库恢复时草稿和正式单据状态一致。
- [ ] 隐私保留/删除、旧 session 升级策略与错误提示已经文档化。
- [ ] 业务入账仍只走批准的单据/幂等路径。

## 必须交付 / 暂不覆盖

- Draft Repo/迁移、对话服务适配、异常恢复前端、隔离崩溃 E2E。

**变更/兼容风险**：不要无需要地引入 Redis/NATS；先满足单实例数据库持久性与恢复。

**不做**：承诺多节点实时对话同步、永久保存完整聊天原文。

> 完成状态必须附当前提交 SHA、隔离/目标 DB、用户角色、前后端版本、测试样本、实际结果、异常恢复录像或日志、迁移回滚和独立复验人；完成任务卡≠功能已实现。
