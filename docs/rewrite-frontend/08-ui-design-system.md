# 08 · UI 设计体系

## 1. 设计理念

两种用户视角并存：

- **员工视角**（录单、查询）：强调"快"、"稳"、"不怕点错"；内容留白多、交互路径短。
- **老板视角**（看板、审计）：强调"厚重"、"贵气"、"全"；数据密度高、视觉层次强、预警清晰。

共用一套 tokens，靠**密度（compact / normal / relaxed）**与**色彩强度**切换氛围。

## 2. 主题 Tokens（Tailwind v4 `@theme`）

```css
/* src/styles/globals.css */
@import "tailwindcss";

@theme {
  --font-sans: 'Inter', 'Pingfang SC', 'Microsoft YaHei', system-ui, sans-serif;
  --font-mono: 'JetBrains Mono', ui-monospace, monospace;

  /* 品牌主色：稳重的深蓝 + 活力的蓝紫 */
  --color-brand-50:  oklch(0.97 0.02 250);
  --color-brand-100: oklch(0.93 0.04 250);
  --color-brand-500: oklch(0.58 0.16 258);
  --color-brand-600: oklch(0.52 0.17 258);
  --color-brand-700: oklch(0.45 0.17 258);
  --color-brand-900: oklch(0.28 0.10 258);

  /* 状态色 */
  --color-success-500: oklch(0.62 0.14 155);
  --color-warning-500: oklch(0.74 0.16 85);
  --color-danger-500:  oklch(0.60 0.20 27);
  --color-info-500:    oklch(0.64 0.14 230);

  /* 中性色（双主题） */
  --color-surface: oklch(1 0 0);
  --color-surface-muted: oklch(0.97 0.005 240);
  --color-border: oklch(0.90 0.005 240);
  --color-foreground: oklch(0.20 0.01 240);
  --color-foreground-muted: oklch(0.46 0.01 240);

  /* 圆角、阴影 */
  --radius-sm: 0.375rem;
  --radius-md: 0.625rem;
  --radius-lg: 0.875rem;
  --radius-xl: 1.25rem;

  --shadow-elev-1: 0 1px 2px oklch(0 0 0 / 0.05), 0 1px 3px oklch(0 0 0 / 0.08);
  --shadow-elev-2: 0 4px 10px oklch(0 0 0 / 0.06), 0 10px 30px oklch(0 0 0 / 0.08);
}

@media (prefers-color-scheme: dark) {
  @theme {
    --color-surface: oklch(0.20 0.01 240);
    --color-surface-muted: oklch(0.24 0.01 240);
    --color-border: oklch(0.32 0.01 240);
    --color-foreground: oklch(0.96 0.005 240);
    --color-foreground-muted: oklch(0.70 0.005 240);
  }
}

/* 基础重置 */
html, body {
  @apply bg-[--color-surface] text-[--color-foreground] font-sans antialiased;
}

/* 关闭不必要的动效 */
@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after {
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.01ms !important;
  }
}
```

## 3. 密度与字号

| 密度 | 行高 | 表格行 | 适用 |
|------|------|--------|------|
| `compact` | 1.3 | 36px | 看板、对账、审计等"老板视角" |
| `normal` | 1.45 | 44px | 默认 |
| `relaxed` | 1.6 | 52px | 引导、登录、空页 |

字号（rem）：`xs=.75 / sm=.85 / base=.95 / md=1.05 / lg=1.2 / xl=1.5 / 2xl=2`（稍放大，利于老板扫读与老人使用）。

## 4. 颜色用法规则

| 用途 | 建议 |
|------|------|
| 品牌主色 | `brand-500`，CTA 按钮、侧栏选中、图表主色 |
| 成功 | `success-500`（勿用 green-emerald 默认） |
| 警告 | `warning-500`（低库存、临期） |
| 危险 | `danger-500`（作废、删除） |
| 信息 | `info-500`（提示条、帮助气泡） |
| 中性 | 所有文字仅用 `foreground` / `foreground-muted`，不用 hex |

## 5. shadcn/ui 清单与定制

首期引入清单见 [02-tech-stack.md](./02-tech-stack.md) §必装。定制规则：

- **品牌色替换**：`components.json` 里 `tailwind.cssVariables = true`，再把 shadcn 默认的 CSS vars `--primary`、`--ring` 改为 `brand-500`。
- **Radius**：`--radius: 0.625rem`，与 tokens 的 `--radius-md` 对齐。
- **Button**：新增 `variant="soft"`（浅底深字，用于次要按钮）、`variant="brand"`（CTA）。
- **Card**：顶部 `border-t-4` 变体，用于看板 KPI 卡强调。
- **Table**：加 `density` 属性；默认 `normal`，看板/对账切 `compact`。
- **Dialog**：所有落账动作（审核、作废、收付款）走 `AlertDialog`，默认确认按钮是次级，取消按钮是主色（防止误操作）。
- **Toast**：统一 Sonner；不引 shadcn 默认 `toast`。

## 6. 图标规范

- 全部 `lucide-react`；图标尺寸：内联 16px、按钮 18px、导航 20px、KPI 卡 24px。
- 禁止 emoji（尤其是业务文案里）。

## 7. 可访问性（A11y）

| 要求 | 落地 |
|------|------|
| 键盘可达 | 所有 Radix 组件已具备；自写组件用 `role` + `tabIndex` |
| Focus ring | 统一 `outline-2 outline-offset-2 outline-[--color-brand-500]`，禁止 `outline: none` 裸用 |
| aria | 表单 `<Label htmlFor>`、错误用 `aria-describedby`、`aria-invalid` |
| 对比度 | 文字与背景对比度 ≥ 4.5:1；次要文字 ≥ 3:1 |
| 动效 | `prefers-reduced-motion: reduce` 时禁用所有非必要动画 |
| 语言 | `<html lang="zh-CN">` |
| Skip link | "跳到主内容" 的隐藏链接，Tab 可见 |

## 8. 布局系统

- **App shell**：左侧栏（可折叠，默认 240px，折叠 64px）+ 顶栏（56px，含面包屑、搜索、用户菜单）+ 主区域（`min-w-0 flex-1 overflow-y-auto`）。
- **响应式**：断点 `sm=640 md=768 lg=1024 xl=1280 2xl=1536`；≤ `md` 侧栏变 drawer。
- **内容宽度**：表单详情页 `max-w-3xl`；列表页 `max-w-7xl`；看板大屏 `max-w-screen-2xl`。
- **Spacing**：常用 `gap-4 / gap-6 / gap-8`；section 间距 `space-y-6`。

## 9. 图表主题

Recharts 全局包 `<ChartProvider>`（自写），注入默认：

- 轴线颜色 `--color-border`
- 网格颜色 `--color-surface-muted`
- 系列色板：brand → info → success → warning → danger → 灰
- Tooltip 用 shadcn `Card` 样式（而不是默认白框）

## 10. 打印样式

- `@media print`：隐藏侧栏、顶栏、toast；单据详情页允许打印（采购/销售/出入库）。
- 提供 `.printable` 类，表格单据导出到 PDF 的打印体验可用。

## 11. 组件示例清单

| 通用 | 描述 |
|------|------|
| `PageHeader` | 标题 + 描述 + 右侧 actions + breadcrumb slot |
| `PageSection` | 卡片 + 标题 + 工具条 + children |
| `DataTable` | TanStack Table 风格 + 密度 + 空态 + 列筛选 |
| `EmptyState` | 图标 + 中文标题 + 说明 + 推荐操作按钮 |
| `ErrorState` | 重试按钮 + 详细错误可展开 |
| `LoadingState` | skeleton 行或 `Progress`（用于导出按钮） |
| `AmountInput` | 自动 cents 转换；失焦格式化为千分位 |
| `AmountDisplay` | 按 cents 展示人民币 `¥ 1,234.56` |
| `DateTimeDisplay` | RFC3339 → 本地 `2026-04-20 10:30` |
| `StatusPill` | 单据状态 colored pill：DRAFT / SUBMITTED / APPROVED / CANCELED / COMPLETED |
| `RoleBadge` | 角色胸牌 |
| `ConfirmButton` | 带二次确认的按钮（用 AlertDialog 包装） |

## 12. 设计原则总结

1. **克制**：不堆渐变、不堆阴影、不堆 neon。
2. **层级**：最多 3 层视觉层级（标题 / 副标题 / 正文）。
3. **数据先行**：列表页优先展示关键信息（金额、状态、对象），操作列永远靠右。
4. **错误可见**：表单错误在字段下方红字 + 顶部 summary。
5. **空态有温度**：每个空态都有一句中文友好建议（"还没有单据，点上方新建去录一张吧"）。
