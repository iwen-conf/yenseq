# Change Summary

## Impact

- 权限矩阵已扩展到录单和提交。
- 单据页与聊天提交都会跟随矩阵实时收敛。
- create / submit 路由和关键 service 已具备动态权限保护。

## Regression Surface

- 控制台权限结构新增两个布尔字段。
- 六类单据 create / submit 路由使用新的动态能力。
- `ChatPage`、`DocumentSection`、`DocumentDetail` 新增权限驱动的显示逻辑。

## Remaining Follow-up

- 当前还没有为聊天录单单独拆出更细粒度的意图级能力。
- 若继续推进，可把不同单据类型的录单能力进一步拆开，而不是统一 `create_documents`。
