# 12 · 看板（老板大屏）与 BI

> `roadmap.md` 明确：**“哪怕底层是很简单的聚合查询，表层也要做得极具专业感”**。看板是最重要的"销售演示面"。

## 1. 路由与布局

路由：`/dashboard`

布局（`≥ 1280px` 时 12 栏网格）：

```
┌──────────────┬──────────────┬──────────────┬──────────────┐
│  KPI-1       │  KPI-2       │  KPI-3       │  KPI-4       │
│  待审核       │  本月销售     │  库存品项     │  应收未结    │
├──────────────┴──────────────┼──────────────┴──────────────┤
│                              │                              │
│   趋势曲线                   │   预警清单                   │
│   (近 14 天采购/销售/毛利)    │   低库存 / 待审 / 超期结算    │
│                              │                              │
├──────────────────────────────┼──────────────────────────────┤
│   热销排行 Top 5             │   最近单据                   │
└──────────────────────────────┴──────────────────────────────┘
```

`< lg` 响应式：改为 2 列；再小改为 1 列。

## 2. 数据来源

| 区块 | 接口 |
|------|------|
| 4 张 KPI 卡 + 热销 + 最近单据 | `GET /dashboard/overview` |
| 趋势曲线 | `GET /dashboard/trends?days=14` |
| 预警清单 | `GET /dashboard/alerts?limit=12` |
| 运营导出 | `GET /dashboard/reports/operations/export?days=30` |

统一 TanStack Query hook：

```ts
useDashboardOverview()    // staleTime 20s
useDashboardTrends(days)  // staleTime 60s
useDashboardAlerts(limit) // staleTime 30s
```

## 3. KPI 卡

每张卡的字段：

- `label`（"本月销售金额"）
- `value`（大号数字，count-up 动画）
- `delta`（环比 / 同比，小字 + 上下箭头；若后端没给则隐藏）
- `hint`（"近 30 天" / "含税"）
- `accent`（蓝/绿/橙/红，对应信息/成功/警告/危险）

组件：

```tsx
<KpiCard
  label="本月销售金额"
  value={<CurrencyCents cents={metrics.sales_amount_30d_cents} />}
  hint="近 30 天"
  accent="info"
  icon={<TrendingUp />}
/>
```

count-up 动画用 `motion/react` 的 `animate` + `useMotionValue` 组合；`prefers-reduced-motion` 时直接静态值。

## 4. 趋势曲线（Recharts）

- 数据：`DashboardTrendPoint[]`（`date` / `purchase_amount_cents` / `sales_amount_cents` / `gross_profit_cents` / 两个 doc_count）
- 图形：双折线 + 柔和渐变区域，品牌色 + info 色
- 交互：
  - 切 `7 / 14 / 30 天`（Tab）
  - 悬停 tooltip：日期 + 三个金额格式化
  - Legend 可切换系列
- 导出按钮：`导出本月运营报表`（调 `exportDashboardOperationsReport`）

```tsx
<ResponsiveContainer width="100%" height={320}>
  <AreaChart data={points}>
    <defs>
      <linearGradient id="gSales" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stopColor="var(--color-brand-500)" stopOpacity={0.3} />
        <stop offset="100%" stopColor="var(--color-brand-500)" stopOpacity={0} />
      </linearGradient>
    </defs>
    <CartesianGrid vertical={false} stroke="var(--color-border)" />
    <XAxis dataKey="date" />
    <YAxis tickFormatter={formatShortCny} />
    <Tooltip content={<ChartTooltip />} />
    <Legend />
    <Area type="monotone" dataKey="sales" stroke="var(--color-brand-500)" fill="url(#gSales)" />
    <Line type="monotone" dataKey="purchase" stroke="var(--color-info-500)" />
  </AreaChart>
</ResponsiveContainer>
```

## 5. 预警清单

- 数据：`DashboardAlert[]`
- 类型分组：库存（低库存/呆滞）、单据（待审核）、结算（超期）
- 每条：`severity` chip + `title` + `message` + 时间
- 点击跳到对应详情（用 `entity_type` + `entity_id` 构造 URL）
- 空态："没有需要处理的预警，一切正常。☺"

## 6. 热销排行

- `DashboardHotProduct[]`
- 列：排名、商品名、销量、销售额、毛利（后端给就展示）
- 点击跳 `/master-data/products?keyword=商品名`

## 7. 最近单据

- `DashboardRecentDocument[]`
- `doc_type` 映射到中文：采购入库 / 销售出库 / 采购退货 / 销售退货 / 盘点 / 调整
- 点击跳 `/documents/<type>/<id>`

## 8. 视觉"厚重感"细节

- **顶部欢迎条**：`"<用户昵称>，早上好。今天是 2026-04-20"`（根据本地时间选问候语）
- **品牌色 glow**：KPI 卡顶部 4px 品牌色条
- **数字字体**：`font-variant-numeric: tabular-nums`，避免数字抖动
- **图表坐标轴与网格**：细、浅，让数据变"主角"
- **动画节奏**：KPI 数字 count-up 600ms ease-out；图表首次渲染 stagger 各系列 100ms
- **空态也不空**：若全是 0，展示一句温柔提示 + 新建按钮

## 9. 权限差异

- 低权限角色（buyer/seller/warehouse_clerk）访问 `/dashboard` 时隐藏"结算未结"卡 + "毛利"相关（后端若返回 0 则前端也不展示以免误导）。
- `auditor` 看板只读，不展示"新建"按钮。

## 10. 导出

- 运营报表：顶部 `⬇ 导出本月报表`（次级按钮），触发 `GET /dashboard/reports/operations/export?days=30` 的 blob 下载。
- 趋势图附近：`导出 CSV`（可选，MVP 可不做）。

## 11. 实时更新（live-sync 可选）

- 若后端 live-sync 开启，`useLiveSyncSubscribe(['dashboard'])` 收到事件后 `invalidateQueries(queryKeys.dashboard.overview)`。
- 未开启时 10s auto-poll（`refetchInterval`）。

## 12. 性能

- `useDashboardOverview` 一次调用取所有；若慢拆成 `kpi` + `hot` + `recent` 三次并发。
- 图表组件 lazy 引入，避免首屏加载 Recharts（首次进入 dashboard 才加载）。
- `recharts` 的 `AnimationDuration` 设 300ms；`prefers-reduced-motion` 置 0。

## 13. 可测性

- KPI 卡 `data-testid="kpi.<key>"`
- 趋势图 `data-testid="chart.trend"`
- 预警项 `data-testid="alert.<index>"`
- E2E：登录后 → dashboard 显示 ≥ 4 张 KPI 卡 → 切换趋势 tab 不抛错
