# 02 · 技术栈清单

> 这是一次性需要在 `package.json` 里定稿的依赖清单。具体次要版本以安装时的 latest patch 为准，主版本锁死。

## Runtime 依赖（`dependencies`）

| 包 | 版本 | 职责 |
|----|------|------|
| `react` | `^19.0.0` | 核心 |
| `react-dom` | `^19.0.0` | 渲染 |
| `react-router` | `^7.0.0` | 路由（v7 单包，含原 react-router-dom） |
| `@tanstack/react-query` | `^5.60.0` | 服务端状态 |
| `@tanstack/react-query-devtools` | `^5.60.0` | Dev 调试（生产 tree-shake） |
| `zustand` | `^4.5.0` | UI/会话/草稿状态 |
| `react-hook-form` | `^7.54.0` | 表单 |
| `zod` | `^3.23.0` | Schema 校验 |
| `@hookform/resolvers` | `^3.9.0` | RHF + Zod 桥 |
| `framer-motion` | `^12.0.0` | 动效 |
| `axios` | `^1.13.0` | HTTP 客户端（沿用当前版本线） |
| `date-fns` | `^3.6.0` | 日期工具 |
| `clsx` | `^2.1.0` | 类名拼接 |
| `tailwind-merge` | `^2.5.0` | Tailwind 类名去冲突 |
| `class-variance-authority` | `^0.7.0` | 变体 |
| `lucide-react` | `^0.460.0` | 图标 |
| `sonner` | `^1.7.0` | Toast（shadcn 官方推荐） |
| `recharts` | `^2.15.0` | 图表 |
| `cmdk` | `^1.0.0` | 命令面板（shadcn Command 依赖） |
| `react-day-picker` | `^9.0.0` | 日期选择（shadcn Calendar 依赖） |
| `@radix-ui/react-*` | 按 shadcn add 自动引入 | 以 `react-dialog` / `react-dropdown-menu` / `react-popover` / `react-tabs` / `react-select` / `react-toast` / `react-tooltip` / `react-accordion` / `react-slot` / `react-label` / `react-separator` / `react-switch` 为起点 |

> 组件库（shadcn/ui）**不是 npm 依赖**，由 `pnpm dlx shadcn@latest add …`（或 `npx shadcn@latest add …`）把源码 copy 进 `src/components/ui/`。

## DevDependencies

| 包 | 版本 | 职责 |
|----|------|------|
| `typescript` | `~5.9.3` | 编译器（沿用） |
| `vite` | 当前主版本线（6/7） | 构建 |
| `@vitejs/plugin-react` | 最新主版本 | React 插件（用 SWC 更快：`@vitejs/plugin-react-swc`） |
| `tailwindcss` | `^4.1.0` | 样式框架（沿用） |
| `@tailwindcss/vite` | `^4.2.0` | Tailwind Vite 插件（沿用） |
| `@types/node` | `^24.x` | Node 类型（沿用） |
| `@types/react` | `^19.x` | React 类型 |
| `@types/react-dom` | `^19.x` | ReactDOM 类型 |
| `eslint` | `^9.x` | Lint |
| `@typescript-eslint/*` | `^8.x` | TS Lint |
| `eslint-plugin-react-hooks` | `^5.x` | Hooks 规则 |
| `eslint-plugin-react-refresh` | `^0.4.x` | React refresh |
| `prettier` | `^3.x` | 格式化 |
| `prettier-plugin-tailwindcss` | `^0.6.x` | Tailwind 类名排序 |
| `vitest` | `^4.x`（沿用当前） | 单测 |
| `@testing-library/react` | `^16.x` | 组件测试 |
| `@testing-library/jest-dom` | `^6.x` | 断言扩展（沿用） |
| `@testing-library/user-event` | `^14.x` | 交互模拟 |
| `jsdom` | `^29.x`（沿用） | 测试 DOM |
| `msw` | `^2.x` | 接口 mock |
| `@playwright/test` | 沿用当前 | E2E |
| `autoprefixer` / `postcss` | 仅在 Tailwind v4 需要时；v4 已内置，通常不装 | —— |

## 必装的 shadcn/ui 组件清单（首期）

`npx shadcn@latest add` 依次添加（自动引入对应 Radix 子包）：

```
button dropdown-menu dialog sheet drawer popover tooltip
input textarea label select checkbox radio-group switch
form scroll-area tabs separator avatar badge card
alert alert-dialog table toast toaster sonner command
calendar date-picker skeleton progress pagination breadcrumb
sidebar navigation-menu resizable accordion collapsible
hover-card context-menu menubar
```

第二期按需补：`chart`（Recharts 封装）、`data-table`（TanStack Table 风格）、`combobox`（基于 cmdk）。

## Vite 插件

| 插件 | 用途 |
|------|------|
| `@vitejs/plugin-react-swc` | SWC React HMR |
| `@tailwindcss/vite` | Tailwind v4 零配置 |
| `vite-tsconfig-paths` | `tsconfig` 里的 `paths` 别名支持（配合 `@/*`） |
| 自写 `proxy` | 开发期把 `/api` 转到 Go 后端 `http://localhost:8080`（具体端口以 `backend/main.go` 为准） |

## TS 别名

```jsonc
// tsconfig.app.json (摘录)
{
  "compilerOptions": {
    "baseUrl": "src",
    "paths": {
      "@/*": ["*"]
    }
  }
}
```

## 替代方案说明（为什么不选 X）

| 项 | 备选 | 为何不选 |
|----|------|----------|
| 状态库 | Redux Toolkit | 与 TanStack Query 重复 70% 能力；boilerplate 高 |
| 表单 | Formik | 与 React 19 适配、可组合性不如 RHF |
| 图表 | ECharts / Chart.js | ECharts 体积大、主题粘性强；Chart.js 自定义成本高 |
| UI 组件库 | MUI / AntD / Chakra | 主题定制难、与 Tailwind 冲突；shadcn 更灵活 |
| 路由 | TanStack Router | 学习曲线陡，生态相对小 |
| 日期 | Day.js / Moment | date-fns tree-shake 最好；Moment 已停止 |
| Toast | react-hot-toast | Sonner 是 shadcn 官方推荐；设计语言统一 |

## 已知风险与对策

- **React 19 与老生态（Testing Library、Vitest）**：MVP 期间可能会遇到 peer deps 警告，遇到就用 `--legacy-peer-deps` 临时开闸，不写入 `.npmrc`。
- **Tailwind v4 生态**：部分 shadcn registry 仍然默认 v3，`shadcn@canary` 或 `shadcn@latest` 已支持 v4，若 add 命令 failed 会手动改 `globals.css` 与 `components.json`。
- **Sonner 与 Radix Toast 重复**：只保留 Sonner，默认 shadcn 模板里 `toaster.tsx` 改为引用 Sonner。
