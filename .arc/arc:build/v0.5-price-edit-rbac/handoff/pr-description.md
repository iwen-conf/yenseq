# What

- 在动态 RBAC 中新增 `edit_purchase_price` 和 `edit_sales_price`。
- 给采购入库、销售出库建单增加默认价兜底和越权改价拦截。
- 同步前端控制台矩阵、采购 / 销售录单页输入态与提示文案。
- 新增后端、前端和 Playwright 回归用例。
- 修正 `Makefile` 的 Playwright 安装入口，改走仓库本地二进制。

# Why

- 当前 RBAC 已经细化到单据类型，但采购 / 销售录单仍然缺少字段级价格约束。
- 这轮补齐后，角色可以保留录单能力，同时把改价能力收敛到更小的权限面。
- 默认价兜底保证了无改价权限时仍可继续建单，避免录单链路被直接堵死。

# Testing done

- `cd backend && GOCACHE=/tmp/cloudpsi-gocache GOTMPDIR=/tmp/cloudpsi-gotmp go test ./internal/usecase/purchaseinbound ./internal/usecase/salesoutbound ./internal/usecase/shared`
- `cd ui && npm test -- src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/pages.test.tsx`
- `cd ui && npx playwright test e2e/smoke.spec.ts --grep "price editing"`
- `make verify`
