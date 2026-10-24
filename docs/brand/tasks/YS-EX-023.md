# YS-EX-023 · 多行录单、中文输入法稳定性与扫码失败兜底

## 0. 直接执行的施工步骤

> 先照 [执行手册](../17-no-questions-execution-handbook.md) 在独立 `task/YS-EX-023` 分支和隔离样本操作；不要先问常规工程选型。

1. 运行 `rg -n 'onComposition|onKeyDown|key=|Index|onInput|barcode|scan' ui/src/features/documents ui/src/features/chat miniapp/src` 找可编辑明细行和扫码行为。
2. 准备 1/5/20 行的相同真实模拟业务数据及中文输入法脚本；先记录当前焦点丢失、金额合计及操作耗时基线。
3. 最小修改 React 稳定行 key、IME 组合输入和 Tab/Enter 行导航，保留手动选品；扫码失败/无权限/重复码明确提示、不自动乱选 SKU。
4. 回归 20 行粘贴/删除最后行、中文拼音最后一行、浏览器刷新和弱网；小程序正式真机属单独发布门。

**照原样运行可用的现有校验命令：**
```bash
(cd ui && npm run typecheck && npm test && npm run test:e2e)
(cd miniapp && npm run verify)
```

**明确验收：** 中文输入不丢焦点；20 行金额/数量未被 UI 重排改变；扫码无结果能改用手动输入。

**失败时默认选择**：沿当前 Router→Usecase→Repo 查缺失路径，优先复用现有接口。遇真实客户业务规则歧义，保持旧数据/协议并提交兼容 ADR；没有真机/授权环境时做离线用例并将对应环节标 BLOCKED，不能猜测已通过。

**PR 最小交付**：变更文件、RED/GREEN、页面错误状态、数据/权限/幂等校验、回滚、测试环境、复验人；缺证明一律 NOT_RUN。

---

> 版本/阶段：R2/W8–W9 · 优先级：P1 · 建议负责岗位：Web+小程序+UX · 粗估：L · 状态：**PLANNED（未编码/未验）**
> 依赖：YS-EX-021。索引：[任务台账](../16-execution-task-register.md) / [体验方案](../13-onboarding-and-experience-plan.md)。

## 业务场景与现状

历史提审曾因为最后一行中文输入时丢焦点被打回；现有 Web 已有相关回归。需要真实多行录入效率和扫码异常体验，而不是仅凭控件美观验收。

## 核查和代码落点（路径待分配 PR 时复核）

- [`ui/src/features/documents/pages/document-list-page.tsx`](../../../ui/src/features/documents/pages/document-list-page.tsx)
- [`ui/src/features/chat/pages/chat-page.tsx`](../../../ui/src/features/chat/pages/chat-page.tsx)
- [`ui/src/features/master-data/products/pages/products-page.tsx`](../../../ui/src/features/master-data/products/pages/products-page.tsx)
- [`miniapp/src/packages`](../../../miniapp/src/packages)
- [`docs/release-prep/submission-log.md`](../../../docs/release-prep/submission-log.md)

## 分步工作（建议每项形成可审的 PR）

1. 采集典型采购/销售单 1/5/20 行任务，观察键盘 Tab/Enter/删除行/粘贴、多规格商品选择与重复选择的真实操作。
2. 核对 React 明细行 key 与 IME Composition/焦点管理，确保新增/删除/修改最后一行不重新挂载正在输入的节点。
3. 增加操作优化：复制上一行、保存常用对象、单位/价格默认但可复核、错误定位到具体行和字段；用户可撤销未提交变更。
4. 移动扫码处理权限拒绝、摄像头无权限、模糊码/重复码/无网络、手动输入、条码与商品歧义，禁止默默替代其他 SKU。
5. 双端改动经真实角色任务实验选择默认入口，含色弱/焦点/触区/网络异常基本无障碍检查。

## 测试与失败分支

- [ ] 中文拼音输入法在最后一行连打、组合字符、回车确认不丢光标。
- [ ] 20 行编辑/复制/粘贴/删除行后金额总和与提交 payload 完全一致。
- [ ] 扫码失败/未知码/重复扫可安全回退手动选品，断网不误自动提交。
- [ ] 低权限用户不能通过扫码打开其他仓/门店商品敏感信息。

## 可操作的验收标准

- [ ] 1/5/20 行真实任务成功率、耗时 P50/P95、错误率与旧版比较有数据。
- [ ] Web/E2E 与真机扫码体验分别验证，任何已知 IME 复发阻断。
- [ ] 后台同一草稿契约保证金额、库存与权限不分叉。

## 必须交付 / 暂不覆盖

- 键盘/IME/扫码测试、必要 UX PR、真实任务对比报告。

**变更/兼容风险**：扫码前端可能比平台模拟器多设备差异；正式微信上线仍由 YS-EX-036 审核。

**不做**：为了录单效率强制所有用户使用聊天或摄像头。

> 完成状态必须附当前提交 SHA、隔离/目标 DB、用户角色、前后端版本、测试样本、实际结果、异常恢复录像或日志、迁移回滚和独立复验人；完成任务卡≠功能已实现。
