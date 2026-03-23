# Change Summary

## Impact

- review / cancel 权限已经与 create / submit 一样细化到单据类型级。
- 后端路由和 service 已统一按类型级常量授权。
- 前端控制台矩阵显示的生命周期权限完整度更高。

## Regression Surface

- 共享权限模型再次扩展 12 个类型级字段。
- 六类审核 / 作废路由与 service 常量切换。
- 控制台前端矩阵列名称同步更新。

## Remaining Follow-up

- 当前仍未细化到字段级或明细级权限。
- 若继续推进，可把价格编辑、折扣、税率、附件上传等字段级能力独立出去。
