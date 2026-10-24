# 12 · 营序 R0/R1：安全、单据、库存与往来正确性实施设计

> 2026-10-24 · 工程设计初稿（执行前需 ADR/源码核查），**并非已经修复或验收**。以已有 Contract、Transaction Manager、Repositories 为起点，不为了重构而重新制造平行账本。关联 [Issue #1](https://github.com/iwen-conf/cloudpsi/issues/1)、[工作流](../../backend/internal/usecase/workflow/main.go)、[结算](../../backend/internal/usecase/settlement/main.go)。

## 一、设计原则与优先级

1. **账户控制权先正确**：未经本人验证，不能借公开注册重置或绑定已有账号。
2. **业务事实先提交，外部副作用后执行**：一个事务可以保证同数据库原子写；跨服务通知/微信 API 采用持久事件、幂等与恢复，而不是跨网络大事务。
3. **一笔业务只生效一次**：唯一业务操作 ID + 服务端业务幂等 + 数据库约束 + 合法状态迁移；前端按钮禁用不能构成幂等。
4. **可追溯而不是可任意改账**：单据、库存流水、收付款记录、审批和审计通过来源键关联；错误做冲正/退货/调整，不删除有效流水装作没发生。
5. **按粒度控制并发**：优先原子条件更新、实体版本/CAS、行级锁、唯一索引；根据 SQLite/Postgres 实际语义验证，**不对所有资金库存交易使用全局 SERIALIZABLE**。
6. **历史兼容**：已有客户数据库、旧包、旧 session、OIDC/微信账号和迁移链一律先验证再改；不引入未经批准的破坏式迁移。

## 二、R0-01：公开注册账户绑定的整改合同

**现状源码证据**：[auth.Register](../../backend/internal/usecase/auth/main.go) 在邮箱已有账号且已绑定 OIDC、无本地密码的分支中允许设置 PasswordHash 和签发 Token；[auth/service_test](../../backend/internal/usecase/auth/service_test.go) 存在同行为的正向测试。

### 新的安全不变量

- **Register 的目标只允许创建全新身份**：规范化邮箱已存在 => 409 或可避免账号枚举的统一响应，不得改写旧用户任何字段、不得为其签发 access/refresh。
- **本人主动添加本地登录**：必须先通过已认证会话并完成必要的近期重验证（例如原登录提供方重新认证）；绑定操作持有专门意图、唯一 nonce、过期、一次性消费；不可仅凭邮箱。
- **找回账户**与**绑定身份**是不同业务；找回流程必须证明邮箱或原有身份控制权，验证码/邮件链接需一次性且限速。
- **登录和禁用**：停用、冻结、外部身份解绑时强制满足会话失效政策；不可复用旧注册成功分支。
- **最小泄漏**：所有安全审计只记录账号 ID、请求 ID、操作、结果和原因码，不存明文口令、Token、验证码或完整敏感外部回调。

### 最小实施序列

1. RED：为已有 OIDC 用户 + 无本地密码、已存在普通用户、停用用户、并发同邮箱、大小写与空白邮箱分别写未认证注册反例；断言**没有持久副作用与凭证返回**。
2. GREEN：在 Register 的已有账号分支一律走安全拒绝；更改旧单测的错误期望。检查其他已有身份类型（微信绑定表、OnePassKey）不会从别的公开接口绕过。
3. 新增独立**已认证绑定流程**设计评审后实现（如需保留此产品能力），与注册 API 分离；后端不直接接受任意 user_id。
4. 安全回归：新用户注册、已有账号登录、OIDC 同步、微信绑定、账号停用/找回的 happy 和 negative 流都要过。
5. 运维：对现有“外部身份+本地密码”账户做**只读审计**，必要时按影响面制定密钥/会话撤销策略；生产绝不使用真实账户攻击复现。

### 质量门

测试 fixture：ExistingOidcNoPassword、ExistingLocal、ExistingDisabled、TwoRequestsSameEmail、WrongOwnerBind、ExpiredBindChallenge、ReplayedChallenge；任何一项出现旧账号 PasswordHash 或身份绑定变化即 FAIL。

## 三、R0-02：认证会话与令牌生命周期

**代码基线**：[认证 Controller](../../backend/internal/interface/restful/controllers/auth.go) 的 Refresh / Logout、[JWT 服务](../../backend/internal/infrastructure/support/security/jwt_service.go)、[Web Token Store](../../ui/src/lib/stores/auth-store.ts)、[请求鉴权](../../backend/internal/interface/restful/middlewares/auth.go)。

### 需签署的身份决策 ADR

| 决策 | 建议 | 必须解释的迁移 |
| --- | --- | --- |
| 访问令牌 | 短生命周期，含受信任身份/会话标识，权限数据服务端可撤销 | 现有 OIDC 与本地登录如何映射用户/会话 |
| 刷新令牌 | 每个设备一条可撤销 session / family；每次刷新**轮换**，重放旧 refresh 按策略撤销 family | 旧无状态 refresh 在过渡期如何失效/安全迁移，不静默永久兼容 |
| 服务端登出 | 撤销当前会话，另提供授权的全设备退出 | HTTP 成功必须反映撤销已提交，不能只清浏览器 Store |
| Web 端 | 优先评估 HttpOnly + Secure + SameSite Cookie，审查 CSRF 与反向代理边界 | 原 localStorage 中 refresh token 如何安全迁移/失效 |
| 小程序 | 小程序安全存储与服务端 Session 管理，明确微信绑定与本地身份关系 | 现有 Authorization Bearer 兼容和登录桥接 |
| 流式/SSE | 尽量不在 query string 传凭证；如受浏览器原生 SSE 限制，采用短时、限定用途的流式票据 | 老 API 使用 query token 的客户兼容/日志 |
| 高风险变更 | 改密、绑定微信、权限升级使用近期证明/必要 MFA | 旧客户端错误提示与失败恢复 |

**测试矩阵**：同设备正常轮换；旧 token 重用；两设备并行 refresh；响应丢失；账号停用；密码重置；角色修改；服务重启；cookie 过期/CSRF；旧版本升级；登出后 401；管理端/小程序分别核查。

**特别说明**：如选择严格的“旧 refresh 重用即撤销整族”，必须把网络响应丢失后要求重新登录的 UX 解释写清楚，不允许前端盲目复用旧票据造成自杀式登出。

## 四、R1-01：业务源、单据状态与账实不变量

### 数据事实与非事实

- 已有 [StockMovement](../../backend/internal/domain/entities/stock_movement.go) 记录商品、仓库、数量变化、来源单据、操作者，**不等于**已经证明并发与源唯一索引完备。
- 已有 [SettlementLedger](../../backend/internal/domain/entities/settlement_ledger.go) 将应收应付关联来源单据，已包括 Due/Settled/Outstanding 和唯一源/方向约束。
- [settlement.registerTx](../../backend/internal/usecase/settlement/main.go) **已经**通过 TxManager.Exec 将 ApplyTransaction 与 WriteAuditLog 包在一个事务中。升级方向是验证事务边界、约束、并发、反复提交与不同数据库行为；不能写成“结算没有事务”。
- [SQLite TxManager](../../backend/internal/infrastructure/gateways/persistence/sqlite/transaction.go) 与 [PostgreSQL 迁移](../../backend/internal/infrastructure/gateways/persistence/postgres/migrate.go) 已有基础；先读现有抽象，不能每个模块自造交易中间件。

### 库存不变量（需要规格化并测试）

- Inv-01：给定企业/门店权限范围、仓库、SKU、截止时点，业务可用数量与**合法已提交**库存流水汇总一致；不计草稿/驳回单据。
- Inv-02：来源单据业务动作 identity 唯一；同一动作失败重试不产生二次有效流水。若调拨合法包含多条流水，唯一键应包括**动作+明细/序号+方向**而不是粗暴限制“一单只能一条”。
- Inv-03：若禁止负库存，出库并发不得同时通过旧余额检查；数据库事务内按有效库存的条件更新/锁保证并发安全。
- Inv-04：盘点后若要修正余额，按“盘点快照时点 + 锁定范围 + 差异单”处理；另一仓库并发写不应被无谓全局阻塞。
- Inv-05：调拨出库→在途→签收→入库是分别确认的事实，运单取消和部分签收有专门补偿/异常处理，不凭已发运自动收货。

### 往来不变量

- Fin-01：每笔有效业务来源有明确方向和起始应收/应付，防重复来源。
- Fin-02：未结金额 = 应结金额 - 合法已收/已付 - 已批准减免/冲销等调整；所有金额单位使用最小货币单位，币种、含税/不含税口径固定。
- Fin-03：部分收款、超额收款、冲销与退款不能静默成负未结金额；确实支持预收款时必须另立模型及规则，不在本期偷偷当作普通收款。
- Fin-04：客户端手工登记“已收款”不代表接入银行/第三方支付或真实清算完成；界面、审计和对外文案要一致。
- Fin-05：若写业务台账与审计同事务不可同时成功，就不能回 200 且丢审计事实；实际失败与恢复语义由事务/运行数据验证。

## 五、R1-02：幂等与并发操作合同

按**业务意图**分层，不把 UI 随机按钮 key 当唯一保证：

1. Request-ID 只用于追踪，可重复不保证业务去重。
2. Idempotency-Key 用于同一个客户端原意图的重试：服务端在限定 scope（用户/企业/路由/业务）绑定请求摘要、状态、首次结果或可恢复引用。
3. 业务唯一键保护自然不能重复的事实，例如业务单号与有效记账动作来源，作为第二道防线。
4. 状态 CAS 保证只有合法旧状态能产生下一步副作用。
5. 数据库事务保证状态更新、业务流水、必要审计与幂等完成记录同进退；外部通知走持久化可重试事件。
6. 相同 key + 不同 payload 要 409；同 key + 同 payload 重试返回原效果/状态，绝不能直接再次入账。

### 并发实验

| 场景 | 输入 | 正确结果 |
| --- | --- | --- |
| 重放采购入库 | 相同请求并发 20 次 | 一份有效来源/流水，重复请求返回可恢复结果 |
| 两笔销售竞争最后 1 件库存 | 两个独立意图同时扣同仓同 SKU | 最多一笔成功，另一笔业务冲突或合法等待后失败 |
| 两个仓管同时盘点 | 同仓同商品不同基准时间 | 有冲突/重算提示，不静默覆盖较新的余额 |
| 重复审核 | 一个任务两人同版本通过/拒绝 | 只有一个合法状态迁移，第二个可得冲突/最新状态 |
| 部分收款/超额收款并发 | 余额 100，两条 60 记账 | 若不允许预收，至少一条拒绝或按合法规则处理，余额不负 |
| HTTP 200 丢失 | 首次 DB 已成功，客户端超时 | 用同 key 查回成功，不生成第二张单 |
| 审计失败 | 业务变更前/提交中注入审计写失败 | 不产生业务成功但无必要审计的状态 |
| SQLite busy / PostgreSQL serialization/unique conflict | 数据库层竞争 | 明确重试预算与分类，非法无限重试禁止 |

## 六、R1-03：审批/调拨/发运的原子性和失败恢复

### 当前值得验证的具体源代码

[storetransfer.Create](../../backend/internal/usecase/storetransfer/main.go) 先调用 docs.Create，后调用 workflow.Start；[workflow.Service](../../backend/internal/usecase/workflow/main.go) 有写入实例、任务和批准/拒绝回调。此段未证实共享完整事务，因此**这是强优先级故障注入点，不是线上已发生事故**。

### 设计评审必须裁决的方案

- **方案 A：同一个数据库事务**，在创建业务单时一并创建必需工作流实例/任务与审计，适合相关 Repo 共用一个事务边界且无网络副作用；要确保代码中不在事务外保存半完成对象。
- **方案 B：持久化待处理意图 / Outbox + 幂等启动**，适合无法同事务写入的模块或要调用外部服务：先提交业务草稿+待办命令，后台执行工作流启动，失败可见、可重试、达到上限人工干预。
- **禁止方案**：创建单据成功但 workflow.Start 失败后只返回 500，既无补偿也无恢复/可观察状态；同时不能“回滚”已被后续人工操作的业务事实。

### 需要实测的故障时间点

事务建立前、单据写之后/流程写之前、任务创建途中、批准更新后/回调前、库存动作成功后/通知失败、事务 commit 后/HTTP 返回前、进程崩溃重启、并行审批冲突、撤销/补审。

**验收**：所有路径有可恢复状态与明确操作者；没有不可见孤儿流程或同一流程导致的重复库存/往来副作用。

## 七、按代码边界实施的任务及 PR 顺序

| PR 切片 | 改造面 | 限定范围 | 必交证据 |
| --- | --- | --- | --- |
| SEC-01 | auth.Register + tests | 只堵匿名接管，不把 OIDC 重写 | before/after 反例、兼容注册测试 |
| SEC-02 | Session store、JWT、登录/刷新/退出 Controller | 数据库迁移与前端适配分步，安全 cookie ADR | 设备会话矩阵、旧客户端过渡与回滚 |
| DATA-01 | purchase/sales/inventory | 用既有数据结构定义库存可重算 fixture，先失败测试 | SQLite 与已声明正式支持的 PostgreSQL 各类 SQL 断言 |
| DATA-02 | settlement/shared ApplyTransaction | 现有事务的并发/幂等补洞，不能复制第二本账 | 部分收款、冲销、超额、双提交场景 |
| DATA-03 | storetransfer/workflow/shipment | 先重现孤儿状态，再加事务或持久恢复 | 故障注入 + 审计与库存对账 |
| SEC-03 | auth scope + AI SQL/export/attachment | 两组织/两门店越权攻击矩阵（隔离环境） | 失败用例与权限快照 |
| OPS-01 | data migration + backup | 确认 SQLite、Postgres 实际支持边界 | 新库恢复、附件和身份核对 |

## 八、什么时候阻断发布

**必须阻断**：可被匿名绑定旧账户；旧 Refresh 登出后仍可使用且策略不允许；跨店越权；合法并发使库存/应收不变量破坏；重大业务操作双入账；无可恢复的半完成状态；恢复不出客户数据；发布物版本无法对应证据。

**可接受但需公示**：单实例进程内实时推送边界、无法在无网络时使用小程序、尚未提供复杂多币种/批次效期等非首发范围；不能把后者包装为“系统安全性缺陷”。

## 九、验收归档模板（复制到 PR/Issue）

- 验收 ID / 产品工作项 / 功能范围 / 负责人 / 提交 SHA
- 客户端版本、服务端版本、数据库驱动/版本、组织/仓库/SKU fixture
- 初始余额、原单据状态与期望不变量
- 测试步骤（包括并发、网络超时、进程重启、异常注入）
- 实际 HTTP 结果、数据库断言、审计/日志 request_id、最终余额
- 通过/未通过/未执行，影响范围与回滚方案
- 第二人审阅签名、产品验收结论与复验日期

**不得凭单元测试绿色代替目标数据库与真实升级环境验证。**
