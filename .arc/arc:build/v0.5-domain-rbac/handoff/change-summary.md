# Change Summary

## Impact

- 权限矩阵已经具备业务域分组能力。
- 采购、销售、库存三组录单 / 提交路径可以独立关闭。
- 聊天录单的确认提交会按当前意图映射到对应业务域权限。

## Regression Surface

- 共享权限模型和前端默认配置结构进一步扩展。
- `App` 的能力判断从通用 create/submit 变成业务域三组。
- create / submit 路由与 service 的权限常量发生切换。

## Remaining Follow-up

- 当前仍是业务域级粒度，尚未拆到采购入库和采购退货等单据类型级。
- 若继续推进，可把库存域再拆成盘点与调整两条独立权限。
