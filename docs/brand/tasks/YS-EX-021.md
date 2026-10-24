# YS-EX-021 · 表格、扫码、对话录单统一草稿和提交合同

## 0. 直接执行的施工步骤

> 先照 [执行手册](../17-no-questions-execution-handbook.md) 在独立 `task/YS-EX-021` 分支和隔离样本操作；不要先问常规工程选型。

1. 运行 `rg -n 'Draft|Preview|Commit|Submit|Validate|Idempotency' backend/internal/usecase/conversation backend/internal/usecase/purchaseinbound backend/internal/usecase/salesoutbound ui/src/features/chat`。
2. 默认先只统一 Web 表格与对话两种入口，扫码在另一个可追踪子 PR 适配；草稿必须明确有 doc_type、scope、revision、schema_version、draft_id。
3. 先写差分测试：同一 2 行商品、相同单价仓库，表格和对话进入同一合法 Usecase 校验/金额/权限规则。
4. 最小适配前端 Preview→明确确认→Submit；响应未知时查 draft/doc_id，重复确认不得产生第二笔库存与应收。

**照原样运行可用的现有校验命令：**
```bash
(cd backend && go test ./internal/usecase/conversation ./internal/usecase/purchaseinbound ./internal/usecase/salesoutbound -count=1)
(cd ui && npm run typecheck && npm test && npm run build)
```

**明确验收：** 两种 Web 入口数据与错误码等价，扫码若未适配必须保留待验子项而非标整卡 DONE。

**失败时默认选择**：沿当前 Router→Usecase→Repo 查缺失路径，优先复用现有接口。遇真实客户业务规则歧义，保持旧数据/协议并提交兼容 ADR；没有真机/授权环境时做离线用例并将对应环节标 BLOCKED，不能猜测已通过。

**PR 最小交付**：变更文件、RED/GREEN、页面错误状态、数据/权限/幂等校验、回滚、测试环境、复验人；缺证明一律 NOT_RUN。

---

> 版本/阶段：R2/W8 · 优先级：P1 · 建议负责岗位：领域 BE+Web+小程序 · 粗估：XL，先 Web 表格+对话，扫码后续 PR · 状态：**PLANNED（未编码/未验）**
> 依赖：YS-EX-011。索引：[任务台账](../16-execution-task-register.md) / [体验方案](../13-onboarding-and-experience-plan.md)。

## 业务场景与现状

已有多种录单入口和六类单据，`conversation` 的 slot/session 是一条交互链；避免每条入口独立金额计算、权限与确认语义。

## 核查和代码落点（路径待分配 PR 时复核）

- [`backend/internal/usecase/conversation/main.go`](../../../backend/internal/usecase/conversation/main.go)
- [`backend/internal/usecase/purchaseinbound/main.go`](../../../backend/internal/usecase/purchaseinbound/main.go)
- [`backend/internal/usecase/salesoutbound/main.go`](../../../backend/internal/usecase/salesoutbound/main.go)
- [`ui/src/features/chat/pages/chat-page.tsx`](../../../ui/src/features/chat/pages/chat-page.tsx)
- [`ui/src/features/documents/pages/document-list-page.tsx`](../../../ui/src/features/documents/pages/document-list-page.tsx)
- [`miniapp/src/packages`](../../../miniapp/src/packages)

## 分步工作（建议每项形成可审的 PR）

1. 统计三入口实际 payload/校验、提交权限、状态、幂等和错误语义，优先选择共同单据 DTO/业务草稿接口而不是复制业务算法。
2. 制定产品草稿状态与原有单据状态的映射：保存草稿、验证、预览、提交、待审核、已入账、响应未知。
3. 定义稳定 draft_id、actor/scope、items、仓库、币种/计量单位、总额与 schema_version，并且草稿变更有版本 CAS。
4. 复用同一个服务端提交 Usecase 与价格/库存/权限校验，所有入口必须展示结构化预览，用户明确确认后才产生不可逆业务效果。
5. Web 先实现表格和对话双入口共享预览/提交，扫码适配在独立 PR；为旧对话协议和老草稿版本写过渡策略。

## 测试与失败分支

- [ ] 同一 SKU、数量、单价的三种输入生成语义等价的正式单据及来源流水。
- [ ] 错误商品、越权仓库、含税/单位不一致时三个入口返回一致业务错误。
- [ ] 网络超时后原 draft/result 状态可查询，双击/并发不会产生两笔入账。
- [ ] 两用户同时编辑一个草稿要冲突，不静默覆盖。

## 可操作的验收标准

- [ ] 至少 Web 双入口已合并进入统一服务端校验合同并有端到端测试。
- [ ] 扫码适配如未实施，明确标 BLOCKED/独立切片，不让完成率掩盖。
- [ ] 原有单据 API/小程序调用保持兼容或有明确迁移。

## 必须交付 / 暂不覆盖

- 草稿/提交 API 合同、状态图、前后端类型、同数据差分 E2E 和演示视频。

**变更/兼容风险**：旧对话仅保存在内存，先定义版本、属主、隐私和过期策略；不能把 AI 自动解析结果当作可落账真相。

**不做**：全自动 LLM 无审核入账、大规模聊天机器人架构。

> 完成状态必须附当前提交 SHA、隔离/目标 DB、用户角色、前后端版本、测试样本、实际结果、异常恢复录像或日志、迁移回滚和独立复验人；完成任务卡≠功能已实现。
