# 领域模型（Domain Model）- cloudpsi

本文档定义 MVP 阶段的核心实体、关系与“库存台账口径”。

## 1. 核心原则：库存以流水为准

- 任何“库存变化”都必须产生一条（或多条）`StockMovement`
- 当前库存（On-hand）是 `StockMovement` 的聚合结果（可做物化表/缓存，但来源仍是流水）
- 修改历史单据会影响历史流水，因此：
  - MVP 建议：**已完成单据不允许改明细**；若要更正，走“冲销/红字”或“调整单”

> MVP 采用“最简可用”策略：**单仓、禁止负库存、不做成本估值**（成本字段仅预留，暂不参与计算）。

## 2. 实体概览（MVP）

### 2.1 主数据

- `Organization`
- `User`
- `Member`（组织成员，含角色）
- `Warehouse`
- `Product`（SKU）
- `Supplier`
- `Customer`

### 2.2 单据（Documents）

单据通用字段：

- `id` / `no`（单号）
- `org_id`
- `status`：`DRAFT` / `CONFIRMED` / `COMPLETED` / `CANCELED`
- `created_by` / `created_at`
- `confirmed_by` / `confirmed_at`（可选）
- `remark`

单据类型（MVP）：

- `PurchaseInbound`（采购入库单）
- `SalesOutbound`（销售出库单）
- `StockCount`（盘点单）
- `StockAdjust`（调整单：报损/报溢）

明细行（Line）：

- `sku_id`
- `qty`
- `unit_price`（采购/销售用；盘点可为空）

### 2.3 库存流水

`StockMovement`（库存流水/库存移动）：

- `org_id`
- `warehouse_id`
- `sku_id`
- `movement_type`：
  - `INBOUND_PURCHASE`
  - `OUTBOUND_SALE`
  - `ADJUST_UP`
  - `ADJUST_DOWN`
  - `COUNT_CORRECTION`（盘点差异修正）
- `qty_delta`：正为入库，负为出库
- `unit_cost_cents`（预留，可选；MVP 不计算/不使用）
- `doc_type` / `doc_id` / `doc_no`
- `occurred_at`
- `created_by`

## 3. 关系图（简化）

```mermaid
erDiagram
  ORGANIZATION ||--o{ MEMBER : has
  USER ||--o{ MEMBER : joins
  ORGANIZATION ||--o{ WAREHOUSE : owns
  ORGANIZATION ||--o{ PRODUCT : owns
  ORGANIZATION ||--o{ SUPPLIER : owns
  ORGANIZATION ||--o{ CUSTOMER : owns

  ORGANIZATION ||--o{ PURCHASE_INBOUND : has
  PURCHASE_INBOUND ||--o{ PURCHASE_INBOUND_LINE : contains
  PURCHASE_INBOUND ||--o{ STOCK_MOVEMENT : generates

  ORGANIZATION ||--o{ SALES_OUTBOUND : has
  SALES_OUTBOUND ||--o{ SALES_OUTBOUND_LINE : contains
  SALES_OUTBOUND ||--o{ STOCK_MOVEMENT : generates

  ORGANIZATION ||--o{ STOCK_COUNT : has
  STOCK_COUNT ||--o{ STOCK_MOVEMENT : generates
```

## 4. 状态机（建议）

### 4.1 PurchaseInbound / SalesOutbound

- `DRAFT`：可编辑、可删除、不影响库存
- `CONFIRMED`：冻结关键字段（SKU/数量/仓库），准备落账
- `COMPLETED`：已生成流水，库存已变更（MVP 建议不允许编辑，只允许“冲销”）
- `CANCELED`：草稿作废或确认前作废，不生成流水

### 4.2 StockCount（盘点）

盘点的本质是把“实际数量”与“账面数量”对齐，差异形成 `COUNT_CORRECTION` 流水。

MVP 简化方案：

- 盘点单行项目记录 `count_qty`（实际数）
- 系统读取“账面库存 on-hand”
- `delta = count_qty - on_hand`
- 若 `delta != 0`，生成一条 `COUNT_CORRECTION` 流水

## 5. 库存口径（MVP）

### 5.1 On-hand（账面库存）

`on_hand(org, warehouse, sku) = sum(qty_delta)`（按发生时间累计到当前）

### 5.2 可用库存（可选）

若未来要支持“订单占用”，可引入 `reserved_qty`：

`available = on_hand - reserved`

MVP 先不引入占用逻辑，降低复杂度。

## 6. MVP 范围边界（先不做）

为保证第一阶段快速闭环，以下能力 MVP 不实现（但不阻碍未来扩展）：

- **成本估值**：不做加权/FIFO，不做库存估值、毛利（字段可预留）
- **单位换算**：不做 `uom` 与换算比（默认数量单位由商品定义/约定）
- **批次/效期**：不做 `lot_no` / `expired_at`
