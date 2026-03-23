# Execution Log

## 2026-03-23

- 权限矩阵新增 `cancel_documents`，并处理旧配置缺省字段回填。
- 文档 cancel 路由和 service 改为单独读取 `cancel_documents`。
- 单据详情页在没有作废权限时隐藏作废按钮。
- 增加 admin 作废权限关闭后的浏览器 E2E 与 API 403 证据。
- `make verify` 全量通过。
