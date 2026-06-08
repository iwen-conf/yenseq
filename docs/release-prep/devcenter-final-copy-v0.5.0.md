# CloudPSI 0.5.0 最终提交文案

本文件提供更短、更直接的开发者中心可粘贴文案，适合在提交审核时直接使用。

## 中文更新说明

```text
升级后台为 React + Tailwind/shadcn 管理工作台，统一覆盖总览、单据、库存、结算、主数据、控制台、成员与审计页面。

补齐采购、退货、销售、盘点、调整、库存流水、应收应付、收付款登记、主数据导入、成员治理和审计日志等基础进销存闭环。
```

## 英文更新说明

```text
Upgraded the backoffice to a unified React + Tailwind/shadcn admin workspace across dashboard, documents, inventory, settlement, master data, console, team, and audit pages.

Completed the core inventory workflow with purchases, returns, sales, stock movements, receivable/payable ledgers, settlement registration, master-data import, team management, and audit logs.
```

## 中文审核备注

```text
reviewer 建议重点查看：
1. 总览页的经营指标、趋势和预警
2. 单据中心的采购 / 销售 / 退货详情、导出和打印
3. 结算页的应收应付、右侧详情区和对账摘要
4. 主数据页的导入、模板下载和最近导入结果
5. 成员页的邀请、停用 / 启用、角色调整和密码重置
6. 审计页的创建、审核、作废和收付款记录

当前版本已通过前端构建、前端单测、浏览器 E2E 和截图采集验证。
```

## 英文审核备注

```text
Recommended reviewer path:
1. Dashboard metrics, trends, and alerts
2. Purchase, sales, and return document details with export and print actions
3. Settlement ledgers with the right-side detail panel and reconciliation summary
4. Master data import, templates, and latest import results
5. Team invite, role change, account enable/disable, and password reset
6. Audit logs for create, approve, cancel, and settlement actions

The current build has passed frontend build, frontend unit tests, browser E2E, and screenshot capture.
```

## 当前提交指纹

- 版本号：`0.5.0`
- 包文件：`cloudpsi.lpk`
- SHA-256：`847a93c250e2567d0e64c993fc4a802a1cf7b5810dd525efa67df978cea517d5`
- 截图范围：`00-login.png` 到 `11-audit.png`
