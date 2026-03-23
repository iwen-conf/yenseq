# Execution Report

- task_name: v0.5-dynamic-rbac
- generated_at: 2026-03-23T15:04:00+08:00
- result: pass

## Summary

- CloudPSI 的高价值后端路由现在会读取控制台矩阵。
- 授权方式升级为“静态最小角色 guardrail + 动态矩阵能力判断”。
- 关闭 auditor 导出权限后，前端会隐藏导出按钮，后端导出 API 也会返回 403。

## Verification

- `cd backend && go test ./internal/interfaces/rest/middlewares ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/...`
- `cd ui && npm run test:e2e -- -g "admin console can disable auditor report exports end to end"`
- `make verify`
