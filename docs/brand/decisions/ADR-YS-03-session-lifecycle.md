# ADR-YS-03 · 会话、刷新轮换与撤销

- 日期：2026-10-24；状态：**PROPOSED / READY，未批准、未实施**。
- 来源：[YS-EX-003](../tasks/YS-EX-003.md)、[004](../tasks/YS-EX-004.md)、[005](../tasks/YS-EX-005.md)、[身份安全合同](../12-security-data-integrity-plan.md)。
- 事实基线：HEAD `9622e650423cc6d9c58422af6071e69517cf08c0`，`task/YS-EX-001-002` 工作树，包含尚未提交的[注册修复](../task-evidence/YS-EX-001-002.md)。本阶段只新增设计和更新文档，不改变该修复或任何运行代码。
- 消费者：后端认证、Web、小程序、MCP、运维与安全验收人。
- 成功标准：所有令牌发行和续签路径有归属；明确撤销边界、失败与恢复、API / 存储草案及至少八类验收场景；四方评审后才进入 004 / 005。

## 1. 已核实的现状

下列为源码事实，不能当作生产环境或攻击实测结论。路径行号以本工作树为准。

| 流程 | 当前行为与证据 | 设计必须触达的位置 |
| --- | --- | --- |
| 密码注册 / 登录、微信、OIDC、OnePassKey | 认证服务通过 `issueTokens` 签发两类 JWT；[auth/main.go](../../../backend/internal/usecase/auth/main.go):972、[装配](../../../backend/internal/wire/usecases.go):84；JWT TTL 目前在[dependencies.go](../../../backend/internal/wire/dependencies.go):170 固定为 1 小时 / 30 天 | 所有签发入口统一创建内部设备会话；外部身份验证通过后也要检查当前用户状态 |
| 已登录的身份绑定 | [auth/main.go](../../../backend/internal/usecase/auth/main.go) 的 `BindWechatCode` / `BindOIDCProfile` 也返回 AuthResult | 绑定返回保留原 family 和原认证时间；只更新用户 / 短效 access，不冒充一次原身份重新验证，不重置 refresh。客户端不能因响应未带 refresh 就清空当前凭据 |
| HTTP refresh / logout | [auth.go](../../../backend/internal/interface/restful/controllers/auth.go):139–174：refresh 解析 JWT 后直接签 access，不查账号或数据库会话；logout 只返回成功 | 应用服务负责事务、轮换和撤销；Controller 只做传输映射 |
| 受保护请求 | [Auth](../../../backend/internal/interface/restful/middlewares/auth.go):23 验 access 类型；[LoadCurrentUser](../../../backend/internal/interface/restful/middlewares/current_user.go):20 检查账号存在及 active；[manager.go](../../../backend/internal/interface/restful/router/manager.go):69 组合到认证与授权组 | 保留现有角色 / scope 链，增加内部会话存活检查；公开 refresh 不能依赖此组补足状态检查 |
| Web 持有与刷新 | [auth-store.ts](../../../ui/src/lib/stores/auth-store.ts):21–63 持久化 access / refresh；[client.ts](../../../ui/src/lib/api/client.ts):35–94 只在同一 JS 模块单飞、只更新 access | 去除浏览器长期 refresh 存储；跨标签互斥刷新、清理旧存储、刷新页面后的会话恢复 |
| Web / 小程序退出 | [user-menu.tsx](../../../ui/src/shell/topbar/user-menu.tsx):22 只清本地；[miniapp auth.ts](../../../miniapp/src/services/auth.ts):32 吞掉 logout 失败再清本地 | 区分“本地已清除”“服务端已撤销”“撤销结果未知” |
| 小程序 | [request.ts](../../../miniapp/src/services/request.ts):78、[storage.ts](../../../miniapp/src/utils/storage.ts):28：Taro 存两类令牌，JSON refresh，只更新 access；微信 code 与官方账号绑定另有通路 | 保留非浏览器 Bearer 传输，轮换后同时写新 refresh；外部微信 session_key 不变成内部会话令牌 |
| OIDC 回调 | [auth_oidc.go](../../../backend/internal/interface/restful/controllers/auth_oidc.go):100–140 将内部 access / refresh 写 URL fragment；[oidc.go](../../../backend/internal/usecase/auth/oidc.go):32、97–200 的 state 在进程 map 中，含绑定用户 ID、默认 10 分钟 TTL | Web Cookie 交付替代长期令牌 fragment；state / 重启 / 多实例 / 绑定原会话另行验收 |
| SSE | [use-live-sync.ts](../../../ui/src/lib/hooks/use-live-sync.ts):13–43 用固定 access 的 query URL 建 EventSource；[live_sync.go](../../../backend/internal/interface/restful/controllers/live_sync.go):27–64 只在建连时鉴权，25 秒 heartbeat 不重验 | 建连及已连流均需验证撤销、停用、到期；移除长期 query 凭据前先更换客户端传输 |
| MCP | [mcpsession/main.go](../../../backend/internal/usecase/mcpsession/main.go):25、83、133：保存明文内部令牌到内存，自己续签、删除内存 handle；[wire/usecases.go](../../../backend/internal/wire/usecases.go):182 装配内存 store | MCP 不能保留独立续签旁路；删除 handle 与内部会话撤销必须一致 |
| 停用 / 改密 | [useradmin/main.go](../../../backend/internal/usecase/useradmin/main.go):489、569 更新 users 并记审计，没有撤销设备 family | 复用现有授权及 TxManager，在同事务撤销所有目标用户会话 |

依赖能力已现场核对：`go doc github.com/iwen-conf/utils-pkg/jwt.TokenOptions` / `StandardClaims` 显示已有 `SessionID` / `sid` 与 `TokenID` / `jti`；可扩展现有 JWTService 传入这些选项，无须第二套 JWT 或新库。`go doc -src ...TokenManager.ValidateToken` 显示有进程缓存与黑名单；它们不能替代持久会话检查。新协议签发时显式提供 CSPRNG 令牌 ID，不依赖库默认的时间戳 ID。

## 2. 边界、方案与未决条件

本 ADR 不做 IAM 更换、设备指纹、IP 绑定、套餐权限、生产会话迁移或已盗账号归因。`client_type` 仅区分现有 Web / 小程序 / MCP 传输，不是用户角色、组织、门店或授权键；设备别名只用于提示，不能决定权限。

| 方案 | 收益 | 代价与取舍 |
| --- | --- | --- |
| **A：沿用 JWT，增加持久设备 family 与 refresh 哈希轮换**（推荐） | 复用现有用户、JWT、TxManager 和授权链；撤销跨重启、跨实例生效；最少协议迁移 | 每次认证 / 续签都查主库会话；需要两张会话相关表与全部调用方更新 |
| B：完整 BFF / 纯服务端 Web session | 浏览器不持有内部业务 access，集中传输 | 仍须适配小程序 / MCP；引入额外代理边界和更多接口迁移，不选作本期默认 |
| C：只缩短 JWT TTL 或内存黑名单 | 改动较少 | 不解决登出续签、重启、多实例和改密后的收回；不能满足 004 |

**推荐合同**：A；一设备一 family，单次使用 refresh，**重放宽限为 0**。刷新响应丢失后不重发后继凭据，重新登录；不要为“恢复旧请求”保存明文 refresh 或允许旧 token 再签 access。撤销仅作用于该 family，只有明确的全设备退出、账号停用、改密影响该用户全部 family，不按 IP 或全系统批量踢人。

以下是评审输入，不是默认已经成立的事实：

1. **生产 Web 同源及 TLS / 代理**：配置有同源意图（[lzc-manifest.yml](../../../lzc-manifest.yml):13–15；[vite.config.ts](../../../ui/vite.config.ts):14–21），没有真实 HTTPS、Host、Cookie 路径与代理信任证据。生产 Cookie 模式要求运维确认受控的公共 Origin；优先复用已有 `--frontend-base-url` 作为显式基准，不能信任任意请求的 Host / X-Forwarded-*。当前 CORS 仅放行 localhost / 127.0.0.1（[cors.go](../../../backend/internal/interface/restful/middlewares/cors.go):30）。
2. **安全 owner 接受零宽限 / 强制重新登录**：本提案优先拒绝重放，丢响应及并发 loser 需重新认证；客户端跨标签协调与用户提示必须联合验收，不以通用重试隐藏结果未知。
3. **Web SSE 传输选型**：005 原施工单列 Cookie 或短流票据；本提案优先评审更小的 `fetch + Authorization` 流读取，复用现有 access，避免新增票据发行与存储。它是待评审的替代方案，尚未覆盖 005 的原指令；未批准前不能按此改实现。短时单用途流票据仍是保留原生 EventSource 时的替代方案，不能直接拿长期 refresh Cookie 当业务访问凭证。

Cookie 条件不满足时仍可实施服务端 family / 撤销；Web 仅采用内存 Bearer 的替代方案，刷新页面重新登录，不把长期 refresh 悄悄回落到 localStorage。当前未批准任一替代部署，不以本段解锁发布。

## 3. 安全不变量与威胁模型

这些编号是本 ADR 的验收标识，不是已经实现的状态或运行结论。

| ID | 必须成立的结果 | 主要威胁与检查点 |
| --- | --- | --- |
| SS-01 | JWT 签名、类型、sub、sid、jti、到期均有效，且 user active、family 存活，才接受访问 | 停用、删除账号、旧 JWT、缓存过期值；拒绝 refresh 充当 access |
| SS-02 | 一个 family 只有一个当前可用 refresh；每次成功轮换消耗旧票据 | 两实例竞争、重放、同设备双刷新；数据库条件更新和受影响行数判定 |
| SS-03 | 已消费的**已知正确哈希**被重放时，撤销该 family 并提交后返回失败；未知哈希不能触发撤销 | 猜 sid / jti 造成 DoS；撤销事务因返回业务错误而被回滚 |
| SS-04 | 单设备退出不影响另设备；全设备退出、停用、改密与撤销在同事务生效 | A 退出误踢 B、改密和并行续签竞态；只更新 users 未撤销会话 |
| SS-05 | 未确认提交、签名或存储失败均不能给客户端发送新凭据；撤销失败不能回成功 | DB 断连、提交结果未知、进程崩溃、MCP 删除错误被吞 |
| SS-06 | 长期 refresh 不出现在 Web JS 存储、URL、日志、导出或 API 错误里；DB 只存其哈希 | XSS 窃取长期凭据、URL / Referer / 代理日志泄露、备份读取 |
| SS-07 | Cookie 认证动作须验证受信 Origin 与 CSRF 请求意图，CORS 不能任意反射 Origin | 登录 CSRF、同站恶意子域、跨站 POST、跨源 Cookie |
| SS-08 | MCP 不可绕过统一续签 / 状态检查；SSE 撤销后有明确关闭上限 | 只修 HTTP 的旁路、长连接在停用后继续收事件 |
| SS-09 | 重新启用账号、恢复备份、回滚或切实例都不能让已撤销 family 复活 | 旧制品重新接受无 sid token、旧数据库快照复活凭据 |

```mermaid
flowchart LR
  U[Web / 小程序 / MCP] --> P[已验证的密码或外部身份]
  P --> A[统一认证 usecase]
  A --> DB[(users + 持久会话 / refresh 哈希)]
  A --> J[既有 JWTService: sub / sid / jti]
  U --> R[Refresh / Logout]
  R --> A
  U --> G[访问与 SSE 鉴权]
  G --> DB
  G --> S[既有角色 / scope / 业务服务]
  X[停用 / 改密 / 全设备退出] --> DB
```

外部 OIDC provider session、微信 code / session_key、OnePassKey 网关身份与内部 family 分属不同信任边界。内部退出不承诺退出外部 provider；再次走外部登录是新认证，可创建新 family。OIDC state 除随机、短时、一次性外，须与发起浏览器的 HttpOnly / Secure / SameSite=Lax 关联 Cookie 做服务端哈希匹配，防止攻击者把自己的合法 state / code 交给另一个浏览器完成登录；仅有 state 在服务端存在并不证明浏览器关联。OIDC 绑定 state 还绑定发起的内部 sid，在回调再次检查用户与该会话，不仅信任历史 BindUserID；重启丢 state 明确要求重试，不自动认定认证成功。OnePassKey 头的来源仍须由受控网关保证，直接外来同名头不能作为已验证身份；该信任边界需要运维确认。

## 4. 候选存储合同（尚无迁移）

以下表名、字段和枚举为**提案**，不是当前数据库事实。004-A 才创建新迁移；不改已应用迁移。两类数据库必须执行相同不变量，不能因当前有代码就宣传 PostgreSQL 已通过。

**`auth_sessions`（设备 family）**：

| 字段 | 约束 / 用途 |
| --- | --- |
| `session_id` | 服务端 CSPRNG 唯一 ID，主键；JWT `sid`。本期一 session 一 family，`family_id` 是它的逻辑别名，不重复存相同列 |
| `user_id` | 引用现有 users.id，非空且不可改；索引 `(user_id, revoked_at)`；不带入新组织 / 门店语义 |
| `client_type` | 非空白名单：`web` / `miniapp` / `mcp`，源于本仓三个调用者；只影响令牌交付，不影响身份权限 |
| `current_generation` | 非负整数、创建为 0；轮换用比较并更新，不能倒退 |
| `created_at`, `expires_at` | UTC；推荐绝对 family 生命周期 30 天，轮换不延长。新 access 推荐 5 分钟且不得超过 family 到期；均为待批准常量，不声称当前已有配置键 |
| `authenticated_at` | 近期**原身份**验证的持久证据，可空且不可由刷新 / 绑定 / token iat 延长。密码登录取服务端验证成功时间；外部身份只有能验证 provider auth_time 及近期重新验证要求时才填；仅收到 SSO code 或 OnePassKey 头不填，不能假设刚发生人工验证 |
| `revoked_at`, `revocation_reason` | 未撤销为空；仅从未撤销变为撤销，禁止重新激活。原因集合由 004 的强类型定义落实，至少区分退出、全退出、重放、停用、改密 |
| `last_seen`, `device_alias` | last_seen 在成功续签更新，不在每次业务读写；别名可空、至多 128 字符，无设备指纹 / 授权含义 |

**`auth_refresh_tokens`（各代票据及消费留痕）**：

| 字段 | 约束 / 用途 |
| --- | --- |
| `token_id` | CSPRNG 至少 128 位的唯一 ID，主键；Web / 小程序对应 JWT `jti`，MCP 为内部索引，不能直接当认证凭据 |
| `session_id`, `generation` | FK 到 family；唯一 `(session_id, generation)`，generation 与轮换计数一致 |
| `refresh_hash` | SHA-256（完整高熵刷新凭据字节），非空、唯一；Web / 小程序为签名 refresh，MCP 为轮换 handle；DB / 审计 / 错误均不存明文 token |
| `issued_at`, `expires_at`, `consumed_at` | UTC；到期不晚于 family；消费时间初始空、成功轮换只能写一次；`rotated_at` 对应消费时间，无需重复列 |

Web / 小程序票据由既有 TokenManager 显式传 `SessionID` / `TokenID` 生成，refresh 仍为签名 JWT；仅签名通过不代表可用，必须命中存储哈希且属于当前代。MCP 的随机 handle 是它唯一持有的刷新凭据，不额外创建一份后台明文 JWT refresh；同样记录在本表并受当前代和消费规则约束。保留各代哈希直到 family 到期 / 撤销并超过最长 access 生命周期，才能区分“已用旧票据”和“伪造输入”。清理只删已失效数据，不依赖清理任务及时运行来拒绝到期访问；`now >= expires_at` 即过期。

## 5. 轮换事务、状态迁移与撤销

**锁与并发边界**：沿现有 `repositories.TxManager`。所有登录创建、刷新、全退出、停用与改密按 `users → auth_sessions → auth_refresh_tokens` 顺序访问和加写保护；PG 使用行锁，SQLite 使用可证明的写事务 / 条件更新，不照搬 `FOR UPDATE`。锁实现及隔离行为必须在各目标驱动实测。

新登录在身份验证后再次读 active；密码验证若在事务外完成，入事务后必须确认所验证的 password_hash 尚未改变，再创建 session，避免改密同时用旧密码创建新 family。外部身份网络调用不持 DB 锁。创建 session 与第一代哈希同事务；成功 COMMIT 前不向响应、Cookie 或 MCP store 暴露凭据。

刷新伪代码（算法合同，不是已写代码）：

```text
验证传输、CSRF；Web/小程序再验 JWT 签名/类型/期限与 sub/sid/jti；拒绝无 sid 旧协议
MCP 入口只接受随机 handle，按已知哈希确定 family，不相信 caller 提供的 sid / client_type
计算 token 哈希，预定位不可变的 token_id/user_id/session_id；仅作为锁定位线索，不能授权
生成下一代随机 ID 和候选凭据，但不输出
decision := 未决定
TxManager.Exec:
  保护 users 行，再保护 sid 对应 family，核对归属 / 当前用户 active
  按 token_id + session_id + hash 重读并复核预定位映射；JWT 还核对签名 sub/sid/jti
  MCP 的 token_id 来自哈希预定位，不要求客户端提供 JWT jti
  不匹配 => decision=INVALID_TOKEN，零写入
  family 撤销/到期 => decision=INVALID_TOKEN，零签发
  票据已消费 => 写 family 撤销；decision=INVALID_TOKEN；返回 nil 提交撤销
  否则核对代号、票据到期、family 未撤销
  条件消费旧票据（consumed_at 仍空）并确认恰好 1 行
  插入下一代哈希；条件推进 current_generation 恰好 1 行；写最小审计
  任一步基础设施失败 => 返回 error 回滚；不能把异常变业务成功
  decision=成功
COMMIT 成功后才映射 decision；成功才发送新 access 和 refresh
COMMIT 失败/结果未知 => 500，无凭据；客户端重新认证，不盲重试旧票据
```

**关键点**：`TxManager` 遇返回 error 会回滚；检测到重放时必须先提交撤销，再在事务外返回 401。竞争 loser 应在写保护后重新读取已提交状态并执行此决策；不能把 0 行更新当作成功。零宽限下两请求使用同一旧票据，至多一请求先拿到响应，但重放处理随后撤销整个 family，先拿到的新票据也不能继续访问；绝不出现两条可用后继。

| 起点 | 事件 | 终点 / 原子效果 | 客户端反馈 |
| --- | --- | --- | --- |
| 不存在 | 验证身份后首次签发 | 有效 family + 第 0 代哈希 | 登录成功；签发失败不留下半会话 |
| 有效 | 当前 refresh 成功轮换 | 有效，旧代已消费，新代唯一 | 同时保存新两类凭据；Web 由 Set-Cookie 更新 refresh |
| 有效 | 已消费的正确旧票据重放 | 已撤销，不影响其它设备 | 401，当前设备重新登录 |
| 有效 | 退出当前设备 | 已撤销 | 事务提交后才确认；重复退出幂等 |
| 有效（该用户各设备） | 全设备退出 / 停用 / 改密 | 全部已撤销，更新账号与审计同事务 | 本人全退出需 authenticated_at 非空且距今不超过 5 分钟；不靠刚 refresh 延长。管理端停用 / 改密仍须既有管理权限 |
| 有效 | 到达绝对 expires_at | 已过期，查询即拒绝 | 重新登录；无清理任务依赖 |
| 已撤销 / 已过期 | 刷新、账号重启用、进程重启 | 不再有效；原 sid 不可复活 | 401；新认证另建新 sid |
| 任意 | 存储故障 / 签名失败 | 未提交写入全部回滚；已提交结果不猜测 | 500 / result_unknown；不能报撤销成功 |

业务请求在解析 JWT 后查存活 family 与 active 用户，不缓存正向撤销判断；加密校验缓存命中也要检查当前到期和数据库状态。撤销提交后新进入鉴权的请求必须拒绝；已通过鉴权并在执行中的业务事务不声称可被追溯取消。SSE 每个事件发送前及最长 25 秒 heartbeat 重新检查用户、会话和 access 到期，检查失败停止发送并关流；到 access 到期也关闭，由客户端获取新 access 后重连。

单设备 logout 可凭当前设备已知 refresh（Cookie / 非浏览器 body）定位并撤销自身 family，不要求尚有效的 access；只允许已知哈希，不允许靠任意 user_id / sid 操作。已撤销 / 到期的已知票据重复退出返回成功；未知凭据返回 401。全退出使用有效 access + sid，并检查 `authenticated_at`；为空 / 超过 5 分钟时要求受支持的原身份重新验证，不能把新建 SSO 会话的 created_at 当证明。未提供这类证明的渠道仍可单设备退出；其全退出入口不得假装可用。权限不足 / 需重新验证不改变任何设备。MCP 先确认同一 family 已持久撤销，再清 handle；内存删除失败应报告并保证残留 handle 已不能获取 access，不吞错误。

## 6. API 与各客户端交付草案

下表是待批准的 **v2**，不覆盖当前 [docs/api.md](../../api.md) 的现行行为。沿用 `/v1`、`/api/v1` 两前缀和现有 envelope。新字段、路由或错误码须在 004 实施时同步 DTO / 客户端 / 文档，不能提前声称可调用。

| 入口 | v2 提案与可观察结果 |
| --- | --- |
| `GET /auth/options` | 增加可用的 session 协议 / 传输能力声明；旧客户端必须先升级协商，不把缺字段视为支持 v2 |
| 本地登录 / 注册、微信、OnePassKey | v2 客户端显式请求协议版本和传输。服务端只校验白名单；client_type 不提供更高权限。签发设备 session；bearer 模式保留现有两类 token 字段；Web Cookie 模式不在 JSON 返回 refresh |
| OIDC start / callback / complete | start 绑定版本、固定同源回跳及浏览器关联；callback 验证 state / code，只产生浏览器绑定、30 秒、一次性的随机完成码，服务端只存其哈希与验证结果，不设置登录 Cookie。前端清除完成码 fragment 后在 Web Lock 内调用拟新增 `POST /auth/oidc/complete`，再次核验浏览器关联并原子认领完成码，仅一请求可胜出；登录才建立 family / 首代并写 Cookie；绑定在事务内重验原 sid，写身份绑定并保留原 family / authenticated_at / refresh，只返回用户及短效 access，不覆盖登录 Cookie。认领后即永久消费，后续签名 / DB / COMMIT 失败均不恢复完成码，不发凭据，要求重新发起 OIDC；重启丢码同样重新登录。完成码存储的跨实例 CAS 或单实例原子删除必须实测，不能先读后删；回跳不含长期凭据，不支持任意外部 redirect |
| `POST /auth/refresh` | Web 用 Cookie；小程序 / MCP 用 body 的 `refresh_token`，不要求有效 access。拒绝 Cookie 与 body 混用、拒绝传输与 family 类型不符；成功原子轮换并给新 access / 新 refresh 或 Cookie；不得只更新 access |
| `POST /auth/logout` | 撤销当前 family；已知票据重复退出幂等。成功 `data.revoked=true`；存储失败返回 500、结果未知不能写 true；Cookie 清除与服务器撤销结果分别呈现 |
| `POST /auth/logout-all`（拟新增） | 认证后的本人、近期原身份验证，服务端只用 actor user ID，撤销全部 family；不接受客户端任意目标 user_id |
| 普通 REST / SSE / MCP | access 必须带持久 session 的 sid；普通 REST 不读 query access_token / token。MCP 的续签 / 访问都委托统一认证服务；handle 继续只在 MCP 客户端持有，属于 bearer 凭据，不进日志 |

对客户端公开的失败保持最少区分：`400 INVALID_REQUEST_BODY`（格式 / 混用）、`401 INVALID_TOKEN`（伪造 / 未知 / 过期 / 撤销 / 重放，具体原因只记内部事件）、`403 ACCOUNT_INACTIVE`、拟新增 `403 CSRF_REJECTED` / `403 REAUTHENTICATION_REQUIRED`、`426 CLIENT_UPGRADE_REQUIRED`（未协商旧客户端）、`500 INTERNAL_SERVER_ERROR`。MCP 的工具层另有拟新增 `MCP_REFRESH_REQUIRED`，仅用于已验证 handle 且业务未执行时要求先刷新；不在业务错误之后消耗令牌。所有失败响应无新凭据；旧版 JWT 没有 sid 时返回 401 并引导重新登录。安全事件内部分别记 `refresh_reuse`、`revoked_refresh_attempt`、`logout_revocation_failure` 与 request_id / user_id / sid / 状态，不记原始 token / cookie / 完整 URL 或邮箱。

**Web Cookie / CSRF**：生产 refresh Cookie 提议 `__Host-cloudpsi_refresh`，`HttpOnly; Secure; SameSite=Lax; Path=/`，无 Domain，Max-Age 不超过 family 剩余绝对寿命；两个 API 前缀与反代重写不会产生两份路径 Cookie。普通业务 REST 仅用内存 access 的 Authorization，refresh Cookie 不作其授权依据。响应 `Cache-Control: no-store`，refresh / callback / Cookie 响应和 Authorization 不进入日志、缓存或埋点。

所有浏览器认证写操作（含登录、refresh、退出）要求精确匹配受控 Origin，拒绝 null / 缺失 / 非白名单 Origin、要求 JSON 与自定义 `X-CloudPSI-CSRF: 1` 请求意图头，并拒绝 Fetch Metadata 明示 cross-site 的请求。此头不是秘密，其作用是令跨站简单请求不能通过；安全性依赖 Origin 校验、禁止恶意 CORS preflight 和严格 JSON 三者共同成立，不能只检查这个常量。OIDC 受验证 state 的回调 GET 单独处理，不把所有缺 Origin 请求放行。CORS 只给批准的完整 Origin，不能凭 localhost hostname 放行任意端口来代替生产校验；跨域携 Cookie 默认不支持。

非浏览器 bearer 客户端可无 Origin，但不得带 Web refresh Cookie，且仍需持有正确的 refresh；伪造 client_type 不能让浏览器携 Cookie 绕过 CSRF。HTTP 开发环境采用内存 bearer 或受控 HTTPS，不能为了测试自动取消生产 Secure。Cookie 对 XSS 的长期令牌窃取面有帮助，但不能阻止同源 XSS 在会话有效时发起操作，不能宣称已解决 XSS。

Web 清除 `cloudpsi:auth` 中旧 access / refresh，不保留双存储。页面重载后在同源发 Cookie refresh 恢复；JS 模块单飞与浏览器 Web Locks 按 origin 串行化**所有会改变登录 Cookie 的操作**：刷新、退出、账号切换、密码 / OnePassKey 登录及 OIDC complete，持锁到响应 / 中止处理完成才释放，不能只给 refresh 加锁。切换账号先确认撤销当前 family；不在存在未知在途认证结果时另起登录。OIDC callback 本身不写登录 Cookie，消除绕开 JS 锁的回调覆盖；完成码失败 / 重启丢失时重新登录，不自动交换为旧 JWT。

BroadcastChannel 只广播“失效 / 重新获取”和非秘密的会话选择版本，不广播 refresh；每个请求的身份响应绑定发起版本，账号切换后丢弃旧版本的迟到 access / 用户结果。若 Cookie 意外属于已撤销的旧 family，必须拒绝并重新认证，不能静默切回旧账号；客户端也不能把不匹配当前用户 / sid 的 refresh 结果安装为新身份。超时 / 页面关闭后是否还会应用迟到 Set-Cookie 需真实浏览器验证，不以 JS 锁推理当已验证。

若目标浏览器缺互斥能力，不写临时 localStorage 秘密锁或无期限重试，应给出单标签限制 / 重新认证并列为客户端兼容验收缺口。小程序在成功响应后一次性持久更新两类凭据，保留已有角色切换与错误恢复语义。

**MCP 的具体合同**：保留客户端的 `session_id` 字段作为不透明 handle，但值为 `mcp_` 加至少 32 字节 CSPRNG secret，不能等于公开的 JWT sid；DB 仅保存整个 handle 的哈希及对应当前代，不保存后台 refresh 明文。MCP 入口按该哈希验证 family、用户状态和期限，再调用同一轮换事务；新 access 仍由既有 JWTService 签发并带持久 sid。MCP 内存 store 至多缓存短效 access / 展示投影，不能成为身份或撤销事实源，也不能仅凭 sid 调签名器。

MCP 将续签与业务调用分开：API / AI 工具在业务执行前验证 handle 和短效 access；需要续签时返回 `MCP_REFRESH_REQUIRED` 且**不执行业务、不轮换**。v2 客户端单飞调用 refresh 工具，成功后保存新 `session_id`，再用原业务载荷及幂等键调用业务工具。服务端不在业务成功 / 失败响应里偷偷轮换，否则业务错误会让客户端丢失唯一有效 handle。丢失 refresh 工具响应时重新登录，重复旧 handle 触发同 family 重放拒绝；不能为了取新 handle 自动重做一个结果未知的业务写入。多进程共享 handle 须单飞，独立设备分别登录。004 的 MCP 子交付必须同时对齐工具提示与客户端消费，不能保留原服务端 `Access` 中直接签名的自动续签旁路。

## 7. 升级、备份恢复与回滚

1. **准备阶段**：004-A 只添加新表 / 索引 / repository 和隔离测试，应用行为不切换；原数据保留。不以表已创建作为安全修复完成。
2. **联调阶段**：004-B / Web / 小程序 / MCP 都在隔离环境按同一 v2 合同验证；原生产 JWT 无迁移交换窗口，推荐 **0 小时旧 refresh 兑换**。客户端先具备能力协商、清理旧存储和重新登录引导。
3. **切换阶段（待授权）**：维护窗单次切换全部后端与受支持客户端；不将 v1 / v2 实例混在同一流量入口。新后端不签 v1，拒绝无 sid 或没有持久行的旧 access / refresh；不依赖 sign key 轮换碰巧使其过期。公告一次重新登录，未升级客户端得 426 / 401，不进入死循环。
4. **观测与清理**：统计新登录成功率、refresh_reuse、撤销失败、401 / 426 与 SSE 关闭；日志无凭据。过期 / 已撤销 family 及消费历史在保留期后清理；时间到期查询仍独立拒绝。旧本地存储清理需浏览器实测证据。
5. **回滚**：只能回到理解 session / 撤销协议的安全制品；不能回到直接验证旧 JWT 的旧制品。保留新增表及撤销记录，不执行 down 抹掉 tombstone。若不能提供安全制品，维护入口停止认证流量并修复向前；不能通过开 v1 / 无数据库 fallback 恢复服务。
6. **恢复旧备份**：恢复时会话域与业务数据分开处理；旧快照可能缺少之后的撤销记录，必须在隔离恢复实例作全体旧会话失效，再开放认证入口。不得恢复明文令牌；业务附件、账号和权限按 016 另验。实际失效操作属于受控发布，当前未执行。

不保留“旧 JWT 永久兼容”开关，不自动触碰客户会话。Cookie 真实公共 Origin、受信代理、HTTPS 和近期验证方式未获四方确认前不执行切换。

## 8. 验收矩阵（全部为计划，非已通过用例）

拟新增测试名仅作为 004 / 005 的验收绑定，当前不存在；每条需真实入口、独立 DB oracle、当前 revision / 环境、状态码与脱敏日志。DB 用例分别在 SQLite 和远程 PostgreSQL 执行；缺实例写 NOT_RUN，不降成 PASS。

| ID / 拟新增测试 | Given → When → Then / 独立 oracle |
| --- | --- |
| SC-01 `TestRefreshRotatesOnce` | A 当前 refresh → 正常刷新 → 旧行 consumed、新 hash 唯一且代号 +1；新 access + refresh 有效；DB 无明文 |
| SC-02 `TestRefreshReplayCommitsRevocation` | A 已轮换 → 重放已消费票据 → 401，family.revoked_at 已持久化，新票据也拒绝；DB 检查证明撤销没因 error 回滚 |
| SC-03 `TestRefreshConcurrentRequests` | 两进程 barrier 对同一票据 → 同时刷新 → 至多一次先成功，重放使 A 撤销，无两条有效后继；B family 仍有效 |
| SC-04 `TestLogoutCurrentAndAllDevices` | A / B 两设备 → A 当前退出及重复退出 → A 不可用、B 可用；近期重新认证后全退出 → 所有 family 拒绝 |
| SC-05 `TestRefreshAfterDisableAndPasswordReset` | A / B 有票据 → 停用 / 改密与刷新、旧密码登录强制交错 → 同事务撤销；重启用不能复活；旧密码不能事后建新 family |
| SC-06 `TestRefreshPersistsAcrossRestart` | 轮换 / 撤销已提交 → 清空进程缓存并重启、换实例 → 状态不丢；JWT cache 命中不越过主库撤销 / 到期 |
| SC-07 `TestRefreshLostResponse` | 分别丢全部响应头与仅丢 body；前者客户端仍持旧代，重放后撤销，后者 Web 可能已应用新 Cookie，不能伪称已发生重放 / 撤销。未知结果不盲重试；网络恢复后可用持有的已知凭据显式退出再登录。以浏览器 Cookie jar、DB 消费 / 撤销记录、请求次数作 oracle；没有撤销提交就不宣称原 family 已失效 |
| SC-08 `TestRefreshStorageAndCommitFaults` | 签名、插入、CAS、审计、COMMIT 逐点失败 → 无未提交凭据、无半会话；提交结果未知明确 500；logout 失败不返回 revoked=true |
| SC-09 `TestCookieCSRFAndOrigin` | 合法同源 HTTPS 与恶意站点 / 子域 / null Origin / 混用 body-cookie / 缺头 → 仅合法请求成功；实际 Set-Cookie、清除属性、双前缀 / 反代下核对，不能只查响应字符串 |
| SC-10 `TestWebCrossTabRefreshAndLogout` | 两真实标签共享 Cookie → 刷新与退出 / 账号切换 / OIDC callback-complete / 页面关闭强制交错并延迟响应头 → 所有 Cookie 设置经同一锁、旧身份结果丢弃，不能读回旧账号数据；Cookie 错配只能明确重新认证。检查网络顺序、最终 Cookie 与实际 API 用户，不能只断言页面跳转 |
| SC-11 `TestExternalIdentitySessionDelivery` | 正常 OIDC / OnePassKey / 微信 code 与绑定 → 统一 family；OIDC 无长期 token fragment，完成码一次性 / 30 秒 / 浏览器绑定；攻击者合法 state 转交另一浏览器、旧 state、已撤销绑定 sid、停用账号拒绝。并发 complete 仅一次认领 / 至多一个新 family；认领后签名 / DB / COMMIT 故障无凭据、码不可再用，DB oracle 不存在半会话，提交未知不假称回滚。验证有 / 无可信 auth_time 时的全退出，绑定 / refresh 不延长 authenticated_at |
| SC-12 `TestMCPUsesRevocableSession` | MCP 登录 / AI / API → 统一检查；短效到期先报 MCP_REFRESH_REQUIRED、业务调用次数为 0；显式 refresh 工具轮换并更新客户端 handle，再执行业务。HTTP / 管理端撤销后 handle 不能取 access，内存删除失败不假成功；业务错误不偷偷消费刷新凭据，重启恢复与协议一致 |
| SC-13 `TestStreamClosesAfterRevocation` | 已连 SSE → 退出、停用、access 到期、DB 故障 → 事件前不发越权事件、最长 25 秒关闭；新建和重连不用长期 query token，正确刷新后恢复 |
| SC-14 `TestLegacyTokensAndBackupRestore` | v1 access / refresh、旧 localStorage、旧数据库快照 → 升级 / 回滚 / 恢复 → 旧凭据不复活；客户端清理并引导登录；安全制品回滚和新实例恢复可重放 |
| SC-15 `TestInvalidCredentialDoesNotRevokeOtherSession` | 伪造 hash / sid / jti、错误 token_type、他人设备 ID、到期边界 → 401 / 400，无凭据和身份详情泄露，也不撤销任何无关 family |

真实身份提供方、Web Cookie / 跨标签、微信真机、PostgreSQL、反代 / TLS、备份恢复及发布全部 **NOT_RUN**；不能以本 ADR 或现有测试绿色代替这些场景。该任务没有创建 canonical closure spec；上述是威胁与协议设计，不存在模型 gate PASS 或产品实现通过声明。

## 9. 现有基线证据、评审与交接

本轮真实执行 `cd backend && go test ./internal/usecase/auth ./internal/interface/restful/middlewares -count=1`：PASS（auth 0.200s，middlewares 0.492s）。这只证明原有套件及 001/002 patch 的回归，不证明本 ADR 任何新行为。`go doc` 命令确认了现有 JWT 选项能力；未增加依赖。计划阶段源码差异及既有未跟踪 HTTP 测试哈希与开始基线对比，检查记录位于 `.arc/artifacts/session-security-design/verification.json`。相对链接、003 状态同步及 `git diff --check` 均通过。独立只读代理复核发现的 MCP 续签、丢响应、近期认证、Cookie 竞争与完成码原子认领缺口已补入协议；这是草案复核，不是四方批准。

评审至少需明确：安全 owner 对零宽限、近期认证与错误可见性的决议；后端对锁 / 事务及重放撤销提交的决议；Web / 小程序对 Cookie、跨标签、丢响应、MCP 凭据协议的决议；运维对公共 Origin、可信代理、版本切换及安全回滚的证据。**以上均未签字**，文档就绪不解锁 004 / 005。

可执行 `<Context-Queries>`（本轮已运行并命中相应源码）：

```bash
arc-idx files session --format json
arc-idx search 'case:yes UpdatePassword' --format ai-md --context 2
arc-idx search 'case:yes UpdateStatus' --format ai-md --context 2
arc-idx search 'f:backend/internal/wire case:yes NewJWTService\(' --format ai-md --context 2
arc-idx search 'f:backend case:yes SignAccessToken' --format ai-md --max 30 --context 1
```

下一 owner：批准后由 `arc-code` 将 004 按服务端持久会话 / 统一轮换撤销、Web、小程序、MCP 分成独立交付切片；`arc-verify` 将 SC-01–15 转为运行用例和 claim 证据。只完成 HTTP Refresh 或只创建表均不能关闭 004。005 的 fetch SSE 替代方案需与原卡明确对齐后实施；其它不依赖本 ADR 的 P0 可继续推进。
