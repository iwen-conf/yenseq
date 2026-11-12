# YS-EX-001 · 公开注册旧身份冒用风险的失败先行回归

## 0. 直接执行施工单（优先按本节做，无须再问常规问题）

**把本节和 [统一执行手册](../17-no-questions-execution-handbook.md) 直接交给 Coding Agent。** 起始假设：已在仓库根目录、独立任务分支、测试环境；任何真实生产数据/外部审批一律不自动触碰。

**第一步：定位当前代码**

```bash
rg -n 'TestRegisterBindsLocalPasswordForOIDCUser|hasOIDCBinding|func \(s \*Service\) Register' backend/internal/usecase/auth
```

**第二步：先做什么**：保留现有 `TestRegisterBindsLocalPasswordForOIDCUser` 作为受影响历史证据，新增 `TestRegisterRejectsExistingOIDCAccountWithoutVerifiedOwnership`；fixture 设 OIDCSubject 非空、PasswordHash 为空、已有邮箱和昵称。

**第三步：具体怎么改**：本卡**只添加测试，不修改生产逻辑**。先确认旧正向测试通过，然后新负例应该 RED（当前漏洞分支会改 PasswordHash）；把原用户全部字段的前后快照及是否返回 Token 写入断言。

**第四步：执行这些命令并记录真实结果**

```bash
(cd backend && go test ./internal/usecase/auth -run 'TestRegisterBindsLocalPasswordForOIDCUser|TestRegisterRejectsExistingOIDCAccountWithoutVerifiedOwnership' -count=1)
```

**第五步：判断是否完成**：新负例在修复前稳定 RED、旧测试现状记录完整；只有收敛到 YS-EX-002 才能要求 GREEN。

**找不到文件/外部条件不足时如何继续**：如果源码与卡片不一致，先输出新旧两种结果及调用链；不要为了制造 RED 改坏实现。

**交付动作**：在任务分支保存实际 diff、最小复现或新测试、测试日志、对旧部署的兼容与回滚说明；开 PR 关联 YS-EX-001（001/002 复用现有 Issue #1）。不能运行的项写 `NOT_RUN`，需要第三方凭证的写 `BLOCKED_EXTERNAL`，**不允许把任务卡写完当 DONE**。

---

> 阶段：R0/W0 · 优先级：P0 · 建议负责人：BE 安全+QA · 规模初估：M（3–5 人日，待评估） · 状态：**REVIEW / PARTIAL**（2026-10-24 已取得 RED 并随 002 变绿；2026-10-25 整合进 008 候选；[执行证据](../task-evidence/YS-EX-001-002.md)、[整合证据](../task-evidence/YS-EX-001-002-integration.md)。未部署、未完成独立安全验收。）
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

- [x] 匿名请求用已存在 OIDC 邮箱注册：已记录修复前 RED，修复后原用户字段不变且没有认证结果。
- [x] 普通已存在邮箱、停用邮箱、归一化邮箱的重复注册无身份副作用。
- [x] SQLite 隔离测试中并发注册同一新邮箱只创建一个身份，失败不返回凭据；不等同 PostgreSQL 真库资格。
- [x] 新邮箱首次注册并登录成功；全部 fixture 为隔离假数据。

## 验收条件 / Definition of Done

- [x] 关键负例有稳定 fixture 与明确断言，能够重现风险；见执行证据。
- [x] 测试失败与通过状态标明基础 commit、工作树和隔离数据库；见执行证据。
- [ ] 安全复核确认未写入生产真实个人信息或 Token。

## 应交付的证据

- `auth/service_test.go` 下的安全回归测试 PR；RED 日志/测试说明；Issue #1 证据链接。
- 被保护的账号状态不变量及其它认证通路影响列表。

## 风险、兼容与明确不做

测试如果共用开发数据库可能污染真实用户；严格使用临时数据库，日志脱敏。并发测试应可重复，失败不能靠忽略 race 消除。

**不包含**：生产环境触发请求、立即上线修复、独立账户恢复接口。。

> 取证规约：记录 branch、commit SHA、测试环境/数据库、fixture、实际输出、失败用例、回滚步骤、独立评审；不能因为任务卡写完或历史单测通过而改成 DONE。
