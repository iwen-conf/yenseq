# YS-EX-005 · URL Token/持久化凭证/跨域授权的最小风险整改

> 阶段：R0/W1 · 优先级：P0 · 建议负责人：安全+Web+BE · 规模初估：L（建议拆为凭证与数据域两 PR） · 状态：**PLANNED / NOT_RUN**（未实施、未验收）
> 前置依赖：YS-EX-003。对应：[执行总计划](../11-execution-master-plan-2026Q4-2027Q1.md) · [总任务台账](../16-execution-task-register.md)。

## 用户问题与完成结果

缩小敏感访问凭证泄露渠道，并确保 Web、导出、附件、AI 查询及 SSE 数据都遵守真实用户与门店数据授权。

## 现有证据与修改入口

`middlewares/auth.go` 可读取 query token；Web AuthState 持久化 access/refresh；AI Query 有可选 LLM→SQLGuard 注入链；Scope 中间件存在但所有路径是否闭合未整仓实测。

- [`backend/internal/interface/restful/middlewares/auth.go`](../../../backend/internal/interface/restful/middlewares/auth.go)
- [`backend/internal/interface/restful/middlewares/scope.go`](../../../backend/internal/interface/restful/middlewares/scope.go)
- [`backend/internal/interface/restful/router/routes/ai_query.go`](../../../backend/internal/interface/restful/router/routes/ai_query.go)
- [`backend/internal/usecase/aiquery/main.go`](../../../backend/internal/usecase/aiquery/main.go)
- [`ui/src/lib/stores/auth-store.ts`](../../../ui/src/lib/stores/auth-store.ts)
- [`backend/internal/interface/restful/router/routes/backup.go`](../../../backend/internal/interface/restful/router/routes/backup.go)

路径仅为**当前源码核查/建议修改入口**，不是断言这些文件都必须修改。涉及数据库/接口改变前必须复核运行时注册、调用方、历史迁移及版本兼容。

## 实施步骤（按顺序提交可审 PR）

1. 列出所有接受 query token 的真实路由及调用者，特别是 SSE/附件；审查反向代理、访问日志、浏览器历史与 Referer 泄露面。
2. 针对 SSE 选择会话 Cookie 或限时/限用途流票据；普通 REST 停止从 URL 解析长期 Token，若破坏兼容写迁移期和告警。
3. 将 Web 长期 token 存储改为 ADR 批准方案，校核 XSS、CSRF、CORS、SameSite/HTTPS 配置。
4. 准备两个组织、各两个仓和门店、多个角色的隔离 fixture，逐条核验详情/list/导出/附件/AI/备份与 SSE。
5. 从 Router→Controller→Usecase→Repository 查授权链路和数据范围，发现具体缺失再补强并加负例；不能靠隐藏菜单。
6. 增加拒绝日志/request_id 与最低必要响应，拒绝越权时不透露其他组织业务对象是否存在。

## 测试设计：成功、拒绝、并发与故障恢复

- [ ] 普通 REST 带 query access_token 不应被默许（保留例外必须明确白名单与短票据）。
- [ ] 低权限角色替换 target store_id、doc_id、attachment_id 不能读其他组织数据。
- [ ] LLM SQL JOIN/嵌套查询/非法字段/超时/错误 SQL 的授权和只读约束继续生效。
- [ ] 已认证合法 SSE 收通知，未授权 SSE 不因 query token 泄露获取数据。

## 验收条件 / Definition of Done

- [ ] 凭证暴露面列表及每条整改记录具可复验证据。
- [ ] 两组织/多门店权限反例覆盖所有承诺的 REST/AI/导出/附件链路。
- [ ] Web 和移动端无敏感 token 日志/URL 回归，旧客户端迁移说明完整。

## 应交付的证据

- 威胁/接口清单、最小整改 PR（可拆）、跨域权限测试 fixture、请求日志保护与文档。

## 风险、兼容与明确不做

query-token 可能服务原生 EventSource；删除前必须查调用方并提供可运行替代。安全修复不能把用户数据隔离交给 UI 控制。

**不包含**：对 AI SQL 全面重新架构、新增泛化策略引擎或跨产品权限中心。。

> 取证规约：记录 branch、commit SHA、测试环境/数据库、fixture、实际输出、失败用例、回滚步骤、独立评审；不能因为任务卡写完或历史单测通过而改成 DONE。
