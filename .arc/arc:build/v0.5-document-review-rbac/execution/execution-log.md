# Execution Log

## 2026-03-23

- 六类单据 `Approve / Cancel` 签名新增 `actorRole`。
- 六类单据 service 接入 `review_documents` 动态权限。
- 相关 controller 透传 `user_role` 并统一处理 `FORBIDDEN`。
- 新增采购审核 service 级 `FORBIDDEN` 用例。
- `make verify` 全量通过。
