# release-prep 目录说明

本目录用于沉淀提审、发布和 reviewer 沟通所需的材料。

## 文件说明

- `v0.4-lite.md`
  当前版本提审摘要，适合 reviewer 快速理解产品深度与演示路径。

- `changelog-v0.4-lite.md`
  当前版本的完整中文升级摘要，适合给内部同事或提审备注使用。

- `changelog.zh.md`
  精简版中文 changelog，适合商店或发布页直接粘贴。

- `changelog.en.md`
  精简版英文 changelog，适合商店英文说明或国际化发布备注。

- `demo-script.md`
  提审演示脚本，按顺序带 reviewer 走采购、销售、退货、结算和聊天能力。

- `screenshots.md`
  提审截图清单，说明当前版本建议拍哪些页面。

- `submission-log.md`
  历次提审与复审记录，包含构建包信息与提交结果。

## 建议使用顺序

1. 先看 `v0.4-lite.md`，确认当前版本要对 reviewer 讲什么。
2. 再看 `demo-script.md`，确认演示顺序和话术。
3. 再看 `screenshots.md`，并执行 `make capture-screenshots` 生成基础截图素材。
4. 最后从 `changelog.zh.md` 和 `changelog.en.md` 里取发布说明。

当前自动截图会产出 `00-login.png` 到 `11-audit.png` 共 12 张基础素材，位于 `docs/release-prep/generated/`。
