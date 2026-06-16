# CloudPSI 全角色联合手工测试报告

- 时间：2026-06-09
- 环境：本地后端 127.0.0.1:8115，本地 Web 127.0.0.1:3000，微信开发者工具 miniapp
- 数据库：/tmp/cloudpsi-manual-qa.db

## 测试记录

| 状态 | 范围 | 结果 | 证据 |
|---|---|---|---|
| 通过 | API 全角色业务联测 | owner/admin/buyer/seller/warehouse_clerk/auditor/store_manager/store_clerk/product_lead/supply_chain_lead 登录及核心业务链路通过；采购/销售/盘点/调整/库存/订货 workflow/dashboard 均联通 | 终端脚本输出：联测商品867173，PI-20260609-18EE，SO-20260609-1B9F，SC-20260609-02FD，SA-20260609-A9D2，OR-20260609-607C |
| 失败 | Web 后台商品新建 | 商品档案页点击“新建商品”后进入错误边界，提示 `Maximum update depth exceeded`，无法创建商品 | artifacts/manual-qa/screenshots/web-product-new-modal.png |
| 已修复 | Web 后台商品新建 | 修复 mutation reset 依赖循环后，点击“新建商品”可正常打开弹窗并创建 `UI联测商品988447`，无控制台错误 | artifacts/manual-qa/screenshots/web-product-new-fixed.png; artifacts/manual-qa/screenshots/web-product-created.png |
| 通过 | Web 后台关键导航 | 采购入库、销售出库、实时库存、我的待办、角色与权限、审计日志均可打开并展示联测数据，无控制台错误 | artifacts/manual-qa/screenshots/web-purchase-inbounds.png; artifacts/manual-qa/screenshots/web-sales-outbounds.png; artifacts/manual-qa/screenshots/web-inventory.png; artifacts/manual-qa/screenshots/web-admin-console.png; artifacts/manual-qa/screenshots/web-audit-logs.png |
| 通过 | Web 后台采购业务闭环 | UI 创建商品、创建采购草稿、提交审核、审核通过后库存增加到 3，全链路通过 | artifacts/manual-qa/screenshots/web-product-created.png; artifacts/manual-qa/screenshots/web-purchase-created-draft.png; artifacts/manual-qa/screenshots/web-purchase-submitted.png; artifacts/manual-qa/screenshots/web-purchase-approved.png; artifacts/manual-qa/screenshots/web-inventory-ui-product.png |
| 失败 | 小程序仓库员收货权限 | 小程序角色入口展示 `warehouse_clerk` 可使用“收货”，前端路由和 service 也允许进入，但后端默认权限矩阵未授予 `create_purchase_inbound` / `submit_purchase_inbound`，导致仓库员创建收货单被拒绝 | artifacts/manual-qa/miniapp-business-qa.log |
| 已修复 | 小程序仓库员收货权限 | 后端默认角色权限为 `warehouse_clerk` 补齐采购单据创建/提交和采购入库创建/提交权限，同时保留不能审核、不能取消、不能管理主数据/用户的限制 | backend/internal/usecase/shared/admin_console.go; backend/internal/usecase/shared/admin_console_test.go |
| 通过 | 小程序 API 全角色业务联测 | 10 个角色共 124 项断言通过；覆盖密码登录、`/me`、`/me/scope`、dashboard、通知、收货权限矩阵、仓库员收货提交与供应链负责人审核、库存刷新、盘点、调整、门店订货、资产列表、AI 快速校验、非法角色切换拒绝 | artifacts/manual-qa/miniapp-business-qa.mjs; artifacts/manual-qa/miniapp-business-qa.log |
| 通过 | 微信开发者工具可视检查 | miniapp 项目已在微信开发者工具打开，登录页结构、接口地址 `http://127.0.0.1:8115/api/v1`、账号登录/微信登录/保存接口地址入口可见；控制台未发现业务接口错误 | 微信开发者工具 Stable v2.01.2510290，可访问性快照 |
| 注意 | 微信开发者工具输入自动化限制 | Computer Use 对 DevTools 模拟器输入框的 `set_value`/键盘输入不稳定，且触发过工具层白屏遮挡；该现象未通过用户手动操作复现，未作为产品缺陷记录 | 本次操作记录 |
| 注意 | 微信开发者工具非业务告警 | 控制台存在基础库灰度和 Skyline/WebView 兼容提示；未阻断业务 API 联通 | 微信开发者工具 Console |

## 最终验证

| 状态 | 命令 | 结果 |
|---|---|---|
| 通过 | `go test ./...` | 后端全量测试通过 |
| 通过 | `go test ./internal/usecase/shared ./internal/usecase/purchaseinbound ./internal/interface/restful/middlewares` | 权限修复相关回归测试通过 |
| 通过 | `go test ./internal/usecase/shipment ./internal/interface/restful/controllers ./internal/infrastructure/gateways/persistence/postgres/repository` | 发运签收字段、REST 入参和 PostgreSQL 持久化相关包通过；覆盖签收附件去重、实收件数、差异说明和负数件数无副作用拒绝 |
| 通过 | `go test ./internal/usecase/freightnotification ./internal/interface/restful/controllers` | 通知服务和 REST 控制器通过；覆盖采购入库、库存盘点、库存调整、资产领用、资产维修、资产报废驳回通知 feed、未读数和小程序可直达的业务引用 |
| 通过 | `node artifacts/manual-qa/miniapp-business-qa.mjs` | 小程序全角色业务联测 124 项断言通过，最新收货单 `PI-20260609-2218`，订货单 `OR-20260609-2188` |
| 通过 | `CLOUDPSI_API_BASE_URL=http://127.0.0.1:8115/api/v1 node artifacts/manual-qa/miniapp-business-qa.mjs` | 小程序业务复验 128 项断言通过，最新收货单 `PI-20260610-5F02`，订货单 `OR-20260610-2856` |
| 通过 | `npm run verify`（miniapp） | 小程序结构验证 27 个页面、14 个服务通过；业务完成度合同验证 27 个关键业务页面和 7 个发布脚本约束通过，覆盖资产清单、资产流程列表、资产详情事件、领用归还、维修完成、资产 / AI 快录快捷入口、工作台订阅提醒入口、库存单据通知、资产流程通知、运费通知直达和移动运费台账读写闭环 |
| 通过 | `npm run build:mp-weixin`（miniapp） | 微信小程序构建通过，并自动验证 mp-weixin 产物 27 个页面和组件引用；仅有 Sass `@import` / legacy JS API 弃用告警 |
| 预期失败 | `npm run verify:release`（miniapp） | 发布校验已能拦截空 `mp-weixin.appid`，正式提审前需配置真实 AppID、HTTPS API 域名并开启 `urlCheck` |
| 通过 | `npm run verify`（miniapp） | 验证 17 个页面、22 个 json 文件、43 个 js import，组件发布产物通过 |
| 通过 | `npm run build:npm`（miniapp） | 微信开发者工具 CLI build-npm 成功，无 warnings |
| 通过 | `npm test`（ui） | 10 个测试文件、37 个测试通过 |
| 通过 | `npm run build`（ui） | TypeScript 与 Vite 生产构建通过 |

## 飞书同步状态

已按用户确认同步至飞书：https://my.feishu.cn/docx/Oqy7dbU6noCKMpxeoiqcrw3onug
