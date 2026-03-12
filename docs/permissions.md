# 权限模型（RBAC）- cloudpsi

MVP 采用 RBAC（角色权限）模型，目标是：

- 能限制敏感操作（改价、作废、导出、权限管理）
- 审计明确：谁在何时做了什么
- 实现上可参考 `cloudmaze` 的 Casbin RBAC 风格（后续代码阶段对齐）

## 1. 角色（建议）

- `owner`：所有者（不可被普通管理员移除）
- `admin`：管理员（用户/权限/系统设置 + 全业务）
- `buyer`：采购（采购入库相关）
- `seller`：销售（销售出库相关）
- `warehouse_clerk`：仓库（盘点/调整/库存查询）
- `auditor`：审计只读（查看单据、库存、报表）

## 2. 权限点（Permission Scopes）

以“资源 + 动作”划分（示例）：

- `product:read|write`
- `warehouse:read|write`
- `supplier:read|write`
- `customer:read|write`
- `purchase_inbound:read|write|confirm|cancel`
- `sales_outbound:read|write|confirm|cancel`
- `stock_count:read|write|confirm`
- `stock_adjust:read|write|confirm`
- `inventory:read`
- `report:read|export`
- `member:read|write`
- `role:read|write`

> MVP 先不做“按仓库隔离”，权限只在组织维度生效；未来如需仓库隔离，可在策略里引入 `warehouse_id` 维度。

## 3. 授权矩阵（MVP 建议）

| 权限点 | owner | admin | buyer | seller | warehouse_clerk | auditor |
|-------|-------|-------|-------|--------|------------------|---------|
| 产品/客户/供应商 主数据读 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 产品/客户/供应商 主数据写 | ✅ | ✅ | ✅（可选） | ✅（可选） | ❌ | ❌ |
| 采购入库：创建/编辑草稿 | ✅ | ✅ | ✅ | ❌ | ✅（可选） | ❌ |
| 采购入库：确认落账 | ✅ | ✅ | ✅（可选） | ❌ | ✅（可选） | ❌ |
| 销售出库：创建/编辑草稿 | ✅ | ✅ | ❌ | ✅ | ✅（可选） | ❌ |
| 销售出库：确认落账 | ✅ | ✅ | ❌ | ✅（可选） | ✅（可选） | ❌ |
| 盘点/调整：创建与确认 | ✅ | ✅ | ❌ | ❌ | ✅ | ❌ |
| 库存查询/流水查询 | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| 报表导出 | ✅ | ✅ | ❌ | ❌ | ❌ | ✅（可选） |
| 成员/角色管理 | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |

> 注：哪些角色能“确认落账”取决于你的组织流程（是否需要审核）。MVP 可以先允许同一人确认，后续再加“双人复核”。
