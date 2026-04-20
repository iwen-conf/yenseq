# 07 · 路由与鉴权

## 1. 路由树

以 React Router v7 `createBrowserRouter` 构造，整体采用"shell 作为布局节点"的嵌套结构。

```
/
├── /login                   [AuthShell]       公开 · 登录
├── /register                [AuthShell]       公开 · 注册
├── /auth/callback           [AuthShell]       公开 · OIDC 回调消费页
│
└── /*                       [AppShell + RequireAuth]
    ├── /                    重定向到 /dashboard
    ├── /dashboard           看板
    ├── /chat                对话式录单（核心入口）
    │
    ├── /documents                                       单据中心（索引页）
    │   ├── /documents/purchase-inbounds
    │   │   ├── /documents/purchase-inbounds/new
    │   │   └── /documents/purchase-inbounds/:id
    │   ├── /documents/purchase-returns[/new|/:id]
    │   ├── /documents/sales-outbounds[/new|/:id]
    │   ├── /documents/sales-returns[/new|/:id]
    │   ├── /documents/stock-counts[/new|/:id]
    │   └── /documents/stock-adjusts[/new|/:id]
    │
    ├── /inventory                                       库存查询
    │   └── /inventory/movements                          库存流水
    │
    ├── /master-data                                      主数据根
    │   ├── /master-data/products
    │   ├── /master-data/suppliers
    │   ├── /master-data/customers
    │   └── /master-data/warehouses
    │
    ├── /settlement
    │   ├── /settlement/receivables
    │   ├── /settlement/payables
    │   ├── /settlement/reconciliations/customers
    │   └── /settlement/reconciliations/suppliers
    │
    ├── /admin                                            仅 owner/admin
    │   ├── /admin/users
    │   ├── /admin/console                                RBAC 矩阵 + 告警阈值
    │   └── /admin/audit-logs
    │
    └── /settings                                         个人设置（预留，最小实现：语言/主题）
```

## 2. 路由表实现

```ts
// src/app/router.tsx
import { createBrowserRouter, Navigate } from 'react-router'
import { AppShell, AuthShell } from '@/shell/layouts'
import { RequireAuth, RequireRole } from '@/features/auth/guards'
import { lazy } from 'react'

const LoginPage = lazy(() => import('@/features/auth/pages/login-page'))
const RegisterPage = lazy(() => import('@/features/auth/pages/register-page'))
const OIDCCallbackPage = lazy(() => import('@/features/auth/pages/oidc-callback-page'))

const DashboardPage = lazy(() => import('@/features/dashboard/pages/overview-page'))
const ChatPage = lazy(() => import('@/features/conversation/pages/conversation-page'))
// 单据页面同构...
const InventoryPage = lazy(() => import('@/features/inventory/pages/inventory-page'))
const StockMovementsPage = lazy(() => import('@/features/inventory/pages/movements-page'))

// 详情懒加载
// ...

export const router = createBrowserRouter([
  {
    element: <AuthShell />,
    children: [
      { path: '/login', element: <LoginPage /> },
      { path: '/register', element: <RegisterPage /> },
      { path: '/auth/callback', element: <OIDCCallbackPage /> },
    ],
  },
  {
    element: <RequireAuth><AppShell /></RequireAuth>,
    children: [
      { index: true, element: <Navigate to="/dashboard" replace /> },
      { path: 'dashboard', element: <DashboardPage /> },
      { path: 'chat', element: <ChatPage /> },
      {
        path: 'documents',
        children: [
          { index: true, element: <Navigate to="purchase-inbounds" replace /> },
          { path: 'purchase-inbounds', lazy: () => import('@/features/purchase-inbound/route') },
          { path: 'purchase-returns', lazy: () => import('@/features/purchase-return/route') },
          { path: 'sales-outbounds', lazy: () => import('@/features/sales-outbound/route') },
          { path: 'sales-returns', lazy: () => import('@/features/sales-return/route') },
          { path: 'stock-counts', lazy: () => import('@/features/stock-count/route') },
          { path: 'stock-adjusts', lazy: () => import('@/features/stock-adjust/route') },
        ],
      },
      { path: 'inventory', element: <InventoryPage /> },
      { path: 'inventory/movements', element: <StockMovementsPage /> },
      {
        path: 'master-data',
        children: [
          { index: true, element: <Navigate to="products" replace /> },
          { path: 'products', lazy: () => import('@/features/master-data/products/route') },
          { path: 'suppliers', lazy: () => import('@/features/master-data/suppliers/route') },
          { path: 'customers', lazy: () => import('@/features/master-data/customers/route') },
          { path: 'warehouses', lazy: () => import('@/features/master-data/warehouses/route') },
        ],
      },
      {
        path: 'settlement',
        lazy: () => import('@/features/settlement/route'),
      },
      {
        path: 'admin',
        element: <RequireRole roles={['owner', 'admin']}><Outlet /></RequireRole>,
        children: [
          { index: true, element: <Navigate to="console" replace /> },
          { path: 'users', lazy: () => import('@/features/user-admin/route') },
          { path: 'console', lazy: () => import('@/features/admin-console/route') },
          {
            path: 'audit-logs',
            element: (
              <RequireRole roles={['owner', 'admin', 'auditor']}>
                <AuditLogPage />
              </RequireRole>
            ),
          },
        ],
      },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
])
```

## 3. 鉴权守卫

### 3.1 `RequireAuth`

```tsx
export function RequireAuth({ children }: PropsWithChildren) {
  const { accessToken, me, isHydrated } = useAuthStore()
  const location = useLocation()

  useQuery({
    queryKey: queryKeys.me,
    queryFn: authApi.getMe,
    enabled: !!accessToken && !me,
    staleTime: 60_000,
  })

  if (!isHydrated) return <BootSplash />
  if (!accessToken) {
    return <Navigate to="/login" replace state={{ from: location }} />
  }
  return <>{children}</>
}
```

### 3.2 `RequireRole`

```tsx
export function RequireRole({ roles, children }: Props) {
  const me = useAuthStore((s) => s.me)
  if (!me) return <BootSplash />
  if (!roles.includes(me.role as AppRole)) {
    return <ForbiddenPage />
  }
  return <>{children}</>
}
```

### 3.3 权限点检查（`can()`）

```tsx
// @/lib/rbac/has-permission.ts
export function can(permission: PermissionKey) {
  const profile = useAuthStore.getState().permissionProfile
  return !!profile?.[permission]
}

// 用法
<Button disabled={!can('approve_purchase_inbound')}>审核</Button>
```

规则：
- 路由级用 `RequireRole`；
- 按钮/操作级用 `can()`（或 hook 版 `usePermission`）；
- 后端仍然是权威来源，前端隐藏只是体验优化。

## 4. 登录流程

### 4.1 打开 `/login`

1. 调 `GET /auth/options` 得到 `{ oidc_enabled }`。
2. 若 `oidc_enabled = true`，主按钮是"使用懒猫账号登录"，次级小字"用本地账号登录 / 注册"。
3. 否则只显示本地登录 + 注册。

### 4.2 本地登录

- 提交 `/auth/login` → 成功 → `useAuthStore.setTokens(access, refresh)` + `setMe(user, permissionProfile)` → `navigate(from || '/dashboard')`。
- 失败 → RHF 表单错误定位（邮箱 / 密码 / 通用）。

### 4.3 OIDC 登录

- 按钮 `startOIDCLogin(currentPath)` → 浏览器整页跳转到 `/v1/auth/oidc/start?redirect=`。
- 后端完成 OIDC 交换后 `302` 回到 `/auth/callback#accessToken=…&refreshToken=…&expiresIn=…[&next=…]`。
- `/auth/callback` 页面执行：
  ```ts
  const next = consumeOIDCCallback(window.location.hash)
  await queryClient.prefetchQuery({ queryKey: queryKeys.me, queryFn: authApi.getMe })
  navigate(next || '/dashboard', { replace: true })
  ```

### 4.4 Refresh token

- 响应拦截器统一处理（见 [05](./05-api-client.md) §2）。
- `/auth/refresh` 失败 → `authStore.clear()` → 跳 `/login`。
- 单 refresh inflight，多请求并发时只发一次 refresh。

## 5. 权限与菜单

菜单定义在 `src/shell/sidebar/nav-items.ts`，每项包含 `role` 与 `permission` 限制：

```ts
export const navItems: NavItem[] = [
  { key: 'dashboard', label: '经营看板', to: '/dashboard', icon: 'LayoutDashboard' },
  { key: 'chat', label: '快速录单', to: '/chat', icon: 'MessagesSquare' },
  {
    key: 'documents',
    label: '单据中心',
    icon: 'FileText',
    children: [
      { label: '采购入库', to: '/documents/purchase-inbounds' },
      { label: '采购退货', to: '/documents/purchase-returns' },
      { label: '销售出库', to: '/documents/sales-outbounds' },
      { label: '销售退货', to: '/documents/sales-returns' },
      { label: '盘点单', to: '/documents/stock-counts' },
      { label: '调整单', to: '/documents/stock-adjusts' },
    ],
  },
  { key: 'inventory', label: '库存与流水', to: '/inventory', icon: 'Package' },
  {
    key: 'master-data',
    label: '主数据',
    icon: 'Database',
    children: [
      { label: '商品', to: '/master-data/products' },
      { label: '供应商', to: '/master-data/suppliers' },
      { label: '客户', to: '/master-data/customers' },
      { label: '仓库', to: '/master-data/warehouses' },
    ],
  },
  {
    key: 'settlement',
    label: '结算与对账',
    icon: 'Wallet',
    requires: ['view_settlement'],
    children: [
      { label: '应收', to: '/settlement/receivables' },
      { label: '应付', to: '/settlement/payables' },
      { label: '客户对账', to: '/settlement/reconciliations/customers' },
      { label: '供应商对账', to: '/settlement/reconciliations/suppliers' },
    ],
  },
  {
    key: 'admin',
    label: '管理控制台',
    icon: 'ShieldCheck',
    roles: ['owner', 'admin'],
    children: [
      { label: '成员与角色', to: '/admin/users' },
      { label: '权限与参数', to: '/admin/console' },
      { label: '审计日志', to: '/admin/audit-logs', requires: ['view_audit'] },
    ],
  },
]
```

侧栏渲染前过滤：`roles` 与 `permissionProfile` 条件不满足就剔除。

## 6. 404 / 403

- `NotFoundPage`：友好中文、返回首页按钮、展示用户画的一只小猫插图（设计留位）。
- `ForbiddenPage`：清楚说"你没有这个功能权限"，引导联系管理员。

## 7. 路由过渡动画

- `<AnimatePresence>` 包 `<Outlet />`，`pathname` 为 key；默认 `fade + 8px translateY`。
- `prefers-reduced-motion` 时直接切换，不做动画。
- 详见 [15-animations.md](./15-animations.md)。

## 8. 深链接保持

- 登录页 `state.from` 保存来路 → 登录成功跳回。
- 对话式录单：URL 不含 sessionId；状态走 Zustand + localStorage（允许刷新后继续）。
- 单据详情 URL 可分享：`/documents/purchase-inbounds/:id`。
