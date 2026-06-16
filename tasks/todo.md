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
- [x] 补齐主数据导入模板下载
- [x] 补齐主数据导入结果明细报告
- [x] 补齐成员邀请流程，支持创建本地成员账号
- [x] 补齐成员账号启用 / 停用流程
- [x] 补齐成员治理动作审计日志
- [x] 补齐成员密码重置流程
- [x] 补齐收付款凭证附件录入与展示
- [x] 补齐失败行修复后二次导入助手
- [x] 补齐收付款凭证真实文件上传与受控访问
- [x] 补齐本地凭证目录清理与容量治理
- [x] 补齐高级管理控制台与权限矩阵
- [x] 补齐后端动态 RBAC 下沉
- [x] 补齐 service 级动态权限校验
- [x] 补齐单据审核链路的 service 级动态权限
- [x] 补齐单据作废权限分离
- [x] 补齐录单 / 提交权限分离
- [x] 补齐录单 / 提交权限的端到端证据
- [x] 补齐按业务域分组的权限矩阵
- [x] 补齐按单据类型细化的权限矩阵
- [x] 补齐单据类型级审核 / 作废权限
- [x] 补齐采购 / 销售改价权限与默认价兜底
- [x] 补齐问答录单的改价权限体验

## Notes

- 当前工作区已有未提交业务改动，实施过程中不能覆盖现有新增文件与逻辑。
- 本轮优先级是“结算审核说服力”和“后台完成度”，不是继续堆更多边缘功能。

## Responsive Sync

- [x] 新增浏览器内数据变更广播层，覆盖同源多标签页联动
- [x] 收口单据、主数据、结算、控制台、成员操作后的广播与静默重拉
- [x] 补齐前端回归测试并完成构建验证

## Remote Sync

- [x] 新增后端实时事件 hub 与 SSE 路由
- [x] 接入前端远端流订阅与重连
- [x] 补齐后端与浏览器回归验证
- [x] 消除同浏览器本地广播与服务端回声的重复重拉
- [x] 补齐 liveSync 前端单测
- [x] 将后端 liveSync 事件层抽成 `Bus` 接口，给共享总线实现预留装配点
- [x] 收口为纯内存 liveSync bus，移除 Redis 路径与依赖
- [x] 记录约束，避免后续再次引入 Redis
- [x] 收口右侧详情区选中单据刷新链路，确保按钮状态跟随列表状态即时更新
- [x] 补齐销售页与采购退货页右侧按钮跨会话自动更新回归
- [x] 补齐盘点页与调整页右侧按钮跨会话自动更新回归
- [x] 补齐结算页与成员页跨会话自动更新回归
- [x] 补齐总览预警区与审计页跨会话自动更新回归
- [x] 删除 `ui/` 中的旧前端入口、页面、hooks 和依赖，切换到当前 React 入口
- [x] 继续把剩余工作区页面从占位态迁进 React + Zustand
- [x] 拆分前端工作区页面模块
- [x] 补齐当前 React 页面的功能、文案和按钮行为，跑通完整 Playwright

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
- 模板验证：主数据页新增商品导入模板下载，浏览器 E2E 已覆盖 `.xlsx` 下载
- 报告验证：主数据页新增导入结果面板和失败行导出，浏览器 E2E 已覆盖逐行反馈展示
- 邀请验证：成员页新增邀请成员表单，浏览器 E2E 已覆盖创建后登录成功
- 成员验证：成员页新增启用 / 停用流程，浏览器 E2E 已覆盖停用后登录失败
- 审计验证：成员创建、角色变更和停用动作已进入 audit log
- 密码验证：成员页新增密码重置，浏览器 E2E 已覆盖旧密码失效和新密码登录成功
- 结算验证：收款 / 付款登记已支持多条凭证附件录入，后端事务、审计摘要、前端展示和浏览器 E2E 已覆盖
- 导入助手验证：失败模板现在自带修复元信息，前端可识别二次导入并展示修复轮次；浏览器 E2E 已覆盖下载失败模板、修复后重新导入和结果面板联动
- 上传验证：结算页已支持上传 PDF / 图片凭证，后端本地落盘并通过受控接口返回；前端已接上传、打开和提交联动，浏览器 E2E 已覆盖收款与付款两条真实上传路径
- 治理验证：上传前会先清理超过宽限期的孤儿凭证文件，并检查目录总容量；controller 测试已覆盖清理生效和容量超限拒绝
- 控制台验证：新增高级管理控制台、权限矩阵和预警策略；Dashboard 预警已按策略生效，浏览器 E2E 已覆盖保存策略后逾期 / 待审核提醒变化
- 动态授权验证：后端路由已接控制台矩阵中间件，覆盖导出、审计、结算、成员管理、主数据写入与审核动作；浏览器 E2E 已覆盖关闭 auditor 导出权限后前端按钮消失且导出 API 返回 403
- service 验证：成员管理、结算写入和单据审核链路在直调 service 时也会校验控制台矩阵，后端用例已覆盖绕过路由后的 FORBIDDEN
- 作废验证：控制台矩阵新增 `cancel_documents`，前端单据详情会按权限隐藏作废按钮；浏览器 E2E 已覆盖关闭 admin 作废权限后按钮消失且取消 API 返回 403
- 录单验证：控制台矩阵新增 `create_documents / submit_documents`，后端 create / submit 路由和 service 已接入动态权限；前端录单按钮、提交审核按钮和问答录单确认提交都会按权限收敛
- 分组验证：浏览器 E2E 已新增 warehouse clerk 录单被禁、seller 提交被禁、admin 作废被禁三条真实权限分离证据
- 域级验证：录单 / 提交权限已从通用能力进一步细化为采购、销售、库存三组，控制台矩阵、前端按钮和后端动态权限均已按业务域生效
- 类型级验证：录单 / 提交权限已从业务域进一步细化到采购入库、采购退货、销售出库、销售退货、盘点、调整六类单据；旧业务域配置会自动映射到新类型字段
- 审核作废验证：审核 / 作废权限也已细化到六类单据，后端 review/cancel 路由与 service 已切到类型级常量，前端控制台矩阵同步展示对应列
- 改价验证：控制台矩阵新增 `edit_purchase_price / edit_sales_price`；买手和销售在无改价权限时，采购 / 销售录单页会锁定单价输入，后端会按商品默认价兜底并拒绝越权改价
- 问答验证：`SendMessage` 现在也会带角色上下文；买手和销售在问答录单里输入自定义单价时，草稿会即时回写到商品默认价，提交后不会再出现成功后追加一条审计权限报错
- 本轮改价回归：`go test ./internal/usecase/purchaseinbound ./internal/usecase/salesoutbound ./internal/usecase/shared`、`npm test -- src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/pages.test.tsx`、`npx playwright test e2e/smoke.spec.ts --grep "price editing"` 均通过
- 本轮问答回归：`go test ./internal/usecase/conversation`、`npx playwright test e2e/smoke.spec.ts --grep "chat price"` 均通过
- 本轮复验：`make verify` 于 2026-03-23 再次通过，包含 backend test、ui test、ui build、Playwright E2E
- 验证链路修正：`Makefile` 中 Playwright 安装改为走 `ui/node_modules/.bin/playwright`，避免临时 `npx` 解析触发原生依赖绑定异常
- 额外修复：将 `ui/package.json` 中的 `vite` 约束降到 `^7.3.1`，解决 `build.sh` 里的 peer dependency 冲突
- 本轮新增：最小 RBAC 已落到路由层；收付款写接口已要求 `Idempotency-Key`；新增 auth / middleware / purchase / sales / settlement 自动化测试
- 本轮续做：成员与角色后台已落地；结算页已支持真实收款 / 付款录入；新增 useradmin 自动化测试
- 响应式联动验证：前端新增 `liveSync` 广播层；单据、主数据、结算、控制台、成员操作成功后会向同源其他标签页广播变更范围，订阅端静默重拉对应数据块
- 本轮前端回归：`cd ui && npm test -- src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/hooks/useDocumentsWorkspace.test.tsx src/workspace/hooks/useMasterDataWorkspace.test.tsx src/workspace/hooks/useSettlementWorkspace.test.tsx` 通过；`cd ui && npm run build` 通过
- 远端联动验证：后端新增 `/api/v1/sync/events` SSE 流与内存 hub，成功写接口会广播范围化事件；前端 `liveSync` 已接服务端流、断线重连和现有本地广播整合
- 本轮后端回归：`cd backend && go test ./...` 通过
- 本轮跨会话回归：`cd ui && npm run test:e2e -- --grep "dashboard updates without refresh after another session approves purchase"` 通过
- 去重验证：`cd ui && npm test -- src/workspace/liveSync.test.ts` 通过，覆盖远端事件接收和“本地广播后忽略服务端回声”两条路径
- 事件层抽象：后端 `livesync` 已新增 `Bus` 接口，控制器与装配层依赖接口，当前只保留内存 hub 实现
- 约束修正：按用户要求移除了 Redis Pub/Sub bus、相关依赖与配置说明，实时链路固定为内存 + SSE
- 右侧按钮验证：采购页右侧详情按钮现在直接依赖选中列表摘要状态；`cd ui && npm run test:e2e -- --grep "purchase detail action buttons update without refresh after another session approves document"` 通过
- 扩展回归：`cd ui && npm run test:e2e -- --grep "sales detail action buttons update without refresh after another session approves document|purchase return detail action buttons update without refresh after another session approves document"` 通过
- 库存单据回归：`cd ui && npm run test:e2e -- --grep "count detail action buttons update without refresh after another session approves document|adjust detail action buttons update without refresh after another session approves document"` 通过
- 管理页回归：`cd ui && npm run test:e2e -- --grep "settlement right panel updates without refresh after another session registers payment|team member status updates without refresh after another session disables account"` 通过
- 观察区回归：`cd ui && npm run test:e2e -- --grep "dashboard alert panel updates without refresh after another session creates pending purchase|audit page updates without refresh after another session approves purchase"` 通过
- 迁移状态：`ui/index.html` 已切到当前 `src/main.tsx`；`ui/` 内已无旧框架依赖与源码引用；当前 React + Zustand 已接管登录、问答录单、采购、采购退货、销售、销售退货、盘点、调整、库存、主数据、结算、控制台、成员、记录和总览全部标签页
- 前端构建与测试：`cd ui && npm run build` 通过；`cd ui && npm test` 通过
- React 关键链路回归：`cd ui && npm run test:e2e -- --grep "purchase detail action buttons update without refresh after another session approves document|dashboard alert panel updates without refresh after another session creates pending purchase|settlement right panel updates without refresh after another session registers payment|team member status updates without refresh after another session disables account"` 通过
- 结构收口：前端页面组件已拆分为 dashboard、documents、operations、admin 等业务模块
- Store 收口：前端状态已按 shell、documents、workspace 等领域拆分，构建、单测和 E2E 于 2026-03-25 均通过
- 多 Store 收口：当前前端已落成 `useShellStore`、`useDocumentsStore`、`useWorkspaceStore` 三个真实 Zustand store，并统一暴露给页面；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 再次通过
- 告警收口：多 store 之间已改成静态 store 引用，`vite build` 不再出现 `dynamic import will not move module into another chunk` 警告；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 再次通过
- Selector 收口：状态选择器已承接反馈聚合、权限派生和 action 绑定；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 再次通过
- Action 收口：页面级 busy、错误兜底和成功广播模板已统一；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 再次通过
- Documents 收口：单据选中加载、列表刷新、行编辑和 `submit/approve/cancel` 生命周期已改成 helper + 配置表驱动；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 再次通过
- Workspace 收口：供应商/客户保存、导入和成员治理动作已改成 helper + 配置表驱动，主数据广播域也已收敛成共享常量；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 再次通过
- 构建升级：`ui/package.json` 已升级到 `vite@^8.0.2` 和 `@tailwindcss/vite@^4.2.2`，`npm ls vite @tailwindcss/vite vitest`、`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 通过
- shadcn/ui 收口：工作区壳层、登录区、Dashboard、Master Data、Console、Settlement、Team、Audit 已切到 shadcn/ui 管理风格；全局通知反馈已接入；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 通过
- 首包优化：页面组件已改成异步装配，`dashboard`、`operations`、`admin`、`documents` 已切出独立 chunk，构建产物不再出现 500 kB 以上 JS chunk 警告；`cd ui && npm run build` 于 2026-03-25 通过
- 样式优化：`shadcn/ui` 已从全量 `index.css` 改成按组件样式导入；当前构建产物中主样式块约 `84.09 kB`，Dashboard 独立样式块约 `29.65 kB`；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 再次通过
- 单据页收口：单据页已切到 shadcn/ui 卡片、输入和按钮体系，采购、销售、问答录单、退货、盘点、调整页已与后台壳层统一；当前构建中 `documents` chunk 约 `43.14 kB`；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 再次通过
- 控件收口：`TeamPage` 与 `MasterDataPage` 的角色 / 状态选择器已切到当前 UI 组件体系，`ConsolePage` 仍保留原生 checkbox 以兼容现有权限矩阵交互；针对性回归 `product import uploads csv and refreshes master data list|supplier import uploads csv and refreshes supplier list|owner can invite member and invited account can log in|audit log shows member invite and status changes|admin console updates dashboard alert policies` 于 2026-03-25 通过
- 状态体系收口：单据页状态标签已统一走 `badgeColor`，库存流水类型已改成人类可读文案；针对性回归 `dashboard shows latest seeded business activity|purchase detail action buttons update without refresh after another session approves document|sales detail action buttons update without refresh after another session approves document|purchase return detail action buttons update without refresh after another session approves document|count detail action buttons update without refresh after another session approves document|adjust detail action buttons update without refresh after another session approves document` 于 2026-03-25 通过
- 截图一致性收口：Dashboard、单据详情区和库存流水区的状态表达已统一到后台视觉系统，列表状态标签和详情标签表现一致；`cd ui && npm run build`、针对性回归 `inventory exports download workbook files|dashboard shows latest seeded business activity|purchase detail action buttons update without refresh after another session approves document|sales detail action buttons update without refresh after another session approves document|purchase return detail action buttons update without refresh after another session approves document|count detail action buttons update without refresh after another session approves document|adjust detail action buttons update without refresh after another session approves document` 于 2026-03-25 通过
- 页头抛光：后台壳层已按标签补齐说明文案和信息 chips，避免截图与业务页头割裂；截图回归 `capture reviewer screenshots` 于 2026-03-25 通过
- 登录页与壳层抛光：登录 Hero 已补齐覆盖范围与提审展示说明，侧栏底部也增加当前工作区说明块；截图回归 `capture reviewer screenshots|dashboard shows latest seeded business activity` 于 2026-03-25 通过
- 视觉总回归：当前 `React + Tailwind/shadcn` 后台壳层、单据页、结算、控制台、成员和审计页已统一通过 `cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 验证，完整 Playwright `41 passed`
- 管理页密度抛光：结算、成员、审计页已补齐概览卡和统一空状态节奏，截图相关回归 `capture reviewer screenshots|owner can invite member and invited account can log in|audit log shows member invite and status changes|register payable payment for supplier ledger` 于 2026-03-25 通过
- 概览卡抛光：工作台与管理页顶部概览卡已补齐色带层次和重点强调，结算、成员、审计页的首屏重心更适合截图；`cd ui && npm run build`、截图相关回归 `capture reviewer screenshots|register payable payment for supplier ledger|owner can invite member and invited account can log in|audit log shows member invite and status changes` 于 2026-03-25 通过
- 结算首屏收口：进入结算页时会默认选中首条可用账款，右侧详情区首屏不再空白；截图与联动回归 `capture reviewer screenshots|register payable payment for supplier ledger|settlement right panel updates without refresh after another session registers payment` 于 2026-03-25 通过
- 截图重生成：`cd ui && npm run capture:screenshots` 于 2026-03-25 08:59 通过，`docs/release-prep/generated/00-login.png` 到 `docs/release-prep/generated/11-audit.png` 已刷新为当前 React + Tailwind/shadcn 后台样式
- 提审包刷新：`make build` 于 2026-03-25 09:04 通过，已重新生成当前 `0.5.0` 本地提审包 `cloudpsi.lpk`，SHA-256 为 `847a93c250e2567d0e64c993fc4a802a1cf7b5810dd525efa67df978cea517d5`
- 提审文案收口：`docs/release-prep/devcenter-final-copy-v0.5.0.md` 已补齐开发者中心可直接粘贴的中英文更新说明与审核备注，`docs/release-prep/README.md` 已同步入口
- 本轮选择器收口验证：`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e -- --grep "owner can invite member and invited account can log in|audit log shows member invite and status changes"`、`cd ui && npm run test:e2e -- --grep "product import uploads csv and refreshes master data list"` 于 2026-03-25 通过
- 本轮控制台抛光：`ConsolePage` 已补齐角色档位、权限列数、生效预警和最近配置概览卡，并增强预警策略说明与配置快照；旧栈文案已清理；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e -- --grep "admin console updates dashboard alert policies|admin console can disable auditor report exports end to end"` 于 2026-03-25 通过
- 本轮主数据抛光：`MasterDataPage` 已补齐商品 / 供应商 / 客户的状态标签展示，供应商和客户表单已补上状态选择与更完整的联系信息展示，清空表单动作改为复用 `emptyProductForm()` / `emptyPartyForm()`；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e -- --grep "product import uploads csv and refreshes master data list|supplier import uploads csv and refreshes supplier list"` 于 2026-03-25 通过
- 本轮结算抛光：`SettlementPage` 已将账款状态从原始值收口为中文标签，并补齐右侧账款方向、流水条数、待提交凭证计数和上传说明区；`ui/src/workspace/helpers.ts` 已新增结算状态标签与色彩映射；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e -- --grep "create sales outbound and register receipt|register payable payment for supplier ledger|settlement right panel updates without refresh after another session registers payment"` 于 2026-03-25 通过
- 本轮总览与库存抛光：`DashboardPage` 已补齐热销商品和最近单据信息块，`InventoryPage` 已补齐库存焦点和最新流水摘要卡，均复用现有 `dashboardOverview`、`inventory` 和 `movements` 数据；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e -- --grep "inventory exports download workbook files|dashboard shows latest seeded business activity|dashboard updates without refresh after another session approves purchase|dashboard alert panel updates without refresh after another session creates pending purchase"` 于 2026-03-25 通过
- 本轮单据与问答抛光：`PurchasePage`、`SalesPage` 和 `ChatPage` 已补齐首屏摘要卡与常用指令提示，提升采购、销售和问答截图的首屏层次，同时保持原有按钮文案和右侧详情交互不变；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e -- --grep "chat can create master data and query stock/documents|purchase detail action buttons update without refresh after another session approves document|sales detail action buttons update without refresh after another session approves document|register, create purchase via chat, approve, and view payable ledger"` 于 2026-03-25 通过
- 本轮主题收口：`ui/src/index.css` 已把残留的 `slate/white` 工具类统一映射到当前蓝青主题面板，`ui/src/workspace/helpers.ts` 中默认状态标签也已从白灰系改成主题蓝；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run capture:screenshots` 于 2026-03-25 通过
- 本轮设计回归：已按既有蓝青后台设计抽出 `cp-surface-card`、`cp-surface-card--deep`、`cp-pill-muted`、`cp-form-label`、`cp-chat-bubble` 等主题类，并把 `admin`、`dashboard`、`documents`、`operations` 四组页面里的残留黑白 utility 批量替换为主题类；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run capture:screenshots` 于 2026-03-25 通过
- 本轮退货入口修复：采购和销售详情页中的“生成采购退货单 / 生成销售退货单”已从占位按钮接到真实跳转动作，会直接切到对应退货页并按原单预填退货明细；`tasks/lessons.md` 已补充“按钮可见但点击无效”防回归规则；`cd ui && npm run build`、`cd ui && npm run test:e2e -- --grep "completed purchase can open purchase return draft from detail action button|completed sales can open sales return draft from detail action button|purchase detail action buttons update without refresh after another session approves document|sales detail action buttons update without refresh after another session approves document|create purchase return and view supplier receivable ledger|create sales return and view payable ledger"` 于 2026-03-25 通过
- 本轮收口：React 主数据页已补齐“修复导入助手”区块、修复轮次、来源文件、上一轮失败数和逐行结果文案；结算台账用例断言已收窄到账款卡片范围，避免同页汇总文案造成严格匹配冲突
- 完整回归：`cd ui && npm run test:e2e` 于 2026-03-25 通过，`41 passed`
- 剩余风险：动态 RBAC 已细化到单据类型级，但尚未下沉到字段级、明细级或更细的操作域；凭证文件仍落在本地磁盘，尚未接对象存储、多副本备份和跨实例共享

## 2026-04-20 React 19 架构重写 - M0 脚手架

- [x] 初始化 React 19 + Vite 8 + Tailwind v4 基础环境
- [x] 初始化 shadcn/ui 组件库与基础 UI 控件
- [x] 搭建 App Shell、Sidebar 与多层级布局体系
- [x] 实现 API Client、RBAC 权限管理与多语言 (zh-CN) 支持
- [x] 实现本地登录、注册与 OIDC 认证回调全链路
- [x] 搭建全局路由与 Provider 注入体系
- [x] 完成 M0 脚手架验证，首屏占位跑通
- 验证：`cd ui && npm run typecheck` 通过
- 验证：`cd ui && npm run build` 通过 (dist/web 约 60KB gzipped)

## 2026-04-20 登录态收口

- [x] 定位统一登录回调后仍停留在 auth 壳层、刷新后才进入工作台的根因
- [x] 收口本地登录、OIDC 回调、刷新令牌恢复三条登录完成路径
- [x] 补充前端回归并记录验证结果
- 验证：`cd ui && npm test -- src/features/auth` 通过
- 验证：`cd ui && npm test` 通过，`5 passed / 17 passed`
- 验证：`cd ui && npm run build` 通过

## 2026-04-20 登录页文案收口

- [x] 定位登录页混用英文栏目词与内部开发说明的问题来源
- [x] 将登录页头部、Hero 描述和信息卡改成面向业务用户的中文文案
- [x] 运行前端构建验证本轮改动
- 验证：`cd ui && npm run build` 于 2026-04-20 通过
- 验证：`cd ui && npm run capture:screenshots` 于 2026-04-20 通过，`docs/release-prep/generated/00-login.png` 已刷新为当前文案

## 2026-06-08 小程序订货草稿续做

- [x] 将小程序订货草稿从单行商品扩展为多商品明细，支持添加、删除、数量/金额汇总和提交前确认
- [x] 补齐订货草稿本地续填，保留门店、整单备注和已添加明细，提交成功后自动清理
- [x] 接通订货草稿商品扫码入口，统一扫码页可直接带条码进入订货草稿
- [x] 扩展小程序结构校验，检查页面文件、组件路径和本地模块引用
- 验证：`cd miniapp && npm run verify` 于 2026-06-08 通过
- 验证：`cd miniapp && find miniprogram scripts -name '*.js' -print0 | xargs -0 -n1 node --check` 于 2026-06-08 通过
- 剩余缺口：移动附件上传、订阅消息、收货/报损/盘点完整小程序页面仍未实现

## 2026-06-08 小程序角色切换收口

- [x] 后端支持请求级 active role：读取 `X-CloudPSI-Role`，校验基础角色 / membership 可用角色后覆盖当前请求角色
- [x] `/me/scope` 返回 `available_roles`，并按 active role 过滤门店、组织与仓库作用域
- [x] 小程序登录后多身份账号进入角色选择页，首页可切换身份，tabBar 和快捷入口按 active role 渲染
- [x] 小程序请求层统一附带 `X-CloudPSI-Role`，切换后重新拉取 `/me/scope` 保证本地作用域同步
- 验证：`cd backend && go test ./internal/...` 于 2026-06-08 通过
- 验证：`cd miniapp && npm run verify` 于 2026-06-08 通过
- 验证：`cd miniapp && find miniprogram scripts -name '*.js' -print0 | xargs -0 -n1 node --check` 于 2026-06-08 通过
- 剩余缺口：移动附件上传、订阅消息、收货/报损/盘点完整小程序页面仍未实现

## 2026-06-09 小程序移动库存单据收口

- [x] 新增库存单据服务，接通 `purchase-inbounds`、`stock-counts`、`stock-adjusts` 的创建草稿与提交审核接口
- [x] 补齐移动收货页，支持扫码 / 搜索商品、多商品明细、供应商录入、本地草稿续填、保存草稿和提交审核
- [x] 补齐移动盘点页，支持扫码 / 搜索商品、实盘数量录入、本地草稿续填、保存草稿和提交审核
- [x] 补齐报损 / 库存调整页，支持报损、增加、减少三类移动调整，按后端标准库存调整单送审
- [x] 库存首页新增移动库存操作入口与最近收货 / 盘点 / 调整单据摘要，扫码页可带码进入订货、收货、盘点和报损
- 验证：`cd miniapp && npm run verify` 于 2026-06-09 通过
- 验证：`cd miniapp && find miniprogram scripts -name '*.js' -print0 | xargs -0 -n1 node --check` 于 2026-06-09 通过
- 剩余缺口：微信订阅消息、资产与 AI 快录分包仍未实现

## 2026-06-09 小程序移动附件上传

- [x] 复用 `/api/v1/settlements/attachments`，小程序附件上传自动携带登录 token 与 `X-CloudPSI-Role`
- [x] 后端上传路由放宽到结算管理、采购入库创建、盘点创建、库存调整创建任一权限可用，仍保留下载受控访问
- [x] 移动收货、移动盘点、库存调整表单新增附件留证区，支持选择文件 / 图片上传、草稿续填、删除本单附件引用
- [x] 三类移动库存单据提交时写入 `evidence_attachments` URL 数组，后台可沿用现有单据附件字段
- 验证：`cd miniapp && npm run verify` 于 2026-06-09 通过
- 验证：`cd miniapp && find miniprogram scripts -name '*.js' -print0 | xargs -0 -n1 node --check` 于 2026-06-09 通过
- 验证：`cd backend && go test ./internal/interface/restful/middlewares ./internal/interface/restful/router/routes` 于 2026-06-09 通过
- 验证：`git diff --check` 于 2026-06-09 通过
- 剩余缺口：微信订阅消息、资产与 AI 快录分包仍未实现

## 2026-06-09 小程序微信登录桥接

- [x] 后端新增 `POST /api/v1/auth/wechat/login`，接收小程序 `wx.login` code
- [x] 后端新增微信小程序 `jscode2session` 交换器，支持 `WECHAT_MINIPROGRAM_APP_ID`、`WECHAT_MINIPROGRAM_APP_SECRET`、`WECHAT_CODE2SESSION_ENDPOINT`、`WECHAT_CODE2SESSION_TIMEOUT`
- [x] 微信 `openid` 同步为现有外部身份用户，使用 `auth_provider=wechat` 与 `oidc_subject=wechat:<openid>`，不向小程序返回 `session_key`
- [x] 小程序现有微信登录按钮可调用真实后端接口，登录成功后继续沿用 `/me`、`/me/scope` 和多身份选择流程
- 验证：`cd backend && go test ./internal/usecase/auth ./internal/interface/restful/controllers ./internal/wire ./configs ./internal/interface/restful/router/routes` 于 2026-06-09 通过
- 验证：`cd miniapp && npm run verify` 于 2026-06-09 通过
- 验证：`cd miniapp && find miniprogram scripts -name '*.js' -print0 | xargs -0 -n1 node --check` 于 2026-06-09 通过
- 验证：`git diff --check` 于 2026-06-09 通过
- 剩余缺口：微信订阅消息、资产与 AI 快录分包、`miniprogram_npm` 发布产物仍未实现

## 2026-06-09 小程序订阅消息授权入口

- [x] 后端新增 `/notifications/subscribe-options`，按配置返回待办审批和单据驳回订阅消息模板 ID
- [x] 配置支持 `MINIAPP_WORKFLOW_SUBSCRIBE_TEMPLATE_ID` 与 `MINIAPP_REJECTED_SUBSCRIBE_TEMPLATE_ID`
- [x] 小程序工作台读取订阅模板配置，仅在有模板 ID 时展示“开启提醒”
- [x] 用户点击后调用 `wx.requestSubscribeMessage`，授权结果用 toast 反馈，不在页面加载时主动弹授权
- 验证：`cd backend && go test ./configs ./internal/usecase/auth ./internal/interface/restful/controllers ./internal/wire ./internal/interface/restful/router/routes` 于 2026-06-09 通过
- 验证：`cd miniapp && npm run verify` 于 2026-06-09 通过
- 验证：`cd miniapp && find miniprogram scripts -name '*.js' -print0 | xargs -0 -n1 node --check` 于 2026-06-09 通过
- 验证：`git diff --check` 于 2026-06-09 通过
- 剩余缺口：订阅消息服务端发送触发、微信 access_token 管理、失败重试和模板字段映射仍未实现；资产与 AI 快录分包、`miniprogram_npm` 发布产物仍未实现

## 2026-06-09 小程序订阅消息服务端发送

- [x] 新增微信订阅消息发送服务，支持稳定 access_token 拉取、Cache 缓存、token 失效自动刷新一次
- [x] workflow 生成待办后向待办候选人发送审批提醒，未配置模板或用户未绑定微信 openid 时自动跳过
- [x] workflow 驳回回调在业务回滚 / 审计成功后向单据发起人发送驳回提醒，发送失败不阻断审批主流程
- [x] 小程序审批详情支持从订阅消息直达后按任务 ID 拉取当前用户 pending 待办
- [x] 后端新增 `GET /api/v1/workflow/tasks/:id`，只返回当前登录用户自己的 pending 待办
- 验证：`cd backend && go test ./configs ./internal/usecase/wechatnotify ./internal/usecase/workflow ./internal/interface/restful/controllers ./internal/interface/restful/router/routes ./internal/wire` 于 2026-06-09 通过
- 剩余缺口：订阅消息失败重试、正式模板关键词校准、资产与 AI 快录分包、`miniprogram_npm` 发布产物仍未实现

## 2026-06-09 小程序发布链路收口

- [x] `miniapp/package.json` 新增发布构建脚本
- [x] `npm run verify` 新增发布产物检查，校验页面、组件和配置产物齐全
- [x] `miniapp/README.md` 更新发布前构建 / 校验说明
- 验证：`cd miniapp && npm run verify` 于 2026-06-09 通过
- 剩余缺口：订阅消息失败重试、正式模板关键词校准、资产与 AI 快录分包仍未实现

## 2026-06-09 小程序订阅消息失败重试收口

- [x] 微信订阅消息发送服务新增临时错误重试，覆盖网络错误、HTTP 5xx、微信 `-1` 与 `45009`
- [x] access_token 拉取失败同样纳入有限重试，token 失效仍保持刷新一次后重发
- [x] 永久错误不重试，订阅消息发送失败继续只记录日志，不阻断审批 / 驳回主流程
- 验证：`cd backend && go test ./internal/usecase/wechatnotify ./internal/usecase/workflow ./internal/wire` 于 2026-06-09 通过
- 发布前核对：正式订阅消息模板关键词仍需与 `miniapp/README.md` 中字段映射一致

## 2026-06-09 小程序资产与 AI 快录分包

- [x] 新增资产服务层，接通资产列表、按编码查询、详情、领用、维修、报废接口
- [x] 新增 `packages/asset` 分包，支持资产台账、扫码定位、详情查看和领用 / 维修 / 报废申请
- [x] 新增 AI 快录服务层与 `packages/ai/quick` 页面，支持自然语言会话、草稿摘要、提交生成单据和取消会话
- [x] 工作台快捷入口按角色补齐资产 / 快录；统一扫码页可带资产码直达资产详情
- 验证：`cd miniapp && npm run verify` 于 2026-06-09 通过
- 验证：`cd miniapp && find miniprogram scripts -name '*.js' -print0 | xargs -0 -n1 node --check` 于 2026-06-09 通过

## 2026-06-09 小程序收口复验与飞书同步

- [x] 复验小程序结构、发布产物和本地 JS 语法
- [x] 复验订阅消息、工作流直达待办、通知装配和配置读取相关后端用例
- [x] 更新飞书多维表格《CloudPSI 需求与进度追踪》中的小程序主线、附件上传、角色导航、工作台、审批模板、表单模板、REQ-02/47/48/49/50/57/58/59 与功能模块进度
- 验证：`cd miniapp && npm run verify` 于 2026-06-09 通过，覆盖 17 个页面、22 个 JSON、43 个 JS import 和组件发布产物
- 验证：`cd miniapp && find miniprogram scripts -name '*.js' -print0 | xargs -0 -n1 node --check` 于 2026-06-09 通过
- 验证：`cd backend && GOCACHE=/tmp/cloudpsi-gocache GOTMPDIR=/tmp/cloudpsi-gotmp go test ./internal/usecase/wechatnotify ./internal/usecase/workflow ./internal/interface/restful/controllers ./internal/interface/restful/router/routes ./internal/wire ./configs` 于 2026-06-09 通过
- 验证：`git diff --check` 于 2026-06-09 通过
- 剩余风险：正式微信 AppID、订阅消息模板关键词、真机预览截图和关键流程录屏仍需在发布前完成；调货 / 临采移动页、签收差异专用字段、状态详情页、附件回看入口和库存流水详情页仍是后续增强项

## 2026-06-10 小程序移动业务细节补齐

- [x] 供应链调货 / 报损 / 临采详情页的留证附件从纯文本改为可点击回看，复用当前图片预览能力
- [x] 发运签收新增实收件数和差异说明字段，小程序确认收货时与收货附件一起提交，已收货详情可回看签收人、签收时间、实收件数、差异说明和附件
- [x] 后端 `shipments` 补齐 `received_package_count` 与 `receipt_variance` 字段，REST 入参、service、PostgreSQL repository 和迁移均已接通；负数实收件数会在库存流水副作用前被拒绝
- [x] 库存首页最近流水可进入详情页，移动端可核对流水类型、数量变化、单位成本、来源单据、仓库、门店、发生时间和操作人
- [x] 角色工作台快捷入口补齐资产查询和 AI 快录，避免资产与 conversations 页面只能通过间接路径访问
- [x] 工作台通知区恢复模板驱动的“开启提醒”入口，仅在 `/notifications/subscribe-options` 返回可用模板时展示，点击后触发 `wx.requestSubscribeMessage`
- [x] 小程序通知中心和工作台通知卡片补齐 `PurchaseInbound`、`StockCount`、`StockAdjust` 直达库存单据详情路由
- [x] 后端通知 feed / 未读数补齐 `purchase_inbound.rejected`、`stock_count.rejected`、`stock_adjust.rejected` 聚合，库存三类驳回通知可被小程序收到并直达对应详情
- [x] `npm run verify` 已把库存流水详情、供应链附件回看和发运签收差异字段纳入业务完成度合同
- [x] `npm run verify` 已把资产 / AI 快录快捷入口、工作台订阅提醒入口和库存单据通知直达纳入业务完成度合同
- 验证：`cd backend && go test ./internal/usecase/shipment ./internal/interface/restful/controllers ./internal/infrastructure/gateways/persistence/postgres/repository` 于 2026-06-10 通过
- 验证：`cd backend && go test ./internal/usecase/freightnotification ./internal/interface/restful/controllers` 于 2026-06-10 通过，覆盖库存三类驳回通知 feed 和未读数
- 验证：`cd miniapp && npm run verify` 于 2026-06-10 通过，覆盖 21 个页面、13 个服务、21 个关键业务页和 7 个脚本约束
- 验证：`cd miniapp && npm run build:mp-weixin` 于 2026-06-10 通过，覆盖微信小程序产物 21 个页面和组件引用
- 验证：`find miniapp ... -name '*.js' ... node --check` 于 2026-06-10 通过
- 剩余发布项：正式微信 AppID、HTTPS API 合法域名、开启 `urlCheck` 后的 release build、真机预览 / 上传提审证据仍需真实微信环境完成

## 2026-06-10 小程序通知直达补齐

- [x] 新增资产流程详情页，通知可直达资产领用、维修、报废单，并可查看附件、审批记录和驳回后重新提交
- [x] 新增运费详情页，运费逾期通知可直达运费记录，并可查看关联业务、金额、物流信息、附件和标记已付款
- [x] 工作台通知和通知中心路由补齐 `AssetClaim`、`AssetRepair`、`AssetScrap`、`FreightRecord`
- [x] 后端通知 feed / 未读数补齐 `asset_claim.rejected`、`asset_repair.rejected`、`asset_scrap.rejected` 聚合，资产三类驳回通知可被小程序收到并直达对应详情
- [x] `npm run verify` 已把资产流程详情、运费详情、资产 / 运费通知直达和相关服务函数纳入业务完成度合同
- 验证：`cd miniapp && npm run verify` 于 2026-06-10 通过，覆盖 23 个页面、14 个服务、23 个关键业务页和 7 个脚本约束
- 验证：`find miniapp ... -name '*.js' ... node --check` 于 2026-06-10 通过
- 验证：`cd miniapp && npm run build:mp-weixin` 于 2026-06-10 通过，覆盖微信小程序产物 23 个页面和组件引用
- 验证：`cd backend && go test ./internal/usecase/freightnotification ./internal/interface/restful/controllers` 于 2026-06-10 通过，覆盖资产三类驳回通知 feed 和未读数
- 验证：`cd miniapp && npm run verify:release` 于 2026-06-10 预期失败，正确拦截空 `mp-weixin.appid`
- 剩余发布项：正式微信 AppID、HTTPS API 合法域名、开启 `urlCheck` 后的 release build、真机预览 / 上传提审证据仍需真实微信环境完成

## 2026-06-11 小程序运费台账入口补齐

- [x] 新增移动端运费台账列表页，支持全部 / 未付款 / 已付款筛选、关键字检索和进入运费详情
- [x] 新增移动端运费登记 / 编辑页，支持关联业务单、金额、承运商、物流单号、备注和单附件
- [x] 运费详情页补齐编辑、标记已付款和删除，移动端可完成运费台账写入闭环
- [x] 运费服务层补齐 `listFreightRecords`、`createFreightRecord`、`updateFreightRecord`、`deleteFreightRecord`，复用后端 `/freight-records` 作用域过滤和写权限
- [x] 店长、供应链负责人和默认工作台快捷入口补齐“运费台账”，避免运费记录只能从逾期通知进入
- [x] `npm run verify` 已把运费台账列表、登记/编辑页、详情动作和快捷入口纳入业务完成度合同
- 验证：`cd miniapp && npm run verify` 于 2026-06-11 通过，覆盖 25 个页面、14 个服务、25 个关键业务页和 7 个脚本约束
- 验证：`find miniapp ... -name '*.js' ... node --check` 于 2026-06-11 通过
- 验证：静态路由交叉检查通过，25 个声明页面、18 个路由引用、0 个缺失
- 验证：`cd miniapp && npm run build:mp-weixin` 于 2026-06-11 通过，覆盖微信小程序产物 25 个页面和组件引用
- 剩余发布项：正式微信 AppID、HTTPS API 合法域名、开启 `urlCheck` 后的 release build、真机预览 / 上传提审证据仍需真实微信环境完成

## 2026-06-11 小程序资产台账入口补齐

- [x] 新增移动端资产清单页，支持按在库、领用中、维修中、已报废筛选，关键字检索并进入资产详情
- [x] 新增移动端资产流程列表页，支持领用、维修、报废三类记录按状态筛选，并直达现有资产流程详情
- [x] 资产服务层补齐 `getAsset`、`listAssetFlows` 和资产详情归一化，扫码查询与清单详情共用后端 `AssetDetail` 结构
- [x] 资产详情页补齐分类、门店、负责人、采购成本、维保到期、备注和资产事件记录展示
- [x] 资产流程详情补齐领用归还和维修完成动作，移动端可把 `approved` 领用单流转为 `returned`，把 `approved` 维修单登记实际费用并流转为 `completed`
- [x] 工作台快捷入口从单点“查资产”升级为“资产清单”，管理/供应链相关入口补齐“资产流程”
- [x] `npm run verify` 已把资产清单、资产流程列表、资产详情字段、资产事件、领用归还、维修完成和工作台入口纳入业务完成度合同
- 验证：`cd miniapp && npm run verify` 于 2026-06-11 通过，覆盖 27 个页面、14 个服务、27 个关键业务页和 7 个脚本约束
- 验证：`find miniapp ... -name '*.js' ... node --check` 于 2026-06-11 通过
- 验证：静态路由交叉检查通过，27 个声明页面、14 个路由引用、0 个缺失
- 验证：`cd miniapp && npm run build:mp-weixin` 于 2026-06-11 通过，覆盖微信小程序产物 27 个页面和组件引用
- 验证：`cd backend && go test ./internal/usecase/asset ./internal/usecase/freightnotification ./internal/interface/restful/controllers` 于 2026-06-11 通过
- 验证：`cd miniapp && npm run verify:release` 于 2026-06-11 预期失败，正确拦截空 `mp-weixin.appid`
- 剩余发布项：正式微信 AppID、HTTPS API 合法域名、微信后台 request/uploadFile 合法域名、开启 `urlCheck` 后的 release build、真机预览 / 上传提审证据仍需真实微信环境完成

## 2026-06-11 小程序门店经营看板与文档状态同步

- [x] 新增移动端门店经营看板页，汇总本店库存 SKU / 库存总量 / 今日订货 / 低库预警四类指标
- [x] 看板页补齐本店库存概览、今日订货状态、近期报损 / 盘点汇总、经营预警和最近库存流水，并支持跳转订货、库存、报损、盘点和流水详情
- [x] 店长工作台新增“门店看板”快捷入口，路由配置新增 `packages/dashboard/store/index`
- [x] `npm run verify` 已把门店看板页面、dashboard / inventory / order / damage / count 服务依赖和店长入口纳入业务完成度合同
- [x] 同步 `docs/project-intro.md`、`docs/requirements-v4-full.md` 和 `miniapp/README.md`，小程序技术选型、项目状态、门店端小程序与门店看板状态均与当前实现一致
- 验证：`cd miniapp && npm run verify` 于 2026-06-11 通过，覆盖 28 个页面、15 个服务、28 个关键业务页和 7 个脚本约束
- 验证：`cd miniapp && npm run build:mp-weixin` 于 2026-06-11 通过，覆盖微信小程序产物 28 个页面和组件引用
- 验证：`find miniapp ... -name '*.js' ... node --check` 于 2026-06-11 通过，排除 `node_modules`、`dist` 和 `__MACOSX` 非源码目录
- 剩余发布项：正式微信 AppID、HTTPS API 合法域名、微信后台 request/uploadFile 合法域名、开启 `urlCheck` 后的 release build、真机预览 / 上传提审证据仍需真实微信环境完成

## 2026-06-12 小程序 Taro 4 重做

- [x] 将 `miniapp/` 重做为 Taro 4 + React + TypeScript + Zustand，源码入口收口到 `src/`
- [x] 保留 28 个业务页面路径与分包结构，覆盖登录、身份切换、工作台、扫码、通知、库存、订货、审批、门店经营看板、供应链、发运、资产、运费和 AI 快录
- [x] 重建 Taro 服务层，继续携带 `Authorization`、`X-CloudPSI-Role`、`Idempotency-Key`，保留刷新 token、订阅消息和附件上传能力
- [x] 同步 `miniapp/README.md`、`docs/project-intro.md`、`docs/requirements-v4-full.md`，将小程序技术状态更新为 Taro 4
- [x] `npm run verify` 已切到 TypeScript、Taro 源码结构和业务契约检查
- [x] `npm run build:weapp` 已切到 Taro 微信产物构建并自动运行 `npm run verify:dist`
- 验证：`cd miniapp && npm run verify` 于 2026-06-12 通过，覆盖 28 个 Taro 页面、15 个服务和业务契约片段
- 验证：`cd miniapp && npm run build:weapp` 于 2026-06-12 通过，产物 `dist/build/mp-weixin` 覆盖 28 个页面
- 剩余发布项：正式微信 AppID、HTTPS API 合法域名、微信后台 request/uploadFile 合法域名、开启 `urlCheck` 后的 release build、真机预览 / 上传提审证据仍需真实微信环境完成

## 2026-06-15 小程序发运收货体验推进

- [x] 盘点 Taro 小程序当前进度：源码结构已覆盖 28 个页面、15 个服务，`npm run verify` 的 TypeScript、结构和业务契约检查均通过
- [x] 发运收货页从单行压缩实现整理为可维护页面，列表展示路线、业务类型、物流摘要和创建时间
- [x] 发运处理补齐物流公司、物流单号和发运备注维护，分配和确认发运时会把 `carrier`、`tracking_no`、`remark` 发送到后端
- [x] 收货确认界面改为门店操作文案，支持实收件数、差异说明和收货留证；提交时将 `received_package_count` 转为数字 payload，避免字符串被后端忽略
- [x] 补齐 `allocating` 状态中文文案和警示态徽标，新增发运页路线、表单和操作按钮样式，避免小屏内容拥挤
- [x] 运费台账列表移除路由字符串展示，改为金额、付款状态和创建时间；运费登记 / 详情页将 `biz_type`、`biz_id`、`amount_cents`、`payment_status`、`attachment_url` 等技术标签改为业务文案
- [x] `npm run verify` 已把物流字段、实收件数和数字化 payload 纳入小程序业务完成度合同
- 验证：`cd miniapp && npm run verify` 于 2026-06-15 通过，覆盖 28 个 Taro 页面、15 个服务和业务契约片段
- 验证：`cd miniapp && npm run build:weapp` 于 2026-06-15 通过，产物 `dist/build/mp-weixin` 覆盖 28 个页面
- 剩余发布项：正式微信 AppID、HTTPS API 合法域名、微信后台 request/uploadFile 合法域名、开启 `urlCheck` 后的 release build、真机预览 / 上传提审证据仍需真实微信环境完成

## 2026-06-16 全量需求收口

- [x] AI 查询从单表限制升级为白名单跨表 JOIN，SQL Guard 会对所有带门店范围的事实表注入 Data Scope，并继续拒绝写 SQL、未知表和非全局账号的纯维表查询
- [x] AI 内置模板补齐商品热销 / 动销分析与库存分类汇总，未配置 LLM 时仍可覆盖关键跨表分析场景
- [x] 生产运行配置改为将 SQLite、上传附件和备份归档统一写入 `/_lzc/files/home/cloudpsi`
- [x] SQLite 连接前自动创建父目录，避免首次启动时懒猫文件区目录不存在导致数据库打开失败
- [x] Web 经营看板新增产品负责人、运营负责人、供应链负责人三类专用视角，接入品类销售、门店运营、供应商采购和运费汇总
- [x] 同步 `docs/requirements-v4-full.md`、`docs/project-intro.md`、`docs/rewrite-frontend/17-build-deploy.md` 的全量需求状态与生产数据路径
- 验证：`cd backend && go test ./internal/interface/restful/controllers ./internal/usecase/aiquery` 于 2026-06-16 通过
- 待验收：正式微信 AppID、合法域名、订阅模板、真机录屏和生产环境懒猫文件区读写需要发布环境确认
