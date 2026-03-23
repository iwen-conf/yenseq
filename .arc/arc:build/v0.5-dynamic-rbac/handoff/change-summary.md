# Change Summary

## Impact

- 控制台矩阵不再只影响前端展示，已开始影响后端高价值接口。
- 导出、审计、结算、成员管理、主数据写入和审核动作都接入了动态授权。
- 静态最小 RBAC 仍然保留，用作最后一道 guardrail。

## Regression Surface

- 路由注册函数签名加入 `db`，用于动态权限中间件读取配置。
- `middlewares/current_user.go` 新增控制台权限中间件。
- `shared/admin_console.go` 承担后端统一控制台权限逻辑。

## Remaining Follow-up

- 当前动态授权还主要停留在路由层，尚未下沉到 service / usecase。
- 文档导出与打印按钮在前端还有继续细分收敛空间。
