# Execution Log

## 2026-03-23

- 审核 / 作废权限已从通用能力扩展到六类单据类型级。
- 旧的 review_documents / cancel_documents 会在读取时自动映射到类型级字段。
- 六类 review / cancel 路由与 service 已切换到类型级权限常量。
- 控制台矩阵列同步更新为类型级审核 / 作废列。
- `make verify` 全量通过。
