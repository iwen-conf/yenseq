# Implementation Brief: v0.5-dynamic-rbac

- generated_at: 2026-03-23T15:03:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户继续推进项目收尾，当前阶段把控制台矩阵继续下沉到后端动态 RBAC。
- notes:
  - 前端工作台已经读取控制台矩阵，但后端高价值路由还主要依赖静态角色列表。
  - 这轮目标是把控制台矩阵和静态最小 guardrail 组合成真正生效的后端中间件。
  - 优先覆盖导出、审计、结算、成员管理、主数据写入和审核动作。
- scope_hint:
  - 后端：`shared/admin_console.go`、`middlewares/current_user.go`、各路由注册文件
  - 验证：middleware / controller test、Playwright 动态 403 证据、`make verify`
