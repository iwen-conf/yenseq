# Implementation Brief: v0.5-create-submit-rbac-evidence

- generated_at: 2026-03-23T16:16:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户继续推进权限分离的可验证性，当前阶段补齐录单 / 提交权限的端到端证据。
- notes:
  - `create_documents / submit_documents` 已经落到前后端逻辑。
  - 当前需要把这两条能力变成可复现、可截图、可证明的真实权限用例。
  - 同时顺手把 `cancel_documents` 的分离证据也补齐在同一批次中。
- scope_hint:
  - 前端：新增三条 Playwright E2E
  - 文档：补任务清单和交付记录
