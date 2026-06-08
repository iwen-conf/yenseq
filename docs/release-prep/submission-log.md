# CloudPSI Submission Log

## 2026-04-20 15:02:40 +0800

阶段:
- Lazycat manifest v2 迁移

目标版本:
- `0.5.0`

收口摘要:
- 将 Lazycat 打包配置切到 LPK v2 结构，新增 `package.yml` 承接静态元数据。
- `lzc-manifest.yml` 已收口为纯运行态配置，继续保留现有静态前端和 `exec://8115` 后端路由。

执行记录:
- 新增 `package.yml`
- `lzc-manifest.yml` 收口为 v2 的 runtime-only 结构
- 提审核对清单已改为从 `package.yml` 读取版本号、名称、简介和包名

备注:
- 当前应用版本仍为 `0.5.0`
- 当前 `lzc-manifest.yml` 已不再承载 `package / version / name / description / locales` 等静态元数据

## 2026-03-25 09:04:37 +0800

阶段:
- 当前提审包刷新

目标版本:
- `0.5.0`

收口摘要:
- 基于当前 `React + Tailwind/shadcn` 管理后台样式、最新截图素材和现有 `0.5.0` 配置重新打包本地提审包。

执行记录:
- 当前包文件：`cloudpsi.lpk`
- 包文件大小：`12339587 bytes`
- SHA-256：`847a93c250e2567d0e64c993fc4a802a1cf7b5810dd525efa67df978cea517d5`

验证记录:
- `make build` 通过
- 当前前端仍保持 `cd ui && npm run build`、`cd ui && npm test`、`cd ui && npm run test:e2e` 通过
- 当前截图素材已在 `2026-03-25 08:59 +0800` 刷新

备注:
- 这是本地重新生成的提审包记录，尚未执行新的开发者中心提交流程
- 当前 `lzc-manifest.yml` 版本仍为 `0.5.0`

## 2026-03-25 08:59:00 +0800

阶段:
- 提审素材与后台管理 UI 收口

目标版本:
- `0.5.0`

收口摘要:
- 后台工作台已统一到 `React + Tailwind/shadcn` 管理界面，覆盖登录、工作台、单据、结算、主数据、控制台、成员与审计页。
- 后台交互反馈已统一到全局通知组件，关键成功与失败动作都会给出即时提示。
- 提审截图已按当前后台样式重新生成，覆盖 `docs/release-prep/generated/00-login.png` 到 `docs/release-prep/generated/11-audit.png`。

验证记录:
- `cd ui && npm run build` 通过
- `cd ui && npm test` 通过
- `cd ui && npm run test:e2e` 通过，`41 passed`
- `cd ui && npm run capture:screenshots` 通过

备注:
- 当前前端构建已升级到 `vite@8.0.2`
- 当前截图素材与后台视觉样式已同步

## 2026-03-23 21:28:39 +0800

阶段:
- 打回修复后重提

目标版本:
- `0.5.0`

触发原因:
- 审核 `11855` 于 `2026-03-23 19:05:54 +0800` 被打回
- 打回意见：
  - `采购、销售、盘点、调整模块中的最后一行输入框，商品名称无法输入中文，并且每次输入一个按键后都会跳出输入框。`

修复摘要:
- `ui/src/workspace/components.tsx` 把单据明细行和退货草稿行从 `For` 改成 `Index`，保持输入节点稳定，避免中文输入法过程中节点被替换。
- `ui/src/workspace/pages.test.tsx` 新增输入节点稳定性用例，覆盖采购商品名输入和采购退货数量输入。
- `ui/e2e/smoke.spec.ts` 同步扩展真实录单与权限回归脚本，避免后续工作区重构把输入稳定性问题带回来。

执行记录:
- 当前待审包文件：`cloudpsi.lpk`
- 包文件大小：`12243187 bytes`
- SHA-256：`42b1eb2cf9ddb6e54dd6d2be774bd91cf200bd2cb83039aa4f5cccda891910e7`
- 当前 changelog 文件已更新为：
  - `docs/release-prep/changelog.zh.md`
  - `docs/release-prep/changelog.en.md`

验证记录:
- `cd ui && npm test -- src/workspace/pages.test.tsx` 通过

结果:
- 已成功创建新的 `0.5.0` 复审记录：
  - `review id`: `11925`
  - `operation_type`: `3`
  - `status`: `0`
  - `created_at`: `2026-03-23T13:28:39.791Z`

备注:
- 当前应用详情接口里的“当前版本”字段仍显示 `0.1.0`
- 这是因为 `0.5.0` 仍处于审核流中，尚未替换已发布版本

## 2026-03-22 09:50:15 +0800

阶段:
- 打回重提

目标版本:
- `0.4.0`

执行记录:
- `lzc-cli project build -o cloudpsi.lpk` 通过。
- 包文件大小：`10984227 bytes`
- SHA-256：`eea0bf12bff4442d8b6b8f0116c27f582c2610e81a0470801c369e8a33afb1b9`
- 标准 changelog 文件已补齐：
  - `docs/release-prep/changelog.zh.md`
  - `docs/release-prep/changelog.en.md`

中间问题:
- `lzc-cli appstore publish` 返回：
  - `提交审核失败，pkg hash must not be empty`
- 本机 `lzc-cli 1.3.17` 的 `publish.js` 在提交 `review/create` 时没有把上传接口返回的 `sha256` 写入 `version.pkg_hash`

处理方式:
- 先调用 `/developer/app/lpk/upload` 获取服务端回执
- 再按开发者中心前端相同结构手工调用：
  - `POST /developer/app/cloud.lazycat.app.cloudpsi/review/create`
- 提交时显式带入：
  - `pkg_path`
  - `pkg_hash`
  - `icon_path`
  - `unsupported_platforms`
  - `lpk_size`
  - `image_size`
  - `changelogs`

结果:
- 已成功创建新的 `0.4.0` 复审记录：
  - `review id`: `11855`
  - `operation_type`: `3`
  - `status`: `0`
  - `created_at`: `2026-03-22T01:50:15.695Z`

备注:
- 当前应用详情接口里的“当前版本”字段仍显示 `0.1.0`
- 这是因为 `0.4.0` 现在处于审核流中，尚未取代已发布版本
