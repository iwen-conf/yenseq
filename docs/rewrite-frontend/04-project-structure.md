# 04 · 项目结构

## 1. `ui/` 顶层

```
ui/
├── e2e/                         # Playwright 脚本（沿用，选择器改写）
├── index.html                   # Vite 入口
├── package.json
├── package-lock.json
├── playwright.config.ts
├── postcss.config.mjs          # 若 Tailwind v4 需要
├── tsconfig.json
├── tsconfig.app.json
├── tsconfig.node.json
├── vite.config.ts
├── components.json              # shadcn 配置（新增）
├── .env.development             # VITE_API_BASE_URL 等
├── .env.production
└── src/                         # ⇩ 重头戏
```

## 2. `ui/src/` 目录

```
src/
├── main.tsx                     # 入口：挂载 React / QueryClient / Router / ErrorBoundary
├── app/
│   ├── router.tsx               # createBrowserRouter 路由表
│   ├── providers.tsx            # QueryClientProvider / TooltipProvider / Toaster 等
│   ├── error-boundary.tsx       # 根级错误边界
│   └── suspense-fallback.tsx    # 首屏 loading
│
├── shell/                       # 应用壳（对所有业务路由共用）
│   ├── layouts/
│   │   ├── app-shell.tsx        # 顶栏 + 侧栏 + outlet
│   │   ├── auth-shell.tsx       # 登录页布局
│   │   └── blank-shell.tsx      # 打印/导出等纯净布局
│   ├── sidebar/
│   │   ├── sidebar.tsx
│   │   ├── nav-group.tsx
│   │   └── nav-items.ts         # 根据角色过滤
│   ├── topbar/
│   │   ├── topbar.tsx
│   │   ├── user-menu.tsx
│   │   └── command-trigger.tsx  # ⌘K
│   └── command/
│       └── command-palette.tsx  # cmdk 全局搜索/跳转
│
├── features/                    # 业务模块，按域拆分
│   ├── auth/
│   │   ├── pages/
│   │   │   ├── login-page.tsx
│   │   │   ├── register-page.tsx
│   │   │   └── oidc-callback-page.tsx
│   │   ├── components/
│   │   │   ├── login-form.tsx
│   │   │   └── oidc-button.tsx
│   │   ├── hooks/
│   │   │   ├── use-login-mutation.ts
│   │   │   └── use-auth-options.ts
│   │   ├── guards/
│   │   │   ├── require-auth.tsx
│   │   │   └── require-role.tsx
│   │   └── index.ts
│   │
│   ├── dashboard/
│   │   ├── pages/overview-page.tsx
│   │   ├── components/
│   │   │   ├── kpi-card.tsx
│   │   │   ├── trend-chart.tsx
│   │   │   ├── hot-products.tsx
│   │   │   ├── alerts-list.tsx
│   │   │   └── recent-documents.tsx
│   │   ├── hooks/
│   │   │   ├── use-overview.ts
│   │   │   ├── use-trends.ts
│   │   │   └── use-alerts.ts
│   │   └── index.ts
│   │
│   ├── conversation/
│   │   ├── pages/conversation-page.tsx
│   │   ├── components/
│   │   │   ├── chat-pane.tsx
│   │   │   ├── message-bubble.tsx
│   │   │   ├── quick-actions.tsx
│   │   │   ├── draft-panel.tsx          # 右侧草稿结构化视图
│   │   │   └── commit-preview-dialog.tsx
│   │   ├── hooks/
│   │   │   ├── use-conversation.ts      # 创建/接续会话
│   │   │   ├── use-send-message.ts
│   │   │   └── use-commit.ts
│   │   ├── state/
│   │   │   └── conversation-store.ts    # Zustand slice
│   │   └── index.ts
│   │
│   ├── master-data/
│   │   ├── products/
│   │   ├── suppliers/
│   │   ├── customers/
│   │   └── warehouses/
│   │
│   ├── inventory/                       # 库存 & 流水
│   ├── purchase-inbound/
│   ├── purchase-return/
│   ├── sales-outbound/
│   ├── sales-return/
│   ├── stock-count/
│   ├── stock-adjust/
│   ├── settlement/
│   ├── audit-log/
│   ├── user-admin/
│   └── admin-console/
│
├── components/                  # 通用 UI
│   ├── ui/                      # shadcn 生成物（copy 的原子组件）
│   ├── data-table/              # 业务统一表格
│   │   ├── data-table.tsx
│   │   ├── columns.tsx
│   │   └── helpers.ts
│   ├── forms/                   # 通用表单控件（金额/日期/人员/商品选择器）
│   │   ├── amount-input.tsx
│   │   ├── product-combobox.tsx
│   │   ├── party-combobox.tsx
│   │   ├── date-picker-field.tsx
│   │   └── line-items-editor.tsx        # 单据明细行编辑器
│   ├── feedback/                # 空态、错误态、加载态
│   │   ├── empty-state.tsx
│   │   ├── error-state.tsx
│   │   └── loading-state.tsx
│   ├── layout/
│   │   ├── page-header.tsx
│   │   ├── page-section.tsx
│   │   └── responsive-container.tsx
│   └── motion/
│       ├── page-transition.tsx
│       ├── fade-in.tsx
│       └── count-up.tsx
│
├── lib/
│   ├── api/
│   │   ├── client.ts            # axios instance + interceptors
│   │   ├── envelope.ts          # unwrap / getErrorMessage / getErrorCode
│   │   ├── download.ts          # blob 下载工具
│   │   ├── idempotency.ts       # 幂等 key 自动注入
│   │   ├── oidc.ts              # startOIDCLogin / consumeOIDCCallback
│   │   └── resources/
│   │       ├── auth.ts
│   │       ├── user-admin.ts
│   │       ├── dashboard.ts
│   │       ├── conversations.ts
│   │       ├── master-data.ts   # products / suppliers / customers / warehouses
│   │       ├── inventory.ts
│   │       ├── stock-movements.ts
│   │       ├── purchase-inbound.ts
│   │       ├── purchase-return.ts
│   │       ├── sales-outbound.ts
│   │       ├── sales-return.ts
│   │       ├── stock-count.ts
│   │       ├── stock-adjust.ts
│   │       ├── settlement.ts
│   │       ├── audit-log.ts
│   │       ├── admin-console.ts
│   │       └── live-sync.ts
│   ├── queries/                 # Query key 工厂 + hooks（按资源分文件）
│   │   ├── keys.ts              # queryKeys 根对象，唯一来源
│   │   ├── master-data.ts
│   │   ├── inventory.ts
│   │   ├── purchase-inbound.ts
│   │   ├── ...
│   │   └── invalidators.ts      # 跨模块 invalidation helpers
│   ├── stores/
│   │   ├── auth-store.ts        # token、me、权限 profile
│   │   ├── shell-store.ts       # sidebar/theme/command-open
│   │   └── toast-queue.ts       # 非紧急通知排队（可选）
│   ├── format/
│   │   ├── cents.ts             # fromCents / toCents / formatCNY
│   │   ├── bps.ts               # 税率 basis points
│   │   ├── datetime.ts          # 本地/UTC 转换、展示
│   │   └── document-no.ts       # 单号展示
│   ├── rbac/
│   │   ├── permissions.ts       # AdminConsolePermissionProfile key 常量
│   │   ├── has-permission.ts
│   │   └── role-matrix.ts       # 默认值（与后端一致）
│   ├── schemas/                 # Zod schema（跨表单共享的）
│   │   ├── common.ts            # cents、phone、email、non-negative-int 等
│   │   ├── purchase-inbound.ts
│   │   ├── sales-outbound.ts
│   │   └── ...
│   ├── hooks/                   # 通用 hooks
│   │   ├── use-debounced-value.ts
│   │   ├── use-media-query.ts
│   │   ├── use-copy-to-clipboard.ts
│   │   ├── use-page-title.ts
│   │   └── use-prefers-reduced-motion.ts
│   └── utils/
│       ├── cn.ts                # clsx + tailwind-merge
│       ├── assert.ts
│       └── noop.ts
│
├── locales/
│   ├── zh-CN.ts                 # 所有面向用户的中文文案
│   └── useText.ts               # 取文案的 hook（未来可接 i18next）
│
├── styles/
│   ├── globals.css              # Tailwind v4 @theme、重置、滚动条等
│   └── fonts.css                # 中文字体栈
│
├── types/                       # 跨模块共享类型（仅纯类型）
│   ├── api.ts                   # 对齐 ui/src/api.ts 当前的 type 定义
│   ├── document.ts              # 单据 status/流转
│   └── index.ts
│
├── test/
│   ├── setup.ts                 # 引入 jest-dom、msw、matchMedia polyfill
│   ├── msw/
│   │   ├── handlers.ts
│   │   └── server.ts
│   └── test-utils.tsx           # QueryClientProvider + Router wrapper
│
└── env.d.ts                     # Vite env 类型
```

## 3. 命名规范

| 对象 | 规范 | 示例 |
|------|------|------|
| 组件文件 | kebab-case.tsx，组件名 PascalCase | `kpi-card.tsx` → `export function KpiCard` |
| Hook 文件 | `use-xxx.ts` | `use-conversation.ts` → `useConversation` |
| Store 文件 | `xxx-store.ts`，导出 `useXxxStore` | `conversation-store.ts` |
| API 文件 | 资源名单数/复数按路径 | `purchase-inbound.ts` 对应 `/v1/purchase-inbounds` |
| 类型 | 接口 `XxxRecord` / `XxxDetail` / `XxxLine` / `XxxPayload` | —— |
| Query key | `['purchase-inbound', 'list', filters]` 数组风格 | 在 `lib/queries/keys.ts` 统一 |
| 文件名禁止 | 默认 `default export`（除了 `React.lazy` 页面组件） | —— |

## 4. 导出面与模块边界

- **每个 feature 根目录下 `index.ts` 只导出：**
  - 路由组件（若需要跨 feature 挂载）
  - 必要 hook / 类型（如 `useCurrentUser`、`PermissionProfile`）
- **禁止跨 feature 深度 import**：不准 `from '@/features/sales-outbound/components/xyz.tsx'`；要跨用，先抽到 `@/components/*` 或 `@/lib/*`。
- **`@/lib/queries`** 才是多 feature 共享查询的落脚点（例如 inventory 既被 dashboard 又被对话式录单使用）。

## 5. 路径别名

`tsconfig.app.json`：

```jsonc
{
  "compilerOptions": {
    "baseUrl": ".",
    "paths": {
      "@/*": ["src/*"]
    }
  }
}
```

`vite.config.ts`：

```ts
import tsconfigPaths from 'vite-tsconfig-paths'

export default defineConfig({
  plugins: [react(), tailwindcss(), tsconfigPaths()],
})
```

## 6. 关键入口文件草案

### `src/main.tsx`

```tsx
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { RouterProvider } from 'react-router'
import { AppProviders } from '@/app/providers'
import { router } from '@/app/router'
import '@/styles/globals.css'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <AppProviders>
      <RouterProvider router={router} />
    </AppProviders>
  </StrictMode>,
)
```

### `src/app/providers.tsx`

```tsx
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { ReactQueryDevtools } from '@tanstack/react-query-devtools'
import { TooltipProvider } from '@/components/ui/tooltip'
import { Toaster } from 'sonner'

const queryClient = new QueryClient({
  defaultOptions: {
    queries: { staleTime: 30_000, retry: 1, refetchOnWindowFocus: false },
  },
})

export function AppProviders({ children }: { children: React.ReactNode }) {
  return (
    <QueryClientProvider client={queryClient}>
      <TooltipProvider delayDuration={150}>
        {children}
        <Toaster position="top-center" richColors closeButton />
      </TooltipProvider>
      {import.meta.env.DEV && <ReactQueryDevtools buttonPosition="bottom-right" />}
    </QueryClientProvider>
  )
}
```

### `src/app/router.tsx`

参考 [07-routing-auth.md](./07-routing-auth.md)。

## 7. 约束：文件规模

- `main.tsx` ≤ 30 行
- 路由表 `router.tsx` ≤ 250 行（超过就按模块拆成 `features/<x>/route.tsx` 导出 `RouteObject`）
- 单个 feature `pages/*.tsx` ≤ 200 行
- 单个表单 schema 文件 ≤ 150 行
