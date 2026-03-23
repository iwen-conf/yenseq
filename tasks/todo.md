# cloudpsi upgrade plan

## Scope

- [x] 收口当前未完成的 `v0.2/v0.3` 后端改动，修复编译问题
- [x] 补齐最小结算闭环：应收 / 应付台账、收款 / 付款登记、对账摘要
- [x] 升级前端为可提审的后台信息架构：工作台、单据中心、库存流水、结算视图
- [x] 更新上架资料与版本描述，使本轮能力能被 reviewer 快速理解
- [x] 跑通构建 / 测试并记录结果
- [x] 补齐提审截图自动化缺口，生成登录页到审计页的完整素材集
- [x] 补齐结算对账单 Excel 导出，覆盖客户 / 供应商两类报表下载
- [x] 补齐总览页经营报表 Excel 导出，覆盖老板视角的下载交付
- [x] 补齐采购、销售、退货、盘点、调整的浏览器打印预览模板
- [x] 补齐库存汇总和库存流水 Excel 导出
- [x] 补齐采购、销售、退货、盘点、调整的 Excel 明细导出
- [x] 补齐主数据商品导入，支持 `.csv` / `.xlsx`
- [x] 补齐主数据供应商 / 客户导入，支持 `.csv` / `.xlsx`
- [x] 补齐成员账号启用 / 停用流程

## Notes

- 当前工作区已有未提交业务改动，实施过程中不能覆盖现有新增文件与逻辑。
- 本轮优先级是“结算审核说服力”和“后台完成度”，不是继续堆更多边缘功能。

## Review

- 后端验证：`GOCACHE=/tmp/cloudpsi-gocache GOTMPDIR=/tmp/cloudpsi-gotmp go test ./...` 通过
- 前端验证：`npm run build` 通过
- 打包验证：根目录 `sh build.sh` 通过
- 提审验证：`make release-prep` 于 2026-03-23 通过，包含 backend test、ui test、ui build、Playwright E2E、截图采集
- 提审截图：`docs/release-prep/generated/00-login.png` 到 `docs/release-prep/generated/11-audit.png` 已重新生成
- 导出验证：后端新增对账单 Excel 下载接口，前端结算页已接导出按钮，浏览器 E2E 已覆盖下载落盘
- 报表验证：总览页新增经营报表导出，浏览器 E2E 已覆盖 `.xlsx` 下载落盘
- 打印验证：单据详情页新增打印预览按钮，浏览器 E2E 已覆盖弹窗预览
- 库存验证：库存页新增两类 Excel 导出，浏览器 E2E 已覆盖下载落盘
- 单据验证：单据详情页新增 Excel 明细导出，浏览器 E2E 已覆盖下载落盘
- 导入验证：主数据页新增商品、供应商、客户导入，浏览器 E2E 已覆盖上传并刷新列表
- 成员验证：成员页新增启用 / 停用流程，浏览器 E2E 已覆盖停用后登录失败
- 额外修复：将 `ui/package.json` 中的 `vite` 约束降到 `^7.3.1`，解决 `build.sh` 里的 peer dependency 冲突
- 本轮新增：最小 RBAC 已落到路由层；收付款写接口已要求 `Idempotency-Key`；新增 auth / middleware / purchase / sales / settlement 自动化测试
- 本轮续做：成员与角色后台已落地；结算页已支持真实收款 / 付款录入；新增 useradmin 自动化测试
- 剩余风险：仍缺成员邀请流程；主数据导入模板下载还未落地；收付款录入暂未附带凭证附件
