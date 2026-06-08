# CloudPSI 提审截图清单

本清单用于准备商店资料、提审附件和 reviewer 辅助截图。

## 当前产物

当前仓库已可通过下面命令自动生成一批基础截图：

```bash
cd ui
npm run capture:screenshots
```

输出目录：

- `docs/release-prep/generated/00-login.png`
- `docs/release-prep/generated/01-dashboard.png`
- `docs/release-prep/generated/02-chat.png`
- `docs/release-prep/generated/03-purchase.png`
- `docs/release-prep/generated/04-sales.png`
- `docs/release-prep/generated/05-purchase-return.png`
- `docs/release-prep/generated/06-sales-return.png`
- `docs/release-prep/generated/07-inventory.png`
- `docs/release-prep/generated/08-settlement.png`
- `docs/release-prep/generated/09-masterdata.png`
- `docs/release-prep/generated/10-team.png`
- `docs/release-prep/generated/11-audit.png`

当前截图风格说明：

- 截图基于 `React + Tailwind/shadcn` 后台工作台
- 登录页、后台壳层、工作台、结算、主数据、成员和审计页已统一视觉系统
- 成功 / 失败操作反馈现在走全局通知组件，不再依赖页内横幅提示

## 必拍页面

1. 登录页
   - 展示 OIDC 登录按钮和本地账号兜底
   - 尽量拍到清晰的品牌标题与说明文案

2. 总览页
   - 首页指标卡
   - 经营趋势
   - 预警与待办
   - 最近单据
   - 经营报表导出按钮

3. 采购入库详情
   - 已完成状态
   - 行项目、金额汇总、审核信息
   - 打印按钮
   - 导出明细按钮

4. 销售出库详情
   - 已完成状态
   - 行项目、金额、成本、毛利信息
   - 打印按钮
   - 导出明细按钮

5. 采购退货详情
   - 原单号
   - 退货数量
   - 供应商应收相关信息

6. 销售退货详情
   - 原单号
   - 退货数量
   - 客户应付相关信息

7. 库存中心
   - 库存汇总
   - 最近库存流水
   - 库存汇总导出按钮
   - 库存流水导出按钮

8. 结算中心
   - 应收账款列表
   - 应付账款列表
   - 收款或付款流水
   - 对账摘要

9. 问答录单
   - 聊天录单
   - 聊天查库存或建档
   - 右侧结构化草稿

10. 主数据中心
   - 商品主数据
   - 客户或供应商主数据
   - 商品导入按钮
   - 供应商或客户导入按钮
   - 模板下载按钮
   - 最近导入结果面板
   - 失败行导出按钮

11. 成员与角色
   - 成员列表
   - 邀请成员表单
   - 角色切换控件
   - 启用中 / 已停用状态
   - 停用或启用按钮
   - 新密码输入和重置密码按钮

12. 审计日志
   - 操作记录列表
   - 能看出创建、提交、审核、收付款等动作
   - 能看出成员创建、角色变更或停用动作

## 截图建议

1. 优先使用有代表性的中文业务数据，避免空状态。
2. 尽量让状态标签、金额和对象名称同时出现在画面里。
3. 退货截图要拍到“原单号 + 退货数量 + 结算方向”。
4. 总览页截图尽量拍到完整首屏，便于 reviewer 一眼看懂产品深度。
5. 问答录单截图建议同时出现聊天气泡和右侧草稿。
6. 自动生成的登录页截图默认展示本地账号入口；若环境开启 OIDC，可手工补拍统一登录按钮版本。
7. 如需强调打印能力，可额外补拍打印预览页。
8. 如需强调导出能力，可额外补拍库存页导出按钮和浏览器下载栏。
9. 如需强调单据交付能力，可额外补拍单据详情中的导出明细按钮和下载栏。
10. 如需强调迁移能力，可额外补拍主数据页模板下载按钮、导入按钮、导入结果面板、失败行导出按钮和导入后的列表变化。
11. 如需强调成员治理，可额外补拍成员页状态切换前后效果。
12. 如需强调成员创建，可额外补拍邀请成员表单和新账号登录结果。
13. 如需强调治理证据链，可额外补拍审计页中的 `user.created` / `user.role_updated` / `user.status_updated`。
14. 如需强调账号恢复能力，可额外补拍成员页重置密码按钮和新旧密码登录结果。

## 可选补充

1. 收款成功后的结算流水截图
2. 付款成功后的结算流水截图
3. dashboard 刷新后的最近单据变化截图
4. 库存流水中 `OUTBOUND_PURCHASE_RETURN` 或 `INBOUND_SALES_RETURN` 的截图
