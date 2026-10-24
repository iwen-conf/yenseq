# YS-EX-001 · 公开注册旧身份冒用风险的失败先行回归

> 阶段：R0/W0 · 优先级：P0 · 建议负责人：BE 安全+QA · 规模初估：M（3–5 人日，待评估） · 状态：**PLANNED / NOT_RUN**（未实施、未验收）
> 前置依赖：无。对应：[执行总计划](../11-execution-master-plan-2026Q4-2027Q1.md) · [总任务台账](../16-execution-task-register.md) · [既有安全 Issue #1](https://github.com/iwen-conf/cloudpsi/issues/1)。

## 用户问题与完成结果

用隔离数据证明公开注册是否会改变已有 OIDC 身份账户，并把**未认证不得变更现有账户**写成稳定测试合同，为修复提供 RED 基线。

## 现有证据与修改入口

当前 `auth.Register` 在已有邮箱且带 OIDC subject、空密码的分支会设置本地口令并签发 Token；旧测试 `TestRegisterBindsLocalPasswordForOIDCUser` 将它视为成功。测试只能使用临时数据库和假账户，不在生产复现。

- [`backend/internal/usecase/auth/main.go`](../../../backend/internal/usecase/auth/main.go)
- [`backend/internal/usecase/auth/service_test.go`](../../../backend/internal/usecase/auth/service_test.go)
- [`backend/internal/interface/restful/controllers/auth.go`](../../../backend/internal/interface/restful/controllers/auth.go)
- [`backend/internal/interface/restful/router/routes/auth.go`](../../../backend/internal/interface/restful/router/routes/auth.go)

路径仅为**当前源码核查/建议修改入口**，不是断言这些文件都必须修改。涉及数据库/接口改变前必须复核运行时注册、调用方、历史迁移及版本兼容。

## 实施步骤（按顺序提交可审 PR）

1. 核实公开 `/auth/register` 路由及其实际鉴权中间件；梳理 User、IdentityBinding、OIDC 同步路径和邮箱大小写归一化规则。
2. 建立隔离 fixture：普通本地账户、仅 OIDC 账户（空 PasswordHash）、已停用账户、同邮箱不同大小写、无效邮箱；记录修改前数据库快照。
3. 编写匿名注册负例，断言既有用户 ID、PasswordHash、Nickname、IdentityBinding 和签发凭证**均不得变化**；记录当前失败结果（RED）。
4. 增加并发同邮箱两请求测试与一次性重复提交测试，确认不会产生双用户或错绑定；通过测试 helper 而非真实外部身份服务模拟。
5. 将测试映射到 Issue #1，附 RED 测试命令和必要的脱敏实际结果，交 YS-EX-002 修复；本卡不动生产认证行为。

## 测试设计：成功、拒绝、并发与故障恢复

- [ ] 匿名请求用已存在 OIDC 邮箱注册：原用户字段不变且不能获得原用户 token（当前预期 RED）。
- [ ] 普通已存在邮箱、停用邮箱、归一化邮箱的重复注册无身份副作用。
- [ ] 并发注册同一新邮箱最多创建一个合法身份，失败返回不泄露认证信息。
- [ ] 新邮箱的有效首次注册继续成功；测试不访问线上账户。

## 验收条件 / Definition of Done

- [ ] 关键负例有稳定 fixture 与明确断言，能够重现风险或提供与现状不一致的反证。
- [ ] 测试失败与通过状态标明 commit 和测试数据库，记录完整证据而非只给结论。
- [ ] 安全复核确认未写入生产真实个人信息或 Token。

## 应交付的证据

- `auth/service_test.go` 下的安全回归测试 PR；RED 日志/测试说明；Issue #1 证据链接。
- 被保护的账号状态不变量及其它认证通路影响列表。

## 风险、兼容与明确不做

测试如果共用开发数据库可能污染真实用户；严格使用临时数据库，日志脱敏。并发测试应可重复，失败不能靠忽略 race 消除。

**不包含**：生产环境触发请求、立即上线修复、独立账户恢复接口。。

> 取证规约：记录 branch、commit SHA、测试环境/数据库、fixture、实际输出、失败用例、回滚步骤、独立评审；不能因为任务卡写完或历史单测通过而改成 DONE。
