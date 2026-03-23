# Implementation Brief: v0.5-member-password-reset

- generated_at: 2026-03-23T22:40:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户连续要求“继续”，当前阶段继续补齐成员治理中的密码重置流程。
- notes:
  - 成员页已支持邀请成员和启用 / 停用。
  - 当前缺口是管理员仍缺少本地账号恢复入口。
  - 这轮目标是让 owner / admin 直接为成员重置密码。
- scope_hint:
  - 后端：`usecase/useradmin`、`controllers/user_admin.go`
  - 前端：`ui/src/api.ts`、`ui/src/App.tsx`、`ui/src/workspace/pages.tsx`
  - 验证：service 测试、页面测试、浏览器旧密码失效回归
