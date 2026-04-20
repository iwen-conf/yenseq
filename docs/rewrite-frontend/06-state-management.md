# 06 · 状态管理

> 三种状态、三种存放处，一种都不能混淆：
>
> 1. **服务端状态（来自后端、可失效、可乐观更新）** → TanStack Query
> 2. **客户端持久状态（token、侧栏折叠、主题、草稿）** → Zustand（含 `persist`）
> 3. **URL 表达的状态（筛选、分页、排序、tab）** → `useSearchParams`（可选 `nuqs`）

## 1. TanStack Query 约定

### 1.1 Key 规范

在 `src/lib/queries/keys.ts` 集中定义，避免散落字符串：

```ts
export const queryKeys = {
  me: ['me'] as const,
  authOptions: ['auth', 'options'] as const,

  products: {
    all: ['products'] as const,
    list: (q: string) => ['products', 'list', q] as const,
    detail: (id: string) => ['products', 'detail', id] as const,
  },
  suppliers: { /* ... */ },
  customers: { /* ... */ },
  warehouses: { all: ['warehouses'] as const },

  inventory: {
    all: ['inventory'] as const,
    list: (keyword: string) => ['inventory', 'list', keyword] as const,
    movements: (filters: MovementFilters) => ['stock-movements', filters] as const,
  },

  purchaseInbound: {
    all: ['purchase-inbound'] as const,
    list: (status: string) => ['purchase-inbound', 'list', status] as const,
    detail: (id: string) => ['purchase-inbound', 'detail', id] as const,
  },
  // ... 其余单据同构

  conversations: {
    root: ['conversation'] as const,
    session: (id: string) => ['conversation', 'session', id] as const,
  },

  dashboard: {
    overview: ['dashboard', 'overview'] as const,
    trends: (days: number) => ['dashboard', 'trends', days] as const,
    alerts: (limit: number) => ['dashboard', 'alerts', limit] as const,
  },

  settlement: {
    receivables: (status: string) => ['settlement', 'receivables', status] as const,
    payables: (status: string) => ['settlement', 'payables', status] as const,
    txns: (ledgerId: string) => ['settlement', 'txns', ledgerId] as const,
    reconciliation: (kind: 'customers' | 'suppliers', keyword: string) =>
      ['settlement', 'reconciliation', kind, keyword] as const,
  },

  adminConsole: ['admin-console'] as const,

  auditLogs: (docType: string) => ['audit-logs', docType] as const,

  users: (keyword: string) => ['users', keyword] as const,
} as const
```

### 1.2 Hook 模板

```ts
// src/lib/queries/purchase-inbound.ts
export function usePurchaseInboundList(status = '') {
  return useQuery({
    queryKey: queryKeys.purchaseInbound.list(status),
    queryFn: ({ signal }) => purchaseInboundApi.list(status, signal),
    staleTime: 15_000,
  })
}

export function usePurchaseInbound(id: string) {
  return useQuery({
    queryKey: queryKeys.purchaseInbound.detail(id),
    queryFn: ({ signal }) => purchaseInboundApi.get(id, signal),
    enabled: !!id,
  })
}

export function useApprovePurchaseInbound() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => purchaseInboundApi.approve(id),
    onSuccess: (_, id) => {
      qc.invalidateQueries({ queryKey: queryKeys.purchaseInbound.all })
      qc.invalidateQueries({ queryKey: queryKeys.inventory.all })
      qc.invalidateQueries({ queryKey: queryKeys.dashboard.overview })
    },
  })
}
```

### 1.3 默认配置

```ts
const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      gcTime: 5 * 60_000,
      retry: (count, err) => {
        if (getErrorCode(err) === 'UNAUTHORIZED') return false
        return count < 1
      },
      refetchOnWindowFocus: false,
    },
    mutations: {
      retry: 0,
      onError: (err) => toast.error(getErrorMessage(err)),
    },
  },
})
```

### 1.4 乐观更新规则

**只对"可预测的状态切换"做乐观更新**，典型场景：

- 单据 `submit` / `approve` / `cancel` 的 status 切换
- 用户 `status`、`role` 的切换

**禁止乐观更新**：

- 跨资源副作用（如 approve 会生成流水、影响库存）→ 直接 invalidate
- 带金额的结算登记 → 直接 invalidate

示例：

```ts
return useMutation({
  mutationFn: ({ id, status }) => userApi.updateStatus(id, status),
  onMutate: async ({ id, status }) => {
    await qc.cancelQueries({ queryKey: queryKeys.users('') })
    const prev = qc.getQueryData(queryKeys.users(''))
    qc.setQueryData(queryKeys.users(''), (old: User[] = []) =>
      old.map((u) => (u.id === id ? { ...u, status } : u)),
    )
    return { prev }
  },
  onError: (_err, _vars, ctx) => {
    if (ctx?.prev) qc.setQueryData(queryKeys.users(''), ctx.prev)
  },
  onSettled: () => qc.invalidateQueries({ queryKey: queryKeys.users('') }),
})
```

### 1.5 失效策略（`lib/queries/invalidators.ts`）

集中定义"一次操作需要失效哪些 key"，避免 mutation 各自写一遍：

```ts
export const invalidateAfterDocumentApprove = async (qc: QueryClient) => {
  await Promise.all([
    qc.invalidateQueries({ queryKey: queryKeys.inventory.all }),
    qc.invalidateQueries({ queryKey: queryKeys.dashboard.overview }),
    qc.invalidateQueries({ queryKey: queryKeys.settlement.receivables('') }),
    qc.invalidateQueries({ queryKey: queryKeys.settlement.payables('') }),
    qc.invalidateQueries({ queryKey: queryKeys.auditLogs('') }),
  ])
}
```

## 2. Zustand slices

### 2.1 Auth store

```ts
export interface AuthState {
  accessToken: string
  refreshToken: string
  me: User | null
  permissionProfile: PermissionProfile | null
  isHydrated: boolean
  setTokens: (access: string, refresh: string) => void
  setMe: (me: User, profile: PermissionProfile) => void
  clear: () => void
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      accessToken: '',
      refreshToken: '',
      me: null,
      permissionProfile: null,
      isHydrated: false,
      setTokens: (accessToken, refreshToken) => set({ accessToken, refreshToken }),
      setMe: (me, profile) => set({ me, permissionProfile: profile }),
      clear: () => set({ accessToken: '', refreshToken: '', me: null, permissionProfile: null }),
    }),
    {
      name: 'cloudpsi:auth',
      partialize: (s) => ({ accessToken: s.accessToken, refreshToken: s.refreshToken }),
      onRehydrateStorage: () => (s) => { s && (s.isHydrated = true) },
    },
  ),
)

// 非响应式访问（interceptor / 非 React 环境）
export const getAuthStore = useAuthStore
```

### 2.2 Shell store

```ts
export const useShellStore = create<ShellState>()(
  persist(
    (set) => ({
      sidebarCollapsed: false,
      theme: 'system',
      commandOpen: false,
      toggleSidebar: () => set((s) => ({ sidebarCollapsed: !s.sidebarCollapsed })),
      setTheme: (theme) => set({ theme }),
      setCommandOpen: (commandOpen) => set({ commandOpen }),
    }),
    { name: 'cloudpsi:shell' },
  ),
)
```

### 2.3 Conversation store

专门给对话模块用，因为会话草稿是半持久的：

```ts
export interface ConversationState {
  sessionId: string | null
  messages: Message[]
  draft: Draft | null
  pendingCommit: boolean
  reset: () => void
  setSession: (id: string) => void
  appendMessage: (msg: Message) => void
  setDraft: (draft: Draft) => void
  setPendingCommit: (pending: boolean) => void
}
```

规则：
- 仅在用户显式关闭会话或 `commit` 成功后 `reset()`；页面刷新保留未确认草稿（体现"可回退、可编辑"）
- `messages` 长度 >50 时 pruning（保留最近 50 条），详情查询经过后端。

### 2.4 禁止事项

- 不在 Zustand 缓存**任何**来自 API 的"业务数据"（商品列表、库存）——那是 TanStack Query 的事。
- 不在 Zustand 放函数闭包之外的 derived data（用 selector 生成）。
- 不用 Zustand 做跨页面命令总线；用 `queryClient.invalidateQueries` + event-less 设计。

## 3. URL 状态

- 所有列表页（单据列表、库存、流水、对账）必须支持：
  - `?status=...`
  - `?keyword=...`
  - `?page=...`
  - `?pageSize=...`
  - `?from=...&to=...`（日期区间）
- 用 `useSearchParams` 读写；不引 nuqs 的理由：仅为状态同步，nuqs 会增加一个依赖。

```ts
const [searchParams, setSearchParams] = useSearchParams()
const status = searchParams.get('status') ?? ''
const setStatus = (v: string) =>
  setSearchParams((p) => {
    v ? p.set('status', v) : p.delete('status')
    return p
  })
```

## 4. 状态边界自检表

| 问题 | 放哪里 |
|------|--------|
| 当前登录用户是谁？ | Zustand + 一次性 `/me` Query，Zustand 持有 profile |
| 商品列表、库存、单据 | TanStack Query |
| 侧栏是否折叠？ | Zustand（持久化） |
| 当前列表筛选条件 | URL |
| 当前打开的对话框 | 组件 local state 或父容器的 Zustand（只有全局弹窗才入 Zustand） |
| 表单内输入值 | React Hook Form |
| 会话草稿 | Zustand `conversation-store`（含持久化） |
| 主题 | Zustand `shell-store` |

## 5. 开发者工具

- TanStack Query Devtools：仅开发模式。
- Zustand：不引 devtools，直接在 slice 里写 `subscribeWithSelector` + `console.log` 调试即可（减少包体）。
