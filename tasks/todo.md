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
- 剩余风险：动态 RBAC 已细化到单据类型级，但尚未下沉到字段级、明细级或更细的操作域；凭证文件仍落在本地磁盘，尚未接对象存储、多副本备份和跨实例共享
