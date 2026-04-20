# 16 · 测试策略

## 1. 分层目标

| 层 | 工具 | 覆盖对象 | 目标 |
|----|------|----------|------|
| 单元测试 | Vitest | 纯函数（format、schema、helpers）、Zustand slice、Query key 生成、mappers | ≥ 80% 分支 |
| 组件测试 | Vitest + @testing-library/react + MSW | 表单、表格、对话气泡、控件 | ≥ 60%，关键表单 100% |
| E2E | Playwright | 登录、对话录单主路径、单据全生命周期、看板、对账、管理台 | 主路径 100% |
| 视觉回归 | Playwright 截图（可选，MVP 不强制） | 看板、对话、单据详情 | —— |

## 2. 目录

```
ui/src/test/
├── setup.ts                  # jest-dom、matchMedia polyfill、启动 MSW server
├── msw/
│   ├── handlers.ts           # 全接口 handler，返回 envelope
│   └── server.ts             # setupServer
├── test-utils.tsx            # 包 QueryClientProvider、MemoryRouter、AuthProvider
└── factories/
    ├── user.ts
    ├── product.ts
    ├── document.ts
    └── ...
ui/e2e/
├── capture.spec.ts           # 保留：截图脚本（产出截图归档）
├── auth.spec.ts
├── conversation.spec.ts
├── purchase-inbound.spec.ts
├── sales-outbound.spec.ts
├── stock-count.spec.ts
├── dashboard.spec.ts
├── settlement.spec.ts
└── admin.spec.ts
```

## 3. Vitest 配置

`vite.config.ts`：

```ts
export default defineConfig({
  // ...
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    css: true,
    coverage: { reporter: ['text', 'html'] },
    globals: false,
  },
})
```

`src/test/setup.ts`：

```ts
import '@testing-library/jest-dom/vitest'
import { beforeAll, afterEach, afterAll } from 'vitest'
import { server } from './msw/server'

beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

// 补 polyfill
if (!window.matchMedia) {
  window.matchMedia = () => ({
    matches: false,
    media: '', onchange: null,
    addListener: () => {}, removeListener: () => {},
    addEventListener: () => {}, removeEventListener: () => {},
    dispatchEvent: () => false,
  }) as any
}
```

## 4. MSW Handler 模板

```ts
// handlers.ts
import { http, HttpResponse } from 'msw'

const BASE = '/api/v1'

function envelope<T>(data: T, success = true) {
  return HttpResponse.json({ success, code: 'OK', data })
}

export const handlers = [
  http.get(`${BASE}/me`, () => envelope(mockUser())),
  http.post(`${BASE}/auth/login`, async () => envelope(mockAuthResp())),
  http.get(`${BASE}/products`, () => envelope({ items: mockProducts() })),
  http.post(`${BASE}/purchase-inbounds`, async () => envelope(mockPurchaseInbound())),
  http.post(`${BASE}/purchase-inbounds/:id/approve`, ({ params }) =>
    envelope({ ...mockPurchaseInbound(), id: String(params.id), status: 'APPROVED' })),
  // ...（所有接口都给默认 happy path）
]
```

错误 case 在单测里 `server.use(http.get(..., () => new HttpResponse(null, { status: 500 })))` 临时覆盖。

## 5. `test-utils.tsx`

```tsx
export function renderWithProviders(ui: ReactElement, opts?: { route?: string; queryClient?: QueryClient }) {
  const queryClient = opts?.queryClient ?? new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: 0 } },
  })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[opts?.route ?? '/']}>
        <TooltipProvider>{ui}</TooltipProvider>
      </MemoryRouter>
    </QueryClientProvider>,
  )
}
```

## 6. 单元测试清单（示例）

| 文件 | 关键用例 |
|------|----------|
| `lib/format/cents.test.ts` | `fromCents(0) === 0`；`toCents('12.34') === 1234`；`formatCNY(123450)` |
| `lib/schemas/common.test.ts` | `cnyAmount.parse('1.234')` 报错；负数报错；空串报错 |
| `lib/api/idempotency.test.ts` | 命中/未命中规则各 2 条 |
| `lib/queries/keys.test.ts` | 同输入产生同 key；Object.freeze 防误改 |
| `lib/rbac/has-permission.test.ts` | owner 任意 true；auditor `view_audit=true, approve=false` |
| `features/conversation/state.test.ts` | `phase` 的迁移路径，只允许合法转换 |

## 7. 组件测试清单

| 组件 | 关键用例 |
|------|----------|
| `LoginForm` | 空密码 → 表单错误；200 → navigate to `/dashboard` |
| `AmountInput` | 输入 `12.345` 报错；失焦展示 `¥ 12.30` |
| `LineItemsEditor` | 添加/删除行；合计实时更新 |
| `ProductCombobox` | 模糊搜索、空时显示"新建 xxx"按钮 |
| `PurchaseInboundCreateForm` | 提交成功调 mutation；接口返回 VALIDATION_ERROR 时 setError |
| `StatusPill` | 所有状态渲染预期文案 |
| `KpiCard` | `value` 变化触发 count-up（非 reduced-motion） |
| `ChatPane` | 选项点击发送；系统消息渲染；commit 后 transition 到 committed 状态 |

## 8. E2E 清单（Playwright）

主路径（必须绿）：

1. 访问 `/` → 重定向到 `/login`；OIDC 开关显示
2. 本地账号登录成功 → 看板展示 KPI
3. 打开 `/chat` → 输入快速指令 → 点击选项补全 → 确认提交 → 单据跳转到详情
4. 库存查询：按商品搜索 → 显示 on_hand；点击行展开"近 30 天流水"
5. 在 `/admin/console` 切换一个权限 → 保存 → 非 admin 视图按钮消失
6. 应收登记一笔收款 → 附件上传成功 → 未结金额减少
7. 审计日志按 `doc_type` 筛选 → 有对应记录

`playwright.config.ts` 保留 `baseURL: process.env.BASE_URL || 'http://localhost:5173'`。

## 9. testid 约定

- 每个交互点必须 `data-testid` 稳定命名；不依赖文案。
- 命名空间前缀：`btn.*`、`input.*`、`combobox.*`、`dialog.*`、`toast.*`、`chat.*`、`kpi.*`、`table.*`、`row.*`。
- 测试用 `getByTestId(...)`；不依赖 class 或位置。

## 10. CI

- 单测：`npm run test -- --run` 在 push 前本地必跑；CI（若接 Gitea Actions）跑 `npm ci && npm run build && npm test`。
- E2E：MVP 阶段本地跑；上线前手动 `npm run test:e2e`。
- Lint + Typecheck：`npm run lint`、`tsc -b --noEmit` 也加入 CI。

## 11. 可见性

- `package.json` 脚本：
  - `"test": "vitest run"`
  - `"test:watch": "vitest"`
  - `"test:coverage": "vitest run --coverage"`
  - `"test:e2e": "playwright test"`
  - `"lint": "eslint . --max-warnings=0"`
  - `"typecheck": "tsc -b --noEmit"`

## 12. Mock 数据工厂

统一放 `src/test/factories/`。每种实体一个 `makeX(overrides?)`，返回满足类型定义的 object。让单测更快写、MSW 更灵活。
