# Change Summary

## Impact

- 动态 RBAC 不再只停留在路由层。
- 成员管理和结算写入已具备 service 级防护。
- 中间件和 service 共用同一套授权函数。

## Regression Surface

- `useradmin` contract 的 `ListUsers` 签名增加 `actorRole`。
- `settlement.RegisterTxParams` 增加 `ActorRole`。
- 控制器需要把当前角色透传到 service。

## Remaining Follow-up

- 当前只覆盖关键 service，尚未把所有 usecase 全面收口。
- 若后续继续推进，可把采购、销售、盘点、调整写接口也做同样的 service 级防护。
