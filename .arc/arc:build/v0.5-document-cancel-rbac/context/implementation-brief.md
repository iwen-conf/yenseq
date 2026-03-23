# Implementation Brief: v0.5-document-cancel-rbac

- generated_at: 2026-03-23T15:54:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户继续推进动态 RBAC，下一个收口点是把作废权限从审核权限里拆开。
- notes:
  - 控制台矩阵此前只有 `review_documents`，审核和作废仍然共用一条能力。
  - 当前目标是把 `cancel_documents` 独立出来，并让前后端都真正按它生效。
  - owner / admin 仍保留静态最小 guardrail。
- scope_hint:
  - 后端：`shared/admin_console.go`、文档 cancel route / service
  - 前端：控制台矩阵、单据详情按钮收敛、E2E 403 证据
