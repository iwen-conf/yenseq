# Implementation Plan

- task_name: v0.5-domain-rbac
- generated_at: 2026-03-23T16:49:00+08:00

## Goal

- 把录单和提交从通用能力细化成采购、销售、库存三组权限。
- 让控制台矩阵更接近真实企业级权限表。

## Scope

- 新增采购、销售、库存三组 create / submit 权限字段。
- create / submit 路由和关键 service 改读业务域权限。
- 前端控制台表头、文档页和聊天提交映射到业务域权限。

## Steps

1. 扩展共享权限模型与前端配置默认值。
2. create / submit 路由和 service 改读采购、销售、库存三组权限。
3. 前端录单按钮和聊天确认提交按业务域权限收敛。
4. 新增 domain-level E2E 证据并执行 `make verify`。

## Risks

- 如果旧配置升级没有缺省回填，新增字段会把既有角色能力意外关掉。
- 如果聊天提交没有按意图映射到业务域权限，会出现按钮和后端口径不一致。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除业务域分组字段，回到通用 `create_documents / submit_documents`。
- 文档回滚：从任务记录和 arc 交付物移除本轮描述。

## Verification Plan

- `cd backend && go test ./internal/usecase/shared ./internal/usecase/... ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/... ./internal/interfaces/rest/middlewares`
- `cd ui && npm test -- src/workspace/pages.test.tsx src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/hooks/useConversationWorkspace.test.tsx`
- `cd ui && npm run test:e2e -- -g "admin console can disable warehouse clerk document creation end to end|admin console can disable seller document submit end to end|admin console updates dashboard alert policies"`
- `make verify`
