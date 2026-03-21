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
- `POST /v1/auth/refresh`
- `GET /v1/me`

说明：

- `OIDC` 作为微服统一登录主路径
- 本地注册 / 登录继续保留，供公开试用和评审兜底

## 1.1 Users / Roles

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

### 3.3 Stock Count / Adjust

- `POST /v1/stock-counts`
- `POST /v1/stock-counts/:id/submit`
- `POST /v1/stock-counts/:id/approve`
- `POST /v1/stock-counts/:id/cancel`
- `POST /v1/stock-adjusts`
- `POST /v1/stock-adjusts/:id/submit`
- `POST /v1/stock-adjusts/:id/approve`
- `POST /v1/stock-adjusts/:id/cancel`

## 4. Inventory（库存）

- `GET /v1/inventory?warehouse_id=&sku_id=&keyword=`
  - 返回当前 on-hand 数量
- `GET /v1/stock-movements?warehouse_id=&sku_id=&from=&to=&doc_no=`
  - 返回库存流水（审计、对账）

## 4.1 Settlement（结算）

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
