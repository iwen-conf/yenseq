# 13 · 单据、库存、流水

## 1. 单据总览

六类单据，结构高度同构：

| 类型 | 路由前缀 | 主要字段 |
|------|----------|----------|
| 采购入库 | `/documents/purchase-inbounds` | 供应商 / 仓库 / 明细 / 金额 |
| 采购退货 | `/documents/purchase-returns` | 源单 / 明细 / 金额 |
| 销售出库 | `/documents/sales-outbounds` | 客户 / 仓库 / 明细 / 金额 |
| 销售退货 | `/documents/sales-returns` | 源单 / 明细 / 金额 |
| 盘点单 | `/documents/stock-counts` | 仓库 / 明细（实盘） |
| 调整单 | `/documents/stock-adjusts` | 仓库 / 原因 / 明细 |

状态机统一：`DRAFT → SUBMITTED → APPROVED → COMPLETED`；任一节点可 `CANCELED`。

## 2. 公共模式

### 2.1 模块目录（以 `purchase-inbound` 为例）

```
features/purchase-inbound/
├── pages/
│   ├── list-page.tsx
│   ├── detail-page.tsx
│   └── new-page.tsx
├── components/
│   ├── list-table.tsx
│   ├── status-filter.tsx
│   ├── detail-header.tsx
│   ├── detail-lines.tsx
│   ├── detail-timeline.tsx
│   └── action-bar.tsx          # 提交/审核/作废/导出
├── hooks/
│   ├── use-list.ts
│   ├── use-detail.ts
│   ├── use-create.ts
│   ├── use-submit.ts
│   ├── use-approve.ts
│   └── use-cancel.ts
├── schemas/
│   └── create.ts
├── route.tsx                    # 导出 <Outlet> 路由定义
└── index.ts
```

### 2.2 列表页骨架

- 顶部：`PageHeader`，右侧 `+ 新建采购入库` 按钮
- 工具条：状态筛选（草稿 / 待审核 / 已审核 / 已作废）、关键字、时间范围（`from/to` ISO）、导出
- 表格列：单号 / 对手方 / 仓库 / 金额（含税） / 状态 / 创建人 / 创建时间 / 操作
- 空态 + 错误态 + 骨架
- 行点击跳详情
- 关键操作：作废（AlertDialog + 需权限）

### 2.3 详情页骨架

- `PageHeader`：标题 `采购入库单 · PI-20260420-007`、状态 pill、创建人、创建时间、备注
- 信息区：对手方、仓库、发生时间、金额明细（含税/不含税/总）
- 明细表：`DataTable`（商品 / 数量 / 单价 / 税率 / 小计 / 税额 / 总额）
- Timeline：创建 → 提交 → 审核 → 完成（每一步的人与时间）
- ActionBar：根据 `status` + 权限显示 `提交` / `审核通过` / `作废` / `导出`（Excel）
- 审计小条：最近 5 条操作日志（从 `/audit-logs?doc_type=PURCHASE_INBOUND` 筛选）

### 2.4 新建页骨架

基于 [10-forms-validation.md](./10-forms-validation.md) 的模板：

- 供应商 combobox（支持新建）
- 仓库 select（MVP 单仓自动选，禁用）
- 明细行编辑器
- 备注
- 保存草稿 / 保存并提交 两个主按钮

## 3. 采购入库 vs 销售出库 差异点

- 采购：`supplier_name`；审核通过后生成 `PAYABLE` 台账、`INBOUND_PURCHASE` 流水
- 销售：`customer_name`；审核通过前检查库存（库存不足直接弹"减量/换商品/取消"），生成 `RECEIVABLE` 台账、`OUTBOUND_SALE` 流水
- 退货：需要先选"源单"（父单据）；只能基于已审核单据发起退货；退货行与源单行按 `source_line_id` 关联

## 4. 盘点单

- 没有对象（供应商/客户），只有仓库
- 明细行：商品 + `count_qty`（实盘数）；后端计算差异并生成 `COUNT_CORRECTION` 流水
- UI 加"按仓库生成明细"（选 `warehouse` 后调用 `GET /inventory?warehouse_id=` 预填商品 + 当前 on-hand 作为灰字占位）

## 5. 调整单

- `reason` 必填（报损 / 报溢 / 其他）
- `qty_delta` 正负均可：正 = ADJUST_UP，负 = ADJUST_DOWN
- UI 加红绿色区分（正数绿色、负数红色），避免"以为是负数实际是正数"的误会

## 6. 导出

每类单据详情有 `导出 Excel` 按钮：

```ts
const exportMutation = useMutation({
  mutationFn: () => purchaseInboundApi.export(id),
  onSuccess: () => toast.success('已导出，文件已开始下载'),
})
```

全局约定：按钮 loading 直到 blob 解析并下载 anchor.click()；避免"没反应"的错觉。

## 7. 库存查询 `/inventory`

- 顶部：关键字搜索（商品名/SKU/条码）、导出按钮
- 表格列：仓库 / 商品 / 当前库存 / 阈值（用 `low_stock_threshold`，小于阈值高亮）/ 最近入库时间 / 最近出库时间
- 行点击：弹出抽屉 "近 30 天流水"（调 `/stock-movements?product_id=…&limit=100`）
- 空态："还没录入过商品 / 库存为空，先去录一张入库单试试"

## 8. 库存流水 `/inventory/movements`

- 筛选：`warehouse_id`、`sku_id`、`from`、`to`、`doc_no`、`movement_type`
- 表格列：时间 / 商品 / 仓库 / 类型（着色 chip：入库绿 / 出库红 / 调整橙 / 盘点蓝）/ 数量变化 / 关联单据（点击跳详情）/ 录入人
- 虚拟滚动：`@tanstack/react-virtual`；默认加载 200 条，滚到底部再加载
- 导出：`GET /stock-movements/export?limit=&product_id=`

## 9. 单据状态与颜色

```ts
export const statusToken = {
  DRAFT:      { label: '草稿',     color: 'text-foreground-muted bg-surface-muted' },
  SUBMITTED:  { label: '待审核',   color: 'text-info-500 bg-info-500/10' },
  APPROVED:   { label: '已审核',   color: 'text-success-500 bg-success-500/10' },
  COMPLETED:  { label: '已完成',   color: 'text-success-500 bg-success-500/10' },
  CANCELED:   { label: '已作废',   color: 'text-foreground-muted line-through' },
}
```

`StatusPill` 组件在所有列表/详情统一使用。

## 10. 操作权限映射

```ts
const perm = useAuthStore(s => s.permissionProfile)!

const canCreate  = perm.create_purchase_inbound
const canSubmit  = perm.submit_purchase_inbound
const canApprove = perm.review_purchase_inbound
const canCancel  = perm.cancel_purchase_inbound
const canEditPrice = perm.edit_purchase_price
```

按钮在权限不足时：`disabled` + Tooltip "这个操作需要管理员权限"。

## 11. 库存不足的处理

- 销售出库点"审核通过"前，前端先查一次 `getInventory(keyword)` 做粗校验（不权威，仅是预检）
- 真正以后端 `NEGATIVE_STOCK_NOT_ALLOWED` 错误为准；弹出 Dialog：

```
当前仓库「A 仓」的「可乐 330ml」还差 3 瓶，想怎么处理？

 ○ 减少到 21 瓶
 ○ 换成别的商品
 ○ 取消这次操作
```

选 1 → 自动调 `updateSalesOutbound`（若后端支持）或"取消再新建"流程；选 2 → 打开明细行编辑；选 3 → 关闭。

## 12. 可测性

- 列表表格 `data-testid="doc-list.<type>"`；行 `data-testid="doc-list.row.<no>"`
- 详情 ActionBar 按钮 `data-testid="doc-action.<intent>"`
- 导出按钮 `data-testid="doc-action.export"`
- 状态筛选 `data-testid="doc-filter.status"`

## 13. 与对话式录单对齐

- 对话成功 commit 后 `navigate('/documents/:type/:id')` → 进入详情；用户立刻能看到单据全貌。
- 详情页右上有 `📝 再录一张`（回 `/chat`）与 `🖨 导出 Excel` 的成对 CTA。
