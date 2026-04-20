# 01 · 关键决策

> 本文件汇总所有需要「一次拍板、之后按它走」的决策。每条都有 **选择 / 理由 / 放弃项**，避免实施时反复讨论。

## A. 语言与严格度

| 项 | 决策 | 理由 |
|----|------|------|
| 语言 | TypeScript 5.9+ | 与当前 `tsconfig` 版本一致；新写代码 100% `.ts` / `.tsx` |
| `strict` | `true` | 所有严格选项全开：`strictNullChecks`、`noImplicitAny`、`strictFunctionTypes`、`strictBindCallApply` 等 |
| `noUncheckedIndexedAccess` | `true` | 数组下标访问必须 narrow，杜绝 `undefined` 泄漏 |
| `exactOptionalPropertyTypes` | `true` | 可选字段 `undefined` 必须显式写 |
| `verbatimModuleSyntax` | `true` | 清晰区分 type-only import |
| ESLint | `@typescript-eslint` + `eslint-plugin-react-hooks` + `eslint-plugin-react-refresh` | 新旧 React 19 插件集 |

## B. 框架版本

| 项 | 选择 | 放弃项 / 备注 |
|----|------|--------|
| React | **19.x** | 使用 `use()`、Actions、`useOptimistic`、`useFormStatus` |
| Vite | 保持当前主版本线（6/7，与 `@tailwindcss/vite` 兼容即可） | 不降到 5 |
| Node | ≥ 20.19（沿用 `package.json` engines） | —— |

## C. 样式体系

| 项 | 决策 | 理由 |
|----|------|------|
| Tailwind | **v4**（`@tailwindcss/vite`） | 沿用现行管道，零配置；设计 tokens 用 CSS `@theme` |
| 组件库 | **shadcn/ui copy 模式**，源码落在 `src/components/ui/` | 可深度改造；不锁死第三方版本 |
| Radix UI | 通过 shadcn 组件间接引入（不直接 add） | —— |
| CSS-in-JS | 不用 | 统一 utility + CSS vars |
| 图标 | `lucide-react` | 与 shadcn 默认一致；tree-shake 友好 |
| 类名工具 | `clsx` + `tailwind-merge`（`cn()`） | —— |
| 变体 | `class-variance-authority`（CVA） | 与 shadcn 一致；少量自写组件也用 |

## D. 状态与数据

| 项 | 决策 | 职责 |
|----|------|------|
| 服务端缓存 | **TanStack Query v5** | 所有 `/v1/*` 读写、失效、乐观更新、分页、无限滚动 |
| 客户端 UI 状态 | **Zustand 4**（带 `persist` 中间件） | 登录 token 指纹、会话草稿、对话 session、抽屉/弹窗栈、主题 |
| URL 状态 | `React Router` searchParams + `nuqs` （可选） | 列表筛选、分页、tab 选中 |
| 表单 | **React Hook Form + Zod + `@hookform/resolvers`** | 所有可提交表单 |
| 全局事件 | 不用 event bus；用 Query invalidation + Zustand subscribe | —— |

Redux、Jotai、MobX、XState 都明确不用。

## E. 路由

| 项 | 决策 |
|----|------|
| 库 | **React Router v7** data router（`createBrowserRouter`） |
| 鉴权守卫 | 自写 `<RequireAuth>` / `<RequireRole>` wrapper（不依赖 loader 重定向） |
| 懒加载 | 每个业务模块路由使用 `lazy:` 或 `React.lazy`；首屏只含 Shell + Dashboard |
| 基础路径 | 相对部署，`basename="/"`（懒猫微服反代到 `/`） |

## F. 动效

| 项 | 决策 |
|----|------|
| 库 | **Framer Motion 12** |
| 原则 | 每条动效都要说明“能被 `prefers-reduced-motion` 关掉” |
| 范围 | 页面过渡、抽屉/弹窗、列表项 stagger、看板数字 count-up |
| 禁用 | 无含义的装饰循环动画 |

## G. 图表

| 项 | 决策 | 理由 |
|----|------|------|
| 看板图表 | **Recharts** | 社区成熟、主题可配；看板要的是“足够”不是“极致” |
| 大屏微动效 | 与 Framer Motion 组合做 count-up / 曲线 reveal | —— |
| ECharts | 暂不引入 | 体积大、主题与 shadcn 不合 |

## H. HTTP 客户端

| 项 | 决策 |
|----|------|
| 库 | **Axios 1.x** |
| 拦截器 | `Authorization`、`401 → refresh`、`Idempotency-Key` 自动注入 POST 幂等端点 |
| 下载 | 统一 `responseType: 'blob'` + `parseDownloadFilename` 帮手 |
| 取消 | 走 TanStack Query 的 `AbortSignal` |
| 重试 | 仅 idempotent GET 请求，由 Query 控制 |

## I. 日期与数值

| 项 | 决策 |
|----|------|
| 日期库 | **date-fns 3**（tree-shake 友好） |
| 时区 | 后端 UTC；前端按浏览器时区展示，公用 `formatLocalDateTime()` |
| 金额 | 后端 `*_cents`（整数分）；封装 `fromCents(n)` / `toCents(x)` + 人民币展示 |
| 百分比 | `tax_rate_bps`（basis points）：封装 `fromBps(bps)` |

## J. 国际化

| 项 | 决策 |
|----|------|
| MVP 语言 | 中文单语 |
| 组织 | 所有文案集中到 `src/locales/zh-CN.ts` + `useText()` hook |
| i18n 库 | 暂不引 `i18next`；等真正做双语再替换 `useText()` 内部实现 |

## K. 包管理器与工作流

| 项 | 决策 |
|----|------|
| 包管理器 | **npm**（沿用 `ui/package-lock.json`） |
| 脚本 | `dev` / `build` / `preview` / `test` / `test:e2e` 保留；新增 `lint` |
| Node | `>=20.19.0 || >=22.12.0`（与旧 engines 一致） |
| 工具链版本锁 | `package.json` engines + `.nvmrc` 可选补充 |

## L. 生成代码 vs 手写

| 项 | 决策 |
|----|------|
| 类型生成 | **MVP 手写**（对齐 `api.md` 与 `backend/internal/interfaces/rest/dto/responses/common.go`） |
| 未来方向 | 后端若能出 OpenAPI，可引 `openapi-typescript` 自动生成；不作为 MVP 阻塞项 |

## M. 目录入口

| 项 | 决策 |
|----|------|
| 删除 | `ui/src/` 全部 Vue 代码、`ui/src-vue/`、`ui/src/index.css`（旧 style） |
| 保留 | `ui/package.json`（骨架）、`ui/vite.config.ts`（需重写）、`ui/tsconfig*.json`（需调严）、`ui/playwright.config.ts`、`ui/e2e/`（选择器改写）、`ui/index.html` |
| 新增 | `ui/src/main.tsx`、`ui/src/app/`、`ui/src/components/`、`ui/src/features/`、`ui/src/lib/`、`ui/src/locales/` 等（详见 [04](./04-project-structure.md)） |

## N. Git & Commit

| 项 | 决策 |
|----|------|
| 分支 | 在 `main` 直接迭代（与现有工作流一致） |
| 提交信息风格 | 沿用 Conventional Commits：`feat(ui)`、`refactor(ui)`、`chore(ui)` |
| Lockfile | 提交 `package-lock.json` |

## O. 测试

| 项 | 决策 |
|----|------|
| 单测 | **Vitest** + **@testing-library/react** + **@testing-library/jest-dom** |
| 接口 mock | **MSW**（Node & Browser 双环境） |
| E2E | **Playwright**（沿用 `playwright.config.ts`；选择器改 `data-testid`） |
| 覆盖率目标（MVP） | 语句 ≥ 50%；核心（api client、对话、表单）≥ 80% |

---

**以上决策一旦进入实施阶段，修改需在 README 决策速查表留下变更说明。**
