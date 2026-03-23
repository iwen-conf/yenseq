# Implementation Brief: v0.5-member-invite

- generated_at: 2026-03-23T22:00:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户连续要求“继续”，当前阶段继续补齐后台治理能力中的成员邀请流程。
- notes:
  - 成员页已经支持角色调整和账号启用 / 停用。
  - 当前缺口是管理员仍需依赖手工注册新账号。
  - 这轮目标是让 owner / admin 直接在成员页创建本地成员账号并设置临时密码。
- scope_hint:
  - 后端：`usecase/useradmin`、`controllers/user_admin.go`、用户路由
  - 前端：`ui/src/api.ts`、`ui/src/App.tsx`、`ui/src/workspace/pages.tsx`
  - 验证：service 测试、页面测试、浏览器邀请后登录回归
