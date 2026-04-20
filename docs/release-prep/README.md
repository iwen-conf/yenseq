# release-prep 目录说明

本目录用于沉淀提审、发布和 reviewer 沟通所需的材料。

## 文件说明

- `submit-now-v0.5.0.md`
  当前 `0.5.0` 提审总入口，适合在真正提交前按顺序核对包、截图、文案和提交后留证动作。

- `v0.5.0-summary.md`
  当前 `0.5.0` 提审摘要，适合 reviewer 快速理解产品深度、后台完成度与演示路径。

- `v0.4-lite.md`
  早期提审摘要归档，保留历史版本说明。

- `changelog-v0.4-lite.md`
  当前版本的完整中文升级摘要，适合给内部同事或提审备注使用。

- `changelog.zh.md`
  精简版中文 changelog，适合商店或发布页直接粘贴。

- `changelog.en.md`
  精简版英文 changelog，适合商店英文说明或国际化发布备注。

- `demo-script.md`
  提审演示脚本，按顺序带 reviewer 走采购、销售、退货、结算和聊天能力。

- `reviewer-note-v0.5.0.md`
  当前 `0.5.0` 审核备注模板，适合直接整理到开发者中心的版本说明或审核备注。

- `developer-center-checklist-v0.5.0.md`
  当前 `0.5.0` 开发者中心提审清单，适合照着核对包、截图、版本说明和审核备注。

- `devcenter-paste-v0.5.0.md`
  当前 `0.5.0` 开发者中心短文案模板，适合直接复制中文 / 英文更新说明和审核备注。

- `devcenter-final-copy-v0.5.0.md`
  当前 `0.5.0` 最终提交文案，适合直接粘贴到开发者中心，不再额外删改。

- `submission-evidence-template-v0.5.0.md`
  当前 `0.5.0` 提交后证据模板，适合在开发者中心提交成功后立即补充 review id 和页面截图。

- `screenshots.md`
  提审截图清单，说明当前版本建议拍哪些页面。

- `submission-log.md`
  历次提审与复审记录，包含构建包信息与提交结果。

## 建议使用顺序

1. 先看 `submit-now-v0.5.0.md`，按当前提交顺序一次核对包、截图、文案和留证动作。
2. 再看 `v0.5.0-summary.md`，确认当前版本要对 reviewer 讲什么。
3. 再看 `demo-script.md`，确认演示顺序和话术。
4. 再看 `reviewer-note-v0.5.0.md`，直接整理审核备注和版本说明。
5. 再看 `developer-center-checklist-v0.5.0.md`，按步骤核对提审输入。
6. 再看 `devcenter-paste-v0.5.0.md`，直接复制需要粘贴到开发者中心的短文案。
7. 如果不想再删改文案，直接使用 `devcenter-final-copy-v0.5.0.md`。
8. 再看 `screenshots.md`，并执行 `make capture-screenshots` 生成基础截图素材。
9. 提交完成后，把结果补到 `submission-evidence-template-v0.5.0.md` 和 `submission-log.md`。
10. 最后从 `changelog.zh.md` 和 `changelog.en.md` 里取发布说明。

当前自动截图会产出 `00-login.png` 到 `11-audit.png` 共 12 张基础素材，位于 `docs/release-prep/generated/`。
