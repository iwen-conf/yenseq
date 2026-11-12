# REST API 草案 - cloudpsi

本文档定义前后端对接的 API 约定（草案）。MVP 目标是：

- 资源命名清晰、可演进
- 所有“落账操作”具备幂等能力与审计信息

## 0. 约定

- API 前缀：`/v1/`
- 认证：JWT（`Authorization: Bearer <token>`）
- 时间：ISO 8601 / RFC3339，**统一使用 UTC**
- 金额：**统一用整数分**（`*_cents`），避免浮点误差
- 幂等：所有会生成流水的 POST 提交支持 `Idempotency-Key` 头

采购入库创建、提交、审核、作废 `POST /v1/purchase-inbounds*` 必须携带 `Idempotency-Key`。服务端按当前用户、单据、动作和请求指纹持久化幂等记录；同 key 同请求重放原单，同 key 换请求返回 `IDEMPOTENCY_KEY_REUSED`。副作用由事务内状态 CAS 保证只生效一次，失败时动作记录随事务回滚。

Web 对上述采购 POST 的无响应网络错误或超时自动重试一次，沿用原 key 和请求内容；HTTP 错误和主动取消不触发该重试。连续失败会显示错误，当前页面中原内容手动重试仍使用原 key；成功后再创建、修改内容或更换单据/动作会产生新 key。key 暂存于页面 hook，刷新、离开页面或组件卸载后的恢复不在此保证内；结果未知时应先查询已有采购单，避免新建重复业务单。

错误返回（建议统一结构）：

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "warehouse is required",
    "details": [
      { "field": "warehouse_id", "reason": "required" }
    ]
  }
}
```

## 1. Auth

- `GET /v1/auth/options`
- `GET /v1/auth/oidc/start?redirect=`
- `GET /v1/auth/oidc/callback`
- `POST /v1/auth/register`
- `POST /v1/auth/login`
- `POST /v1/auth/wechat/login`
- `POST /v1/auth/wechat/bind`
- `POST /v1/auth/refresh`
- `GET /v1/me`

说明：

- `OIDC` 作为微服统一登录主路径
- 本地注册 / 登录继续保留，供公开试用和评审兜底
- 公开注册只创建新账号；邮箱按去除首尾空白、转小写归一化。查到已存在邮箱（含 OIDC / 微信 / OnePassKey 或停用账号）时，返回 `409 EMAIL_EXISTS`，不修改账号或身份绑定，也不返回登录凭据。已有外部身份用户应使用原登录方式；公开注册不能用于绑定本地密码或账号恢复。并发创建同一新邮箱由数据库唯一约束保证最多一个账号；若在创建时才冲突，当前仍返回通用 `500 INTERNAL_SERVER_ERROR`，失败不返回凭据，可用原登录方式核对结果。
- 小程序端通过 `wx.login` 获取 `code` 后提交 `/auth/wechat/login`；后端使用微信 `jscode2session` 换取 `openid` 并登录已绑定的官方账号，不向小程序返回 `session_key`
- 已有账号环境下，未绑定的微信登录会返回 `WECHAT_ACCOUNT_UNBOUND`；用户需先用官方账号登录，再调用需认证的 `/auth/wechat/bind` 完成绑定

## 1.1 Notifications

- `GET /v1/notifications?limit=&include_dismissed=`
- `GET /v1/notifications/unread-count`
- `GET /v1/notifications/subscribe-options`
- `POST /v1/notifications/mark-all-read`
- `POST /v1/notifications/:source_type/:source_id/read`
- `POST /v1/notifications/:source_type/:source_id/dismiss`

说明：

- `/notifications/subscribe-options` 返回已配置的小程序订阅消息模板 ID，供小程序在用户点击后调用 `wx.requestSubscribeMessage`
- 后端在审批待办生成、单据驳回后触发微信订阅消息发送；优先读取 `user_identity_bindings(provider=wechat)` 的绑定 openid，并兼容旧的 `oidc_subject=wechat:<openid>` 数据
- 微信 `access_token` 使用项目 Cache 缓存，失效后自动刷新一次；发送失败不阻断审批主流程

## 1.2 Users / Roles

- `GET /v1/users?keyword=&limit=`：列出成员
- `PATCH /v1/users/:id/role`：更新成员角色

当前角色枚举：

- `owner`
- `admin`
- `buyer`
- `seller`
- `warehouse_clerk`
- `auditor`

## 2. Master Data（主数据）

### 2.1 Warehouses

- `GET /v1/warehouses`
- `POST /v1/warehouses`
- `GET /v1/warehouses/:id`
- `PATCH /v1/warehouses/:id`

### 2.2 Products (SKU)

- `GET /v1/products?keyword=&category_id=`
- `POST /v1/products`
- `GET /v1/products/:id`
- `PATCH /v1/products/:id`

### 2.3 Suppliers / Customers

- `GET /v1/suppliers`
- `POST /v1/suppliers`
- `GET /v1/customers`
- `POST /v1/customers`

## 3. Documents（单据）

### 3.1 Purchase Inbound

- `POST /v1/purchase-inbounds`（创建草稿）
- `GET /v1/purchase-inbounds?status=&supplier_id=&from=&to=`
- `GET /v1/purchase-inbounds/:id`
- `POST /v1/purchase-inbounds/:id/submit`
- `POST /v1/purchase-inbounds/:id/approve`（生成库存流水与应付台账）
- `POST /v1/purchase-inbounds/:id/cancel`

### 3.2 Sales Outbound

- `POST /v1/sales-outbounds`
- `GET /v1/sales-outbounds?...`
- `GET /v1/sales-outbounds/:id`
- `POST /v1/sales-outbounds/:id/submit`
- `POST /v1/sales-outbounds/:id/approve`（校验库存并生成应收台账）
- `POST /v1/sales-outbounds/:id/cancel`

销售审批按同一商品的所有行累计校验需求量，保留每行价格；不足时返回 `409 INSUFFICIENT_STOCK`，不能部分扣库存或留下应收。审批、提交、作废在事务内验证来源状态；已完成单再次审批或旧状态操作返回既有 `409 INVALID_STATUS`，不会再次入账。该状态保护不等于跨单库存并发保护；2026-10-25隔离PostgreSQL验收已复现两张独立销售争抢最后一件导致负库存，YS-EX-009仍未通过，不具备正式上线资格。

### 3.3 Stock Count / Adjust

- `POST /v1/stock-counts`
- `POST /v1/stock-counts/:id/submit`
- `POST /v1/stock-counts/:id/approve`
- `POST /v1/stock-counts/:id/cancel`
- `POST /v1/stock-adjusts`
- `POST /v1/stock-adjusts/:id/submit`
- `POST /v1/stock-adjusts/:id/approve`
- `POST /v1/stock-adjusts/:id/cancel`

### 3.4 Workflow

- `GET /v1/workflow/definitions?code=`
- `GET /v1/workflow/tasks`
- `GET /v1/workflow/tasks/:id`
- `POST /v1/workflow/tasks/:id/approve`
- `POST /v1/workflow/tasks/:id/reject`
- `GET /v1/workflow/instances/:bizType/:bizID`
- `GET /v1/workflow/instances/:bizType/:bizID/tasks`

说明：

- `GET /workflow/tasks/:id` 只返回当前登录用户仍处于 pending 状态的待办，供小程序订阅消息直达审批详情页使用

## 4. Inventory（库存）

- `GET /v1/inventory?warehouse_id=&sku_id=&keyword=`
  - 返回当前 on-hand 数量
- `GET /v1/stock-movements?warehouse_id=&sku_id=&from=&to=&doc_no=`
  - 返回库存流水（审计、对账）

## 4.1 Assets（资产）

- `GET /v1/assets?status=&limit=`
- `GET /v1/assets/:id`
- `GET /v1/assets/by-code/:code`
- `POST /v1/asset-claims`
- `POST /v1/asset-repairs`
- `POST /v1/asset-scraps`

说明：

- 小程序资产分包通过资产码 / 二维码调用 `/assets/by-code/:code`，用于扫码直达资产详情
- 领用、维修、报废申请提交后进入后台既有 workflow 审批链路
- `requester_id` 可由后端根据当前登录用户兜底，小程序仍会尽量传当前用户 ID

## 4.2 Settlement（结算）

- `GET /v1/settlements/receivables?status=&counterparty_name=`
- `GET /v1/settlements/payables?status=&counterparty_name=`
- `GET /v1/settlements/ledgers/:id`
- `GET /v1/settlements/transactions?ledger_id=&limit=`
- `POST /v1/settlements/receivables/:id/receipts`
- `POST /v1/settlements/payables/:id/payments`
- `GET /v1/settlements/reconciliations/customers?keyword=&limit=`
- `GET /v1/settlements/reconciliations/suppliers?keyword=&limit=`

说明：

- 采购单审核通过后，自动形成一笔 `PAYABLE` 台账
- 销售单审核通过后，自动形成一笔 `RECEIVABLE` 台账
- 收款 / 付款登记会回写台账已结金额、未结金额和状态
- 收款 / 付款请求必须携带 `Idempotency-Key` 请求头

RBAC（当前最小实现）：

- `approve` / `cancel`、收款 / 付款：`owner` / `admin`
- 结算查询、审计日志：`owner` / `admin` / `auditor`
- 采购草稿 / 提交：`owner` / `admin` / `buyer` / `warehouse_clerk`
- 销售草稿 / 提交：`owner` / `admin` / `seller`
- 盘点 / 调整草稿 / 提交：`owner` / `admin` / `warehouse_clerk`
- 成员列表 / 改角色：`owner` / `admin`

## 5. Conversation（交互式问答）

对话接口的设计目标：

- 允许前端“聊天 UI”把用户输入提交给后端
- 后端返回下一步追问（或确认摘要/可执行动作）
- 对话是状态机：支持“回退一步/修改草稿”

MVP 草案：

- `POST /v1/conversations`
  - 创建会话，返回 `conversation_id`
- `POST /v1/conversations/:id/messages`
  - 提交用户消息，返回系统回复 + 当前草稿结构化状态
- `POST /v1/conversations/:id/actions/commit`
  - 用户确认提交，当前默认执行“创建采购入库草稿 -> 提交 -> 审核”这一条最小闭环
- `POST /v1/conversations/:id/actions/cancel`

说明：

- 小程序 AI 快录分包复用同一组接口，移动端只负责对话、草稿摘要、提交和取消，不在端侧执行解析逻辑

返回示例（草案）：

```json
{
  "reply": {
    "type": "QUESTION",
    "text": "出库给哪个客户？",
    "options": [
      { "id": "c_1", "label": "张三" },
      { "id": "c_2", "label": "张三商贸" }
    ]
  },
  "draft": {
    "intent": "sales_outbound.create",
    "warehouse_id": null,
    "customer_id": null,
    "lines": [
      { "sku_id": "sku_123", "qty": 10, "unit_price_cents": null }
    ]
  }
}
```

## 6. MVP 决策（最简对接）

- 金额字段：统一 `*_cents`
- 时间字段：统一 UTC（RFC3339）
- 对话引擎：MVP 先做 **规则/状态机 + 槽位填充**（不接入 LLM，避免不可控）
