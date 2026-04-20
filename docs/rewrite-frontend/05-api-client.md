# 05 · API 客户端

> 目标：**把当前 `ui/src/api.ts`（1421 行，单文件）按资源拆为独立模块**，并以 TanStack Query hook 形式消费。类型面保持与后端 DTO 一致。

## 1. 通用约定

- **Base URL**：`import.meta.env.VITE_API_BASE_URL || '/api/v1'`
- **统一响应包**：`{ success, code, message?, data, error? }`，所有函数返回 `data` 本体
- **鉴权**：请求拦截器注入 `Authorization: Bearer <access_token>`；响应拦截器处理 `401 → refresh → replay`
- **幂等**：所有会触发库存/账目变更的 POST（`/purchase-inbounds/:id/approve`、`/settlements/**/receipts|payments` 等）自动注入 `Idempotency-Key: <uuid>`
- **时间**：请求的 `occurred_at` / `due_at` 以 RFC3339 UTC 发送；接收后用 `date-fns` 按本地展示
- **金额**：使用 `_cents` 字段；提交前 `toCents(x)`，展示前 `formatCNY(fromCents(n))`

## 2. `@/lib/api/client.ts`

```ts
import axios, { AxiosError, InternalAxiosRequestConfig } from 'axios'
import { getAuthStore } from '@/lib/stores/auth-store'
import { IDEMPOTENT_POST_PATTERNS } from './idempotency'

export const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api/v1',
  timeout: 20_000,
})

api.interceptors.request.use((config) => {
  const token = getAuthStore.getState().accessToken
  if (token) config.headers.Authorization = `Bearer ${token}`
  if (shouldInjectIdempotency(config)) {
    config.headers['Idempotency-Key'] ??= crypto.randomUUID()
  }
  return config
})

let refreshInflight: Promise<string> | null = null

api.interceptors.response.use(
  (res) => res,
  async (error: AxiosError) => {
    const status = error.response?.status
    const original = error.config as InternalAxiosRequestConfig & { _retry?: boolean }
    if (status !== 401 || !original || original._retry) return Promise.reject(error)
    if (!getAuthStore.getState().refreshToken) return Promise.reject(error)
    if (/\/auth\/(login|register|refresh|oidc)/.test(original.url ?? '')) {
      return Promise.reject(error)
    }
    original._retry = true
    try {
      refreshInflight ??= refreshAccessToken()
      const newToken = await refreshInflight
      original.headers.Authorization = `Bearer ${newToken}`
      return api(original)
    } catch (e) {
      getAuthStore.getState().clear()
      return Promise.reject(e)
    } finally {
      refreshInflight = null
    }
  },
)
```

## 3. `@/lib/api/envelope.ts`

```ts
export type Envelope<T> = {
  success: boolean
  code: string
  message?: string
  data: T
  error?: { code: string; message: string }
}

export const unwrap = <T>(payload: Envelope<T>) => payload.data

export function getErrorMessage(err: unknown, fallback = '请求失败') {
  const e = err as any
  const msg =
    e?.response?.data?.error?.message ||
    e?.response?.data?.message ||
    e?.message ||
    fallback
  if (/idempotency-key/i.test(msg)) return '系统忙了一下，请稍后重试'
  return msg
}

export function getErrorCode(err: unknown) {
  const e = err as any
  return e?.response?.data?.error?.code ?? e?.response?.data?.code ?? ''
}
```

## 4. `@/lib/api/idempotency.ts`

显式声明需要幂等的接口路径：

```ts
export const IDEMPOTENT_POST_PATTERNS: RegExp[] = [
  /\/purchase-inbounds\/[^/]+\/(approve|submit|cancel)$/,
  /\/purchase-returns\/[^/]+\/(approve|submit|cancel)$/,
  /\/sales-outbounds\/[^/]+\/(approve|submit|cancel)$/,
  /\/sales-returns\/[^/]+\/(approve|submit|cancel)$/,
  /\/stock-counts\/[^/]+\/(approve|submit|cancel)$/,
  /\/stock-adjusts\/[^/]+\/(approve|submit|cancel)$/,
  /\/settlements\/(receivables|payables)\/[^/]+\/(receipts|payments)$/,
  /\/conversations\/[^/]+\/actions\/commit$/,
]

export function shouldInjectIdempotency(config) {
  if (config.method?.toLowerCase() !== 'post') return false
  return IDEMPOTENT_POST_PATTERNS.some((re) => re.test(config.url ?? ''))
}
```

## 5. `@/lib/api/download.ts`

```ts
export async function downloadWorkbook(url: string, params: Record<string, any>, fallback: string) {
  const res = await api.get<Blob>(url, { params, responseType: 'blob' })
  const filename = parseDownloadFilename(res.headers['content-disposition']) || fallback
  const blob = res.data instanceof Blob
    ? res.data
    : new Blob([res.data], {
        type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
      })
  triggerFileDownload(blob, filename)
}
```

## 6. `@/lib/api/oidc.ts`

- `startOIDCLogin(redirect = '/')`：`window.location.href = buildApiURL('/auth/oidc/start', { redirect })`
- `consumeOIDCCallback(hash: string)`：解析 `accessToken` / `refreshToken` / `expiresIn`，失败抛中文 Error，写入 `authStore`

## 7. 资源层：每个资源一文件

模版示例 `@/lib/api/resources/purchase-inbound.ts`：

```ts
import { api } from '../client'
import { unwrap, Envelope } from '../envelope'
import type {
  PurchaseInbound,
  PurchaseInboundCreatePayload,
} from '@/types/api'

export const purchaseInboundApi = {
  list: async (status?: string) => {
    const res = await api.get<Envelope<{ items: PurchaseInbound[] }>>('/purchase-inbounds', {
      params: { status: status || undefined },
    })
    return unwrap(res.data).items
  },
  get: async (id: string) => {
    const res = await api.get<Envelope<PurchaseInbound>>(`/purchase-inbounds/${id}`, {
      params: { _ts: Date.now() },
    })
    return unwrap(res.data)
  },
  create: async (payload: PurchaseInboundCreatePayload) => {
    const res = await api.post<Envelope<PurchaseInbound>>('/purchase-inbounds', payload)
    return unwrap(res.data)
  },
  submit: (id: string) => api.post<Envelope<PurchaseInbound>>(`/purchase-inbounds/${id}/submit`).then(r => unwrap(r.data)),
  approve: (id: string) => api.post<Envelope<PurchaseInbound>>(`/purchase-inbounds/${id}/approve`).then(r => unwrap(r.data)),
  cancel: (id: string) => api.post<Envelope<PurchaseInbound>>(`/purchase-inbounds/${id}/cancel`).then(r => unwrap(r.data)),
  export: (id: string) => downloadWorkbook(`/purchase-inbounds/${id}/export`, {}, `cloudpsi-purchase-inbound-${id}.xlsx`),
}
```

## 8. 完整接口映射

以 `docs/api.md` 和 `backend/internal/interfaces/rest/router/routes/*.go` 为契约，新前端需要映射的接口清单：

### 8.1 Auth
- `GET /auth/options`
- `GET /auth/oidc/start?redirect=`（浏览器跳转）
- OIDC callback：hash 消费
- `POST /auth/register`
- `POST /auth/login`
- `POST /auth/refresh`
- `GET /me`

### 8.2 用户/角色
- `GET /users?keyword=`
- `POST /users`
- `PATCH /users/:id/role`
- `PATCH /users/:id/status`
- `PATCH /users/:id/password`

### 8.3 主数据
- 商品：`GET|POST /products`、`GET|PATCH /products/:id`、`POST /products/import`、`GET /products/import-template`
- 供应商：同上（`/suppliers`）
- 客户：同上（`/customers`）
- 仓库：`GET /warehouses`（POST/PATCH 依据后端 router 是否暴露）

### 8.4 对话式录单
- `POST /conversations`
- `POST /conversations/:id/messages`
- `POST /conversations/:id/actions/commit`（幂等）
- `POST /conversations/:id/actions/cancel`

### 8.5 库存 & 流水
- `GET /inventory?keyword=`
- `GET /inventory/export`
- `GET /stock-movements?limit=&product_id=`
- `GET /stock-movements/export`

### 8.6 单据（六类同构）
每类都提供 `list`、`get`、`create`、`submit`、`approve`、`cancel`、`export`：
- `/purchase-inbounds`
- `/purchase-returns`
- `/sales-outbounds`
- `/sales-returns`
- `/stock-counts`
- `/stock-adjusts`

### 8.7 看板
- `GET /dashboard/overview`
- `GET /dashboard/trends?days=`
- `GET /dashboard/alerts?limit=`
- `GET /dashboard/reports/operations/export?days=`

### 8.8 结算
- `GET /settlements/receivables?status=`
- `GET /settlements/payables?status=`
- `GET /settlements/transactions?ledger_id=`
- `POST /settlements/attachments`（上传附件）
- `POST /settlements/receivables/:id/receipts`（幂等）
- `POST /settlements/payables/:id/payments`（幂等）
- `GET /settlements/reconciliations/customers?keyword=`
- `GET /settlements/reconciliations/suppliers?keyword=`
- `GET /settlements/reconciliations/<customers|suppliers>/export`

### 8.9 审计
- `GET /audit-logs?doc_type=`

### 8.10 管理控制台
- `GET /admin-console`
- `PATCH /admin-console`

### 8.11 Live Sync（可选）
- `GET /live-sync/<stream>`（SSE/WebSocket，按后端实现）

## 9. 类型面

- `src/types/api.ts`：所有 DTO 与 `ui/src/api.ts` 已有类型一致（会从旧文件 copy 过来并清理 any）。
- Record 型：`ProductRecord`、`PartyRecord`、`WarehouseRecord`、`User` 等保留字段名，继续使用 `_cents`、`_bps`、`occurred_at` 等 snake_case；**不改后端字段大小写**。
- 组件内消费时若需要，可在 feature 内 `mappers.ts` 做 snake_case → camelCase 映射，但**禁止全局映射**（以免引入跨层耦合与类型不同步）。

## 10. 错误模型

**固定分类 + 友好映射表**（见 [09-ux-non-technical.md](./09-ux-non-technical.md)）：

| 后端 code | UI 文案 | 处理 |
|-----------|---------|------|
| `VALIDATION_ERROR` | 表单字段红色提示 + 解释 | 定位到字段 |
| `PERMISSION_DENIED` | Toast "你还没有这个操作权限" | 不重试 |
| `NOT_FOUND` | 页面空态 + 回到列表按钮 | —— |
| `CONFLICT` | 对话框 "有人已经改过了，请刷新" | 刷新按钮 |
| `IDEMPOTENCY_KEY_MISSING` | Toast "系统忙了一下，请稍后重试" | 自动重试一次 |
| `NEGATIVE_STOCK_NOT_ALLOWED` | 对话框 "库存不够，已帮你列出差额" + 建议 | 建议 减量/换货/取消 |
| `DOCUMENT_STATUS_CONFLICT` | Toast "这张单据已经被别人处理了" | 刷新 |
| `UNAUTHORIZED`（401） | 跳登录 | —— |
| 其他 | Toast + 详情展开 | —— |

## 11. 取消请求

- 所有 `queryFn` 接收 `({ signal }) =>` 并传给 axios（axios v1 原生支持 `AbortSignal`）。
- 列表筛选快速切换时自动取消上一次请求，避免"新结果被旧结果覆盖"。

## 12. 幂等 key 生命周期

- `Idempotency-Key` 由前端生成 UUID（`crypto.randomUUID()`），**失败重试保持同一个 key**。
- 实现：`useMutation` 的 variables 里预先分配 `idempotencyKey`，失败重试时 axios config 注入同一个值。

## 13. SSE / Live Sync（若启用）

- 使用 `EventSource`；经过 vite dev proxy 到后端。
- 事件 dispatch 到 TanStack Query：收到 `document.updated` 就 `queryClient.invalidateQueries(['purchase-inbound', 'detail', id])`。
- 连接失败时 exponential backoff，最多 5 次，然后关闭（提示一次即可，不刷屏）。
