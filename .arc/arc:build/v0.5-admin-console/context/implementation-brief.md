# Implementation Brief: v0.5-admin-console

- generated_at: 2026-03-23T14:47:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户继续推进项目收尾，当前阶段补齐 roadmap 里的高级管理控制台与权限矩阵。
- notes:
  - 现有系统已有最小 RBAC，但缺少配置密度更高的管理台。
  - 当前目标是把权限矩阵与预警策略做成可持久化配置，并让工作台与 Dashboard 实际读取这些配置。
  - 控制台只对 owner / admin 开放，后端最小 RBAC 继续作为静态 guardrail。
- scope_hint:
  - 后端：`SystemSetting`、`admin_console.go`、Dashboard 预警读取策略
  - 前端：新 tab、新 hook、新控制台页面、能力判断改读矩阵
  - 验证：Go controller test、Vitest、Playwright、`make verify`
