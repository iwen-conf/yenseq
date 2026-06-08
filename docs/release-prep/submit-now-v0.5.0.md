# CloudPSI 0.5.0 Submit Now

本文件用于把当前 `0.5.0` 的提审动作收口成一条可直接执行的路径。

## 当前提交指纹

- 版本号：`0.5.0`
- 包文件：`cloudpsi.lpk`
- SHA-256：`847a93c250e2567d0e64c993fc4a802a1cf7b5810dd525efa67df978cea517d5`
- 截图目录：`docs/release-prep/generated/`
- 截图范围：`00-login.png` 到 `11-audit.png`

## 提交前先看这 4 个文件

1. `docs/release-prep/devcenter-final-copy-v0.5.0.md`
   当前最短可直接粘贴文案。

2. `docs/release-prep/reviewer-note-v0.5.0.md`
   适合备注框更长、需要 reviewer 路径说明时使用。

3. `docs/release-prep/developer-center-checklist-v0.5.0.md`
   用于逐项核对包、截图和版本填写项。

4. `docs/release-prep/submission-evidence-template-v0.5.0.md`
   用于提交成功后立即补全 review id、时间和截图留证。

## 直接执行顺序

1. 确认 `cloudpsi.lpk` 存在，且 SHA-256 为 `847a93c250e2567d0e64c993fc4a802a1cf7b5810dd525efa67df978cea517d5`
2. 确认 `docs/release-prep/generated/` 下 12 张截图已经是当前 React + Tailwind/shadcn 后台样式
3. 打开 `docs/release-prep/devcenter-final-copy-v0.5.0.md`
4. 登录开发者中心，进入 `cloud.lazycat.app.cloudpsi`
5. 上传 `cloudpsi.lpk`
6. 版本号填写 `0.5.0`
7. 更新说明直接粘贴 `devcenter-final-copy-v0.5.0.md` 中的中英文文案
8. 审核备注优先粘贴 `devcenter-final-copy-v0.5.0.md` 中的中英文审核备注
9. 上传截图，优先顺序使用 `00-login`、`01-dashboard`、`03-purchase`、`04-sales`、`08-settlement`、`09-masterdata`、`10-team`、`11-audit`
10. 提交前再对照一次 `developer-center-checklist-v0.5.0.md`

## 提交后立刻做的事

1. 记录提交时间
2. 记录审核单号或 review id
3. 截图留存提交成功页和版本详情页
4. 把 review id、时间和截图路径补到 `submission-evidence-template-v0.5.0.md`
5. 把这次提交记录追加到 `submission-log.md`

## 当前验证结论

- `cd ui && npm run build` 通过
- `cd ui && npm test` 通过
- `cd ui && npm run test:e2e` 通过，`41 passed`
- `cd ui && npm run capture:screenshots` 通过
- `make build` 通过

## 备注

- 当前后台已经统一到 `React + Zustand + Tailwind/shadcn + Vite 8`
- 当前实时联动仅使用进程内缓存与 SSE，同实例内跨会话页面会自动更新
