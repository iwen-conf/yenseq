# Implementation Brief: v0.5-document-review-rbac

- generated_at: 2026-03-23T15:34:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户继续推进动态 RBAC 下沉，当前阶段把单据审核链路也纳入 service 级授权。
- notes:
  - 之前 service 级动态权限只覆盖了成员管理和结算写入。
  - 当前缺口是采购、销售、盘点、调整和退货的审核 / 作废动作仍主要依赖路由层。
  - 这轮目标是让 review_documents 在 service 层也真正拦截。
- scope_hint:
  - 后端：六类单据 usecase 的 `Approve / Cancel`、相关 controller 透传
  - 验证：usecase / controller / 全量 `make verify`
