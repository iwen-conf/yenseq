# Implementation Brief: v0.4-release-prep-polish

- generated_at: 2026-03-23T11:20:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户连续要求“继续”，当前阶段目标是补齐 CloudPSI v0.4 提审材料和验证闭环。
- notes:
  - 仓库已经完成 v0.4-lite 的业务闭环、看板、结算、退货、审计和成员权限能力。
  - `make verify` 曾通过，`docs/release-prep/generated/` 已有 11 张业务截图。
  - 当前缺口是自动截图链路缺少登录页，与 `screenshots.md` 的“必拍页面”清单存在偏差。
- scope_hint:
  - 主要修改：`ui/e2e/capture.spec.ts`
  - 文档同步：`docs/release-prep/README.md`、`docs/release-prep/screenshots.md`、`tasks/todo.md`
  - 交付记录：`.arc/arc:build/v0.4-release-prep-polish/**`
