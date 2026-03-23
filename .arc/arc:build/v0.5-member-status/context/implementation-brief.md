# Implementation Brief: v0.5-member-status

- generated_at: 2026-03-23T21:05:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户连续要求“继续”，当前阶段继续补齐后台管理能力中的成员启用 / 停用流程。
- notes:
  - 当前成员页已支持查看成员和调整角色。
  - 中间件已经具备 `ACCOUNT_INACTIVE` 拦截能力，但没有管理入口和登录校验闭环。
  - 这轮目标是把停用流程从后端校验补到成员页操作与浏览器回归。
- scope_hint:
  - 后端：用户仓库、`usecase/useradmin`、`controllers/user_admin.go`、`controllers/auth.go`
  - 前端：`ui/src/api.ts`、`ui/src/App.tsx`、`ui/src/workspace/pages.tsx`
  - 验证：service 测试、auth 测试、页面测试、浏览器回归
