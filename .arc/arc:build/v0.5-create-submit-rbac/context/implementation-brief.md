# Implementation Brief: v0.5-create-submit-rbac

- generated_at: 2026-03-23T16:10:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户继续推进权限分离，当前阶段补齐录单与提交的矩阵能力。
- notes:
  - 当前系统已完成审核、作废、导出、结算和成员管理的动态权限。
  - 当前缺口是录单和提交仍未形成独立矩阵能力。
  - 这轮目标是把 `create_documents / submit_documents` 补齐到前后端闭环。
- scope_hint:
  - 后端：共享权限模型、create / submit 路由与关键 service、聊天提交上下文透传
  - 前端：控制台矩阵、录单按钮、提交按钮、聊天确认提交
  - 验证：局部回归、全量 `make verify`
