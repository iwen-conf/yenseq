# Change Summary

## Impact

- `cancel_documents` 已成为独立矩阵能力。
- 文档审核和文档作废现在是两条独立授权路径。
- 前端和后端对作废权限的生效口径保持一致。

## Regression Surface

- 控制台权限矩阵与默认配置结构发生扩展。
- 六类文档 cancel 路由和 service 的能力校验已切换到新权限。
- 单据详情 UI 增加 `canCancel` 控制。

## Remaining Follow-up

- 当前 `create / submit` 还没有独立矩阵能力。
- 如果继续推进，可把录单和提交也做成独立能力列。
