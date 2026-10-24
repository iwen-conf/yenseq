# YS-EX-004 · 可撤销 Refresh 轮换与真实登出闭环

## 0. 直接执行施工单（优先按本节做，无须再问常规问题）

**把本节和 [统一执行手册](../17-no-questions-execution-handbook.md) 直接交给 Coding Agent。** 起始假设：已在仓库根目录、独立任务分支、测试环境；任何真实生产数据/外部审批一律不自动触碰。

**第一步：定位当前代码**

```bash
rg -n 'Refresh|Logout|Issue|Verify|Bearer' backend/internal/interface/restful/controllers/auth.go backend/internal/infrastructure/support/security/jwt_service.go
```

**第二步：先做什么**：依据 003 已批准的会话字段建独立迁移与 Repo，先写 refresh 重放、登出后续签、停用账号三种负例。

**第三步：具体怎么改**：分三个 PR：A 持久 session/refresh token hash 与迁移；B Controller 原子轮换、logout revocation；C Web 存储刷新及小程序迁移。旧 refresh 处理窗口必须短时明确且可停止，不能无期限兼容。

**第四步：执行这些命令并记录真实结果**

```bash
(cd backend && go test ./internal/usecase/auth ./internal/interface/restful/controllers/... -count=1 && go test ./... -count=1)
(cd ui && npm run typecheck && npm test && npm run build)
```

**第五步：判断是否完成**：一次 refresh 生成的新票据可用而旧票据重放不可续签；两设备/重启/响应丢失行为符合 ADR，Logout 真正写入撤销记录，Web 回归绿。

**找不到文件/外部条件不足时如何继续**：数据库迁移不可兼容时先交兼容桥接/强制重新登录方案，在隔离库验证前停止部署；不直接编辑生产会话记录。

**交付动作**：在任务分支保存实际 diff、最小复现或新测试、测试日志、对旧部署的兼容与回滚说明；开 PR 关联 YS-EX-004（001/002 复用现有 Issue #1）。不能运行的项写 `NOT_RUN`，需要第三方凭证的写 `BLOCKED_EXTERNAL`，**不允许把任务卡写完当 DONE**。

---

> 阶段：R0/W1 · 优先级：P0 · 建议负责人：BE 安全+Web · 规模初估：L（6–10 人日，可能拆分） · 状态：**PLANNED / NOT_RUN**（未实施、未验收）
> 前置依赖：YS-EX-003。对应：[执行总计划](../11-execution-master-plan-2026Q4-2027Q1.md) · [总任务台账](../16-execution-task-register.md)。

## 用户问题与完成结果

使“注销、停用、改密”能从服务端收回当前或所有设备的续签能力，旧 Refresh 不能无限复用；Web/小程序有清晰恢复交互。

## 现有证据与修改入口

`auth.Refresh` 基于 token service 的当前逻辑；`auth.Logout` 尚无确认的服务端撤销持久层，客户端 Store 存长期 token。已有 JWTService，必须复用合理接口，不新建平行账户系统。

- [`backend/internal/interface/restful/controllers/auth.go`](../../../backend/internal/interface/restful/controllers/auth.go)
- [`backend/internal/infrastructure/support/security/jwt_service.go`](../../../backend/internal/infrastructure/support/security/jwt_service.go)
- [`backend/internal/usecase/auth/main.go`](../../../backend/internal/usecase/auth/main.go)
- [`ui/src/lib/stores/auth-store.ts`](../../../ui/src/lib/stores/auth-store.ts)
- [`backend/internal/infrastructure/gateways/persistence/sqlite/schema.go`](../../../backend/internal/infrastructure/gateways/persistence/sqlite/schema.go)
- [`backend/internal/infrastructure/gateways/persistence/postgres/migrations`](../../../backend/internal/infrastructure/gateways/persistence/postgres/migrations)

路径仅为**当前源码核查/建议修改入口**，不是断言这些文件都必须修改。涉及数据库/接口改变前必须复核运行时注册、调用方、历史迁移及版本兼容。

## 实施步骤（按顺序提交可审 PR）

1. 按批准 ADR 将 session 与 refresh hash/family 建表和索引（先做 migration up/兼容/回滚评估），不保存明文 Refresh Token。
2. 扩展登录签发会话标识与可校验 Refresh 凭据；refresh 操作在数据库事务中验证旧票据、轮换并更新家族状态。
3. 实现 Logout 当前设备以及受授权的全设备撤销；账号停用/密码重置触发失效策略（短效 access 与撤销窗口需说明）。
4. 改 Web token 存储与刷新单飞逻辑，明确对 CSRF 和 XSS 的防护；小程序单独适配 Bearer，不依赖浏览器 Cookie 细节。
5. 兼容部署：旧刷新票据迁移/失效窗口、回滚时新旧版本行为和升级用户引导写清楚，分阶段发布。
6. 添加指标/告警：refresh_reuse、revoked_refresh_attempt、logout_revocation_failure，严禁打出原始 token。

## 测试设计：成功、拒绝、并发与故障恢复

- [ ] 单设备正常刷新后旧 Refresh 再次使用被阻止；不同载荷/并发复用不造成两张有效会话。
- [ ] 登录两设备，退出一个不误踢另一个，全设备退出都不能续签。
- [ ] 服务端重启、客户端丢刷新响应、重复点击退出、停用账号后均产生安全可解释结果。
- [ ] 旧 JWT 用户升级、Web 多标签、微信登录/绑定、OIDC 同步的回归通过；敏感存储不泄漏。

## 验收条件 / Definition of Done

- [ ] 服务端撤销真实持久化且由验证逻辑强制执行，不是仅返回成功。
- [ ] 会话安全测试矩阵及兼容/回滚有真实执行证据，安全 owner 批准。
- [ ] 可追踪设备会话/撤销日志，日志脱敏且默认最小权限。

## 应交付的证据

- 数据库迁移、认证/刷新/注销实现、Web 适配、测试与监控字段、升级说明。

## 风险、兼容与明确不做

旧 Refresh 不可在回滚后不受控地复活；任何兼容窗口要写明期限并经安全审查。大量并发失败不应导致全站登出风暴。

**不包含**：全面 SSO 产品、依赖 Authgebra 改写本项目身份。。

> 取证规约：记录 branch、commit SHA、测试环境/数据库、fixture、实际输出、失败用例、回滚步骤、独立评审；不能因为任务卡写完或历史单测通过而改成 DONE。
