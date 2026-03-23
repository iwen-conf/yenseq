# Delivery Validation

- status: pass
- verified_at: 2026-03-23T17:56:00+08:00

## Checks

- 共享权限模型已包含采购 / 销售改价字段。
- 采购 / 销售建单已在无权限时回落到默认价，并对非默认价返回 `FORBIDDEN`。
- 控制台矩阵与录单页前端交互已同步。
- 局部回归和 `make verify` 已通过。
