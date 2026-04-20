# CloudPSI 0.5.0 提交后证据模板

本文件用于在真正提交开发者中心审核后，立即补齐证据留存。

## 提交信息

- 提交时间：
- 提交人：
- 目标版本：`0.5.0`
- 应用包：`cloudpsi.lpk`
- 包 SHA-256：`847a93c250e2567d0e64c993fc4a802a1cf7b5810dd525efa67df978cea517d5`

## 开发者中心回执

- review id：
- operation_type：
- status：
- created_at：

## 页面留证

- 应用版本页截图：
- 提交成功页截图：
- 审核列表页截图：

## 提交时使用的材料

- 中文更新说明：`docs/release-prep/changelog.zh.md`
- 英文更新说明：`docs/release-prep/changelog.en.md`
- 审核备注：`docs/release-prep/reviewer-note-v0.5.0.md`
- 简版粘贴文案：`docs/release-prep/devcenter-paste-v0.5.0.md`
- 截图目录：`docs/release-prep/generated/`

## 提交前验证复核

- `cd ui && npm run build`：已通过
- `cd ui && npm test`：已通过
- `cd ui && npm run test:e2e`：已通过，`41 passed`
- `cd ui && npm run capture:screenshots`：已通过
- `make build`：已通过

## 备注

- 若开发者中心页面中展示的版本、hash、截图或说明与本地材料不一致，先停止提交并重新核对。
- 提交后如被打回，请把审核意见原文补到 `docs/release-prep/submission-log.md`。
