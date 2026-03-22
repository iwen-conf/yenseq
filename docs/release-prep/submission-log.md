# CloudPSI Submission Log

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
