# Implementation Brief: v0.5-type-review-cancel-rbac

- generated_at: 2026-03-23T17:24:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户继续推进权限细化，当前阶段把审核 / 作废也细化到单据类型级。
- notes:
  - 录单 / 提交已经细化到六类单据。
  - 当前缺口是审核 / 作废还主要停留在通用能力。
  - 这轮目标是把 review/cancel 也拉齐到六类单据粒度。
- scope_hint:
  - 后端：共享权限模型、六类 review / cancel 路由和 service
  - 前端：控制台矩阵列展示与能力判断
  - 验证：局部回归和全量 `make verify`
