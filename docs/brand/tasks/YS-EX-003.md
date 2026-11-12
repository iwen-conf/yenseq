# YS-EX-003 · Session/Refresh/Logout 威胁模型与安全 ADR

> 当前交付：[ADR-YS-03 会话安全提案](../decisions/ADR-YS-03-session-lifecycle.md)。方案、源码对应与 SC-01–15 验收矩阵已写；安全 / 后端 / 客户端 / 运维未批准，不解锁 004 / 005。

## 0. 直接执行施工单（优先按本节做，无须再问常规问题）

**把本节和 [统一执行手册](../17-no-questions-execution-handbook.md) 直接交给 Coding Agent。** 起始假设：已在仓库根目录、独立任务分支、测试环境；任何真实生产数据/外部审批一律不自动触碰。

**第一步：定位当前代码**

```bash
arc-idx search 'f:backend/internal/interface/restful|ui/src/lib/stores Refresh|Logout|Token' --format ai-md --context 2
```

**第二步：先做什么**：列出 Access/Refresh 的签发、刷新、退出、停用账号、Cookie、SSE 和小程序持有者；用表格列出每条现存合法流程。

**第三步：具体怎么改**：本卡**只提交 ADR**，默认使用服务端按设备存储哈希 refresh family，刷新原子轮换、登出撤销；Web 长期 refresh 倾向 HttpOnly Secure SameSite Cookie（以实际同源和 CSRF 验证为前提），小程序保留适配的短票据；写旧版过渡。

**第四步：执行这些命令并记录真实结果**

```bash
(cd backend && go test ./internal/usecase/auth ./internal/interface/restful/middlewares -count=1)
```

**第五步：判断是否完成**：ADR 必须有表结构字段、旋转事务伪代码、旧票据迁移、双设备/丢响应/重放/账号停用 8 类测试、明确失败码/回滚；未评审标 READY 不标 DONE。

**找不到文件/外部条件不足时如何继续**：若当前部署限制 HttpOnly Cookie，同样默认存服务端 session + 可撤销 refresh，Web 具体存储作为独立替代方案写清，不碰现有用户凭证。

**交付动作**：在任务分支保存实际 diff、最小复现或新测试、测试日志、对旧部署的兼容与回滚说明；开 PR 关联 YS-EX-003（001/002 复用现有 Issue #1）。不能运行的项写 `NOT_RUN`，需要第三方凭证的写 `BLOCKED_EXTERNAL`，**不允许把任务卡写完当 DONE**。

---

> 阶段：R0/W0–W1 · 优先级：P0 · 建议负责人：BE 安全+架构+Web · 规模初估：M（3–5 人日） · 状态：**READY / PARTIAL**（2026-10-24 设计与现有回归已完成，待四方评审；未实施新会话协议）
> 前置依赖：无。对应：[执行总计划](../11-execution-master-plan-2026Q4-2027Q1.md) · [总任务台账](../16-execution-task-register.md)。

## 用户问题与完成结果

先做有约束的会话架构决策：明确 access/refresh、设备会话、登出、停用、密码修改、Cookie/CSRF 与 SSE 的一致安全语义，使 YS-EX-004 有稳定合同。

## 现有证据与修改入口

Controller 当前 Refresh 验证 JWT 后签发新 access；Logout 仅返回成功。Web `auth-store.ts` 通过 persist 保存 access/refresh；Middleware 支持查询字符串凭证，需确认实际调用者。

- [`backend/internal/interface/restful/controllers/auth.go`](../../../backend/internal/interface/restful/controllers/auth.go)
- [`backend/internal/infrastructure/support/security/jwt_service.go`](../../../backend/internal/infrastructure/support/security/jwt_service.go)
- [`backend/internal/interface/restful/middlewares/auth.go`](../../../backend/internal/interface/restful/middlewares/auth.go)
- [`ui/src/lib/stores/auth-store.ts`](../../../ui/src/lib/stores/auth-store.ts)
- [`miniapp/src/services`](../../../miniapp/src/services)

路径仅为**当前源码核查/建议修改入口**，不是断言这些文件都必须修改。涉及数据库/接口改变前必须复核运行时注册、调用方、历史迁移及版本兼容。

## 实施步骤（按顺序提交可审 PR）

1. 画出本地登录、OIDC、微信、小程序、Web SSE、MCP 身份与令牌流程；区分各令牌发行方和 session 边界。
2. 定义 Threat Model：XSS/token exfiltration、refresh 重放、注销后续签、账号停用、旧客户端并行、丢响应双刷新、CSRF、URL 日志泄漏。
3. 提出至少两种方案并比较：服务端 refresh-session/family + 轮换；更全面的服务端会话/BFF；列出成本、失效语义、Cookie 与现有 Bearer 兼容策略。
4. 定义存储表候选字段：session_id、user_id、client_type、refresh_hash、family_id、expires_at、revoked_at、rotated_at、last_seen、device_alias；敏感值仅哈希存储。
5. 决定 refresh 轮换/重放的响应，旧 token 宽限窗口的安全性与丢响应体验；列出数据库迁移、灰度/回滚和清旧凭证策略。
6. 发布 ADR 与测试矩阵，评审获批后才允许实施 004/005；禁止把“Logout 回 200”作为已经撤销。

## 测试设计：成功、拒绝、并发与故障恢复

- [x] 设计级用例覆盖单设备/全设备登出、refresh 并发、旧令牌重放、凭证被盗模拟；见 ADR §8 SC-01–15，均为计划，不是运行通过。
- [ ] Web Cookie 设置 Secure/HttpOnly/SameSite 后的 CSRF/跨域与反向代理方案可实施。
- [ ] 小程序和现有 OIDC 连接能够迁移，老客户端失败具合理引导而不是永久授权。

## 验收条件 / Definition of Done

- [x] ADR 含安全不变量、状态迁移、API/数据库协议、风险与替代方案；见 ADR §2–8。
- [ ] 安全、后端、Web/小程序和运维对兼容与回滚签字。
- [x] 明确“不支持的旧版本/接口”与发行/回收计划；见 ADR §7，旧 refresh 兑换窗口提案为 0，禁止回滚复活旧 JWT。

## 本轮证据与交接

- `cd backend && go test ./internal/usecase/auth ./internal/interface/restful/middlewares -count=1`：PASS（auth 0.200s、middlewares 0.492s），仅为现有行为基线。
- `go doc github.com/iwen-conf/utils-pkg/jwt.TokenOptions` / `StandardClaims`：确认既有库支持 sid / jti，优先扩展 JWTService，未增加依赖。
- 设计覆盖 HTTP 与 MCP 两个独立续签入口、Web 本地退出、小程序轮换存储、OIDC 浏览器关联与绑定 sid、SSE 长连接撤销，以及改密 / 停用和刷新 / 登录的竞态。
- 难度：D3；同一会话不变量跨账号事务、双驱动、三类客户端、外部身份及长连接。当前卡只交 ADR；实施需按 004 分端、按统一事务边界拆切片，不在本卡改源码。
- 未决决策：ADR §2 的生产公共 Origin / TLS / 代理、零宽限与强制登录、SSE fetch 替代原生 EventSource 选型。004 / 005 的执行前置是四方批准，不是本卡 READY 或现有单测绿色。
- NOT_RUN：真实 Cookie / CSRF、浏览器多标签、OIDC / 微信、远程 PostgreSQL、目标部署与回滚，原因是本卡是设计阶段且当前没有这些目标环境的验收证据；签字与发布均未发生。
- 交接：批准后转 `arc-code` 执行 004，`arc-verify` 将 SC-01–15 绑定真实测试；其余无此依赖的 P0 继续推进。

## 应交付的证据

- `docs/` 中经过评审的 ADR；Threat Model 图；Session 数据模型草案；兼容与失败测试矩阵。

## 风险、兼容与明确不做

不要误把微信/OIDC 外部登录 session 与内部 Refresh Token 当成同一种东西。实现方案必须符合实际部署同源/跨域条件。

**不包含**：直接实现所有身份流程、以更换 IAM 产品替代安全设计。

> 取证规约：记录 branch、commit SHA、测试环境/数据库、fixture、实际输出、失败用例、回滚步骤、独立评审；不能因为任务卡写完或历史单测通过而改成 DONE。
