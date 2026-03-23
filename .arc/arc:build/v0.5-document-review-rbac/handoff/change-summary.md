# Change Summary

## Impact

- 单据审核链路的 service 级动态权限现在已经闭环。
- 路由层和 service 层在 review_documents 上使用统一口径。
- 绕过路由直调文档审核接口时，也会收到 `FORBIDDEN`。

## Regression Surface

- 六类 usecase contract 的 `Approve / Cancel` 方法签名变更。
- 相关 controller 和测试调用点全部同步更新。

## Remaining Follow-up

- 当前 create / submit 链路还没继续下沉到 service。
- 若继续推进，可把 document create / submit 对应的业务权限也抽成矩阵能力。
