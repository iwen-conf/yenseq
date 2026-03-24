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
- [x] 删除 `ui/` 中的 SolidJS 入口、页面、hooks 和依赖，切换到 Vue + Pinia 入口
- [x] 继续把剩余工作区页面从占位态迁进 Vue + Pinia
- [x] 将 `src-vue/app.ts` 拆成独立页面模块
- [x] 补齐 Vue 页面与旧版 UI 的功能/文案/按钮完全对齐，跑通完整 Playwright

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
- 迁移状态：`ui/index.html` 已切到 `src-vue/main.ts`；`ui/` 内已无 SolidJS 依赖与源码引用；当前 Vue + Pinia 已接管登录、问答录单、采购、采购退货、销售、销售退货、盘点、调整、库存、主数据、结算、控制台、成员、记录和总览全部标签页
- 前端构建与测试：`cd ui && npm run build` 通过；`cd ui && npm test` 通过
- Vue 关键链路回归：`cd ui && npm run test:e2e -- --grep "purchase detail action buttons update without refresh after another session approves document|dashboard alert panel updates without refresh after another session creates pending purchase|settlement right panel updates without refresh after another session registers payment|team member status updates without refresh after another session disables account"` 通过
- 结构收口：`src-vue/app.ts` 已从 1300+ 行收口到根壳层，页面组件拆到 `src-vue/pages/dashboard.ts`、`src-vue/pages/documents.ts`、`src-vue/pages/operations.ts`、`src-vue/pages/admin.ts`
- Store 收口：`ui/src-vue/stores/app.ts` 已改成 Pinia 壳层入口，`state`、`getters`、`actions` 按 shell、documents、workspace 拆到 `ui/src-vue/stores/modules/*`；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 均通过
- 多 Store 收口：当前前端已落成 `useShellStore`、`useDocumentsStore`、`useWorkspaceStore` 三个真实 Pinia store，由 `ui/src-vue/stores/app.ts` facade 统一暴露给页面；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 再次通过
- 告警收口：多 store 之间已改成静态 store 引用，`vite build` 不再出现 `dynamic import will not move module into another chunk` 警告；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 再次通过
- Selector 收口：`ui/src-vue/stores/modules/selectors.ts` 已承接 facade 的反馈聚合、权限派生和 action 绑定，`ui/src-vue/stores/app.ts` 收口为更薄的组合层；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 再次通过
- Action 收口：`ui/src-vue/stores/modules/action-runner.ts` 已承接页面级 busy、错误兜底和成功广播模板，`actions-documents.ts`、`actions-workspace.ts` 中高频重复段已统一走执行器；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 再次通过
- Documents 收口：`ui/src-vue/stores/modules/actions-documents.ts` 已将单据选中加载、列表刷新、行编辑和 `submit/approve/cancel` 生命周期改成 helper + 配置表驱动；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 再次通过
- Workspace 收口：`ui/src-vue/stores/modules/actions-workspace.ts` 已将供应商/客户保存、导入和成员治理动作改成 helper + 配置表驱动，主数据广播域也已收敛成共享常量；`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 再次通过
- 构建升级：`ui/package.json` 已升级到 `vite@^8.0.2` 和 `@tailwindcss/vite@^4.2.2`，`ui/vite.config.ts` 已补齐 Vue feature flags，`npm ls vite @tailwindcss/vite vitest`、`cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 于 2026-03-25 通过
- 本轮收口：Vue 主数据页已补齐“修复导入助手”区块、修复轮次、来源文件、上一轮失败数和逐行结果文案；结算台账用例断言已收窄到账款卡片范围，避免同页汇总文案造成严格匹配冲突
- 完整回归：`cd ui && npm run test:e2e` 于 2026-03-25 通过，`41 passed`
- 剩余风险：动态 RBAC 已细化到单据类型级，但尚未下沉到字段级、明细级或更细的操作域；凭证文件仍落在本地磁盘，尚未接对象存储、多副本备份和跨实例共享
