# Change Summary

## Impact

- 新增系统设置持久化模型与 `/admin-console` 接口。
- 前端新增控制台页，支持角色权限矩阵和预警策略配置。
- Dashboard 预警会按控制台策略展示或隐藏。

## Regression Surface

- `TabKey` 和导航新增 `console`。
- `App` 的角色能力判断不再完全硬编码。
- Dashboard alerts 读取系统设置后会影响返回结果。

## Remaining Follow-up

- 当前矩阵主要作用于前端工作台能力收敛，后端路由层尚未做动态权限收敛。
- 若要做真正的细颗粒度 RBAC，需要把矩阵下沉到 middleware / usecase 层。
