# Execution Log

## 2026-03-23

- 已创建 price edit RBAC 实施案例与计划。
- 后端共享权限模型新增 `edit_purchase_price` 与 `edit_sales_price`，并在旧配置缺字段时按默认矩阵回填。
- 采购入库与销售出库 `CreateDraft` 已接入默认价兜底和越权改价拦截。
- 前端控制台矩阵新增改价列，采购 / 销售录单页会在无权限时锁定单价输入并提示默认价策略。
- 新增后端 service 测试、前端页面测试和两条 Playwright 端到端证据。
- `Makefile` 中 Playwright 安装入口已切到仓库本地二进制，`make verify` 全量通过。
