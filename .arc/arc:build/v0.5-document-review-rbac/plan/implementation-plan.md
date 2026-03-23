# Implementation Plan

- task_name: v0.5-document-review-rbac
- generated_at: 2026-03-23T15:34:00+08:00

## Goal

- 让单据审核和作废动作在 service 层也受到动态 RBAC 约束。
- 避免通过内部调用绕过 review_documents 矩阵。

## Scope

- 采购、采购退货、销售、销售退货、盘点、调整的 `Approve / Cancel` 接入 service 级动态权限。
- 控制器透传 `user_role`。
- 补 usecase 测试和全量验证。

## Steps

1. 扩展六类 usecase contract 的 `Approve / Cancel` 签名。
2. 在 service 中接入 `review_documents` 动态权限。
3. 控制器透传角色并统一处理 `FORBIDDEN`。
4. 补测试并执行 `make verify`。

## Risks

- 如果 controller 和 service 的参数签名不同步，很容易造成编译或行为不一致。
- 如果只做 approve 不做 cancel，审核链路仍然不完整。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除单据审核链路的 service 级动态授权。
- 文档回滚：从任务记录和 arc 交付物移除本轮描述。

## Verification Plan

- `cd backend && go test ./internal/usecase/purchaseinbound ./internal/usecase/useradmin ./internal/usecase/settlement ./internal/interfaces/rest/middlewares ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/...`
- `make verify`
