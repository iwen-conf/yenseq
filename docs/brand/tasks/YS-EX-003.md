# YS-EX-003 · Session/Refresh/Logout 威胁模型与安全 ADR

> 阶段：R0/W0–W1 · 优先级：P0 · 建议负责人：BE 安全+架构+Web · 规模初估：M（3–5 人日） · 状态：**PLANNED / NOT_RUN**（未实施、未验收）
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

- [ ] 设计级用例覆盖单设备/全设备登出、refresh 并发、旧令牌重放、凭证被盗模拟。
- [ ] Web Cookie 设置 Secure/HttpOnly/SameSite 后的 CSRF/跨域与反向代理方案可实施。
- [ ] 小程序和现有 OIDC 连接能够迁移，老客户端失败具合理引导而不是永久授权。

## 验收条件 / Definition of Done

- [ ] ADR 含安全不变量、状态迁移、API/数据库协议、风险与替代方案。
- [ ] 安全、后端、Web/小程序和运维对兼容与回滚签字。
- [ ] 明确“不支持的旧版本/接口”与发行/回收计划。

## 应交付的证据

- `docs/` 中经过评审的 ADR；Threat Model 图；Session 数据模型草案；兼容与失败测试矩阵。

## 风险、兼容与明确不做

不要误把微信/OIDC 外部登录 session 与内部 Refresh Token 当成同一种东西。实现方案必须符合实际部署同源/跨域条件。

**不包含**：直接实现所有身份流程、以更换 IAM 产品替代安全设计。。

> 取证规约：记录 branch、commit SHA、测试环境/数据库、fixture、实际输出、失败用例、回滚步骤、独立评审；不能因为任务卡写完或历史单测通过而改成 DONE。
