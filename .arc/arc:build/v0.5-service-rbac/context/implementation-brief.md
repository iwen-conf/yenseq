# Implementation Brief: v0.5-service-rbac

- generated_at: 2026-03-23T15:20:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户继续推进项目收尾，当前阶段把动态 RBAC 从路由层继续下沉到关键 service。
- notes:
  - 高价值路由已经接入动态权限中间件。
  - 当前缺口是关键 service 直调时仍可能绕过路由层授权。
  - 这轮优先覆盖成员管理和结算写入两类敏感动作。
- scope_hint:
  - 后端：`shared/admin_console.go`、`useradmin/service.go`、`settlement/service.go`
  - 验证：usecase 测试、完整 `make verify`
