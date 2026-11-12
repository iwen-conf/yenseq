# YS-EX-002 · 修复匿名注册绑定既有身份并保留合法注册

## 0. 直接执行施工单（优先按本节做，无须再问常规问题）

**把本节和 [统一执行手册](../17-no-questions-execution-handbook.md) 直接交给 Coding Agent。** 起始假设：已在仓库根目录、独立任务分支、测试环境；任何真实生产数据/外部审批一律不自动触碰。

**第一步：定位当前代码**

```bash
rg -n 'hasOIDCBinding|PasswordHash =|EMAIL_EXISTS|Register\(' backend/internal/usecase/auth backend/internal/interface/restful/controllers/auth.go
```

**第二步：先做什么**：先运行 001 的安全负例并确认它仍然失败。保留正常创建新账户与已登录的 OIDC/微信流程。

**第三步：具体怎么改**：在 `Register` 遇已有邮箱时统一返回已有账户拒绝逻辑，**移除**可直接为已有 OIDC 用户设置本地密码并签发 Token 的分支；调整旧测试预期并核查 Controller 错误码映射。

**第四步：执行这些命令并记录真实结果**

```bash
(cd backend && go test ./internal/usecase/auth -count=1 && go test ./internal/interface/restful/controllers/... -count=1)
```

**第五步：判断是否完成**：既有 OIDC 用户的 PasswordHash、Nickname、身份绑定不被匿名注册改变；新邮箱注册和正常第三方登录绿色；风险 Issue #1 附安全回归。

**找不到文件/外部条件不足时如何继续**：当前路由或异常码不同则保持已公开 API 错误合同，优先杜绝旧账号副作用；不能为了兼容恢复漏洞。

**交付动作**：在任务分支保存实际 diff、最小复现或新测试、测试日志、对旧部署的兼容与回滚说明；开 PR 关联 YS-EX-002（001/002 复用现有 Issue #1）。不能运行的项写 `NOT_RUN`，需要第三方凭证的写 `BLOCKED_EXTERNAL`，**不允许把任务卡写完当 DONE**。

---

> 阶段：R0/W0 · 优先级：P0 · 建议负责人：BE 安全 · 规模初估：M（3–5 人日） · 状态：**REVIEW / PARTIAL**（2026-10-24 最小修复及本地回归已执行；2026-10-25 整合进 008 候选；[执行证据](../task-evidence/YS-EX-001-002.md)、[整合证据](../task-evidence/YS-EX-001-002-integration.md)。待正式制品、真实身份提供方/客户端及安全验收，未部署。）
> 前置依赖：YS-EX-001。对应：[执行总计划](../11-execution-master-plan-2026Q4-2027Q1.md) · [总任务台账](../16-execution-task-register.md) · [既有安全 Issue #1](https://github.com/iwen-conf/cloudpsi/issues/1)。

## 用户问题与完成结果

公开注册不得为现有外部身份用户设置新密码或签发既有身份的登录 Token；兼容合法新用户注册和 OIDC/微信已有绑定路径。

## 现有证据与修改入口

`auth.Register` 对 `GetByEmail` 命中已有账号时存在自动设置 `PasswordHash`/`Nickname` 的支路；Controller 已有 `EMAIL_EXISTS` 响应。优先最小补丁，认证架构重构另列后续任务。

- [`backend/internal/usecase/auth/main.go`](../../../backend/internal/usecase/auth/main.go)
- [`backend/internal/usecase/auth/service_test.go`](../../../backend/internal/usecase/auth/service_test.go)
- [`backend/internal/interface/restful/controllers/auth.go`](../../../backend/internal/interface/restful/controllers/auth.go)
- [`backend/internal/usecase/auth/oidc.go`](../../../backend/internal/usecase/auth/oidc.go)
- [`backend/internal/usecase/auth/wechat.go`](../../../backend/internal/usecase/auth/wechat.go)

路径仅为**当前源码核查/建议修改入口**，不是断言这些文件都必须修改。涉及数据库/接口改变前必须复核运行时注册、调用方、历史迁移及版本兼容。

## 实施步骤（按顺序提交可审 PR）

1. 依照 YS-EX-001 的 RED fixture 冻结期望；确认 `GetByEmail` 的竞态、已有邮箱判定与建新用户唯一约束。
2. 移除公开 Register 对已有账户更新本地密码并签发凭证的逻辑；返回既有错误合同或符合账号枚举风险评审的统一响应。
3. 将原 `TestRegisterBindsLocalPasswordForOIDCUser` 正向测试改为未授权拒绝，并覆盖本地/OIDC/微信组合。
4. 如果业务确需 OIDC 用户自行启用本地密码，单独起经过已登录和近期重验证的绑定/恢复流程 ADR，**不在 Register 偷渡实现**。
5. 跑 `go test` 对认证、相关 Controllers 和业务套件进行回归，检查 API 错误提示和旧客户端；生成最小安全补丁与回滚说明。

## 测试设计：成功、拒绝、并发与故障恢复

- [x] 已有 OIDC、微信、OnePassKey、本地及停用账户的匿名同邮箱 Register 不写原账户、不返回 Token；已在008候选用隔离SQLite HTTP验证。
- [x] 新用户创建后可登录；SQLite并发同邮箱新注册只有一次成功，重试拒绝。
- [ ] 已有 OIDC 账户正常通过真实身份提供方登录，受影响旧客户端得到明确、非越权错误。
- [x] 隔离HTTP Create故障返回500且无账号/凭据，移除故障后重试成功；本变更未添加认证日志。

## 验收条件 / Definition of Done

- [ ] YS-EX-001 全部负例变绿，并提供不绕过安全策略的合法绑定设计。
- [ ] 登录/注册 API 与 Web/小程序兼容验证通过，已部署版本影响面与升级步骤有记录。
- [ ] Issue #1 独立复验，安全 owner 同意关闭阻断前不得标 DONE。

## 应交付的证据

- 最小变更 PR、回归测试记录、数据库副作用断言、补丁版本/回滚说明。
- 必要时独立后续身份绑定/恢复 Ticket，不在本任务膨胀。

## 风险、兼容与明确不做

公开 Register 的返回码变更可能影响前端流程或提示；兼容和安全响应取舍必须显式评审。账户恢复不能“只给邮箱就设密”。

**不包含**：全面迁移 OIDC 服务商、换 IAM 中心、构建完整 MFA 产品。。

> 取证规约：记录 branch、commit SHA、测试环境/数据库、fixture、实际输出、失败用例、回滚步骤、独立评审；不能因为任务卡写完或历史单测通过而改成 DONE。
