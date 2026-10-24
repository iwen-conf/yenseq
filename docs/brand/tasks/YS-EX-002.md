# YS-EX-002 · 修复匿名注册绑定既有身份并保留合法注册

> 阶段：R0/W0 · 优先级：P0 · 建议负责人：BE 安全 · 规模初估：M（3–5 人日） · 状态：**PLANNED / NOT_RUN**（未实施、未验收）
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

- [ ] 已有 OIDC、微信或本地账户的匿名同邮箱 Register 不会写原账户或返回有效 Token。
- [ ] 新用户创建后仍可按当前正常流程登录；并发同邮箱新注册只能成功一次。
- [ ] 已有 OIDC 账户正常通过真实身份提供方登录，受影响旧客户端得到明确、非越权错误。
- [ ] 服务写入失败或重试不会产生半绑定状态；审计不包含密码或 Token。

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
