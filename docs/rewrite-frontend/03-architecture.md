# 03 · 架构

## 1. 分层

```
┌─────────────────────────────────────────────────────────────┐
│  UI Layer (pages / routes / shell)                          │
│  - React Router 路由节点                                    │
│  - Framer Motion 页面过渡                                   │
├─────────────────────────────────────────────────────────────┤
│  Feature Layer (features/<domain>)                          │
│  - 组件、hooks、表单、列表、详情、命令（mutations）           │
│  - 每个 feature 自治，只暴露少量公共导出                    │
├─────────────────────────────────────────────────────────────┤
│  Data Layer                                                 │
│  - @/lib/api: axios 实例、拦截器                            │
│  - @/lib/api/<resource>.ts: 每资源一文件，纯函数           │
│  - @/lib/queries/<resource>.ts: TanStack Query hooks       │
│  - @/lib/stores: Zustand slices                            │
├─────────────────────────────────────────────────────────────┤
│  Cross-cutting                                              │
│  - auth guards / permission checks                          │
│  - i18n (@/locales), toast, a11y helpers                    │
│  - analytics / audit hooks（预留）                          │
├─────────────────────────────────────────────────────────────┤
│  Backend (Go, unchanged)                                    │
└─────────────────────────────────────────────────────────────┘
```

## 2. 模块（features）切分

| Feature | 职责 | 后端接口 |
|---------|------|----------|
| `auth` | 登录/注册/OIDC/刷新/`/me` | `/v1/auth/*`、`/v1/me` |
| `shell` | 应用壳：布局、侧边栏、顶栏、命令面板 | —— |
| `dashboard` | 老板看板：KPI、趋势、热销、预警 | `/v1/dashboard/*` |
| `conversation` | 对话式录单：聊天、草稿、commit | `/v1/conversations/*` |
| `master-data` | 商品、供应商、客户、仓库（含导入模板、导入结果） | `/v1/products`、`/v1/suppliers`、`/v1/customers`、`/v1/warehouses` |
| `inventory` | 实时库存、流水、导出 | `/v1/inventory`、`/v1/stock-movements` |
| `purchase-inbound` | 采购入库单 | `/v1/purchase-inbounds/*` |
| `purchase-return` | 采购退货单 | `/v1/purchase-returns/*` |
| `sales-outbound` | 销售出库单 | `/v1/sales-outbounds/*` |
| `sales-return` | 销售退货单 | `/v1/sales-returns/*` |
| `stock-count` | 盘点单 | `/v1/stock-counts/*` |
| `stock-adjust` | 调整单 | `/v1/stock-adjusts/*` |
| `settlement` | 应收、应付、对账、收付款、附件 | `/v1/settlements/*` |
| `audit-log` | 审计日志 | `/v1/audit-logs` |
| `user-admin` | 成员列表、角色、状态、密码 | `/v1/users`、`/v1/users/:id/*` |
| `admin-console` | RBAC 矩阵 + 告警阈值 | `/v1/admin-console` |
| `live-sync` | SSE/WS 实时协作（若后端启用） | `/v1/live-sync` |

## 3. 数据流

```
┌──────────┐        useQuery           ┌──────────────┐
│  View    │◀────────────────────────▶│ TanStack     │
│ (React)  │                           │ Query Cache  │
└──────────┘                           └──────────────┘
     ▲                                        │
     │ useMutation +                          │ axios call
     │ optimistic update                      ▼
     │                                 ┌──────────────┐
     │                                 │ api client   │
     │                                 │ (axios inst) │
     │                                 └──────────────┘
     │                                        │
     │                                        ▼
     │                                 Go backend /v1/
     │
     │ Zustand
     ▼
┌──────────┐
│ UI State │  (sidebar open, draft, conversation session,
│  Store   │   theme, command-palette open, pending toasts)
└──────────┘
```

- **读**：组件用 `useXxxQuery`；Query 负责缓存、去重、重试、失效。
- **写**：组件用 `useXxxMutation`；mutation 的 `onSuccess` 负责 `queryClient.invalidateQueries(['xxx'])`。
- **UI 状态**：Zustand slices（如 `useShellStore`、`useConversationStore`）用 `subscribeWithSelector`，避免不必要 re-render。
- **URL 状态**：列表筛选、分页、tab 放在 `searchParams`，刷新/分享可复原。

## 4. 跨模块通信约定

1. **feature 之间不直接 import 对方的组件**，只引 `@/lib/...` 里的类型、hooks。例外：`shell` 作为布局宿主，可引各 feature 的 route 定义。
2. **永远不要在组件里写裸 axios**，全部经过 `@/lib/api/<resource>.ts`。
3. **Query key 必须定义在 feature 内 `queries.ts` 并集中 export**（见 [06](./06-state-management.md)）。
4. **乐观更新**只在"本地可预测"的列表/详情（如审核状态更新）做，复杂聚合直接 invalidate。
5. **toast / 通知**仅在命令端（mutation）触发；查询端不弹 toast（用空态/错误态承载）。

## 5. 边界与取舍

- **SSR**：无。懒猫微服是反代到 Nginx 静态资源 + Go 后端 API，CSR 足够。
- **离线**：无。MVP 不做 Service Worker / PWA。
- **多 tab 协作**：无强需求。若后端 `live-sync` 启用，看板与对话做被动订阅即可。
- **SSO 深度集成**：只对 `/v1/auth/oidc/start|callback` 做客户端重定向消费，不做静默 renew。
- **多租户**：后端目前单组织，前端不做 org switcher。

## 6. 设计原则

1. **一件事只做一次**：若 Query 能表达，就不要 Zustand copy；若 URL 能表达，就不要本地 state。
2. **组件 ≤ 200 行**：超过就抽子组件或 hook。
3. **每个 feature 目录下有 `README.md` 或 `index.ts` 明确导出面**：跨模块依赖可审。
4. **所有交互有反馈**：loading、empty、error、success 四态必须都有（见 [09](./09-ux-non-technical.md)）。
5. **可访问性先行**：Radix 底座不被改坏；表单 `<label for>`、aria、focus ring 都要在。

## 7. 性能策略

- 路由级 **code splitting**：每个 feature page 组件 `lazy(() => import())`。
- 图表、富文本、日期选择器等大组件 **按需引入**。
- 大列表（库存、流水、对账）用 **虚拟滚动**（`@tanstack/react-virtual`）或分页。
- 导出按钮触发 `blob` 下载时要有 loading 状态防抖。
- 图片/图标走 `lucide-react`（SVG 内联），不引第三方图片 CDN。
