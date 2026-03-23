# Change Summary

- task_name: v0.4-release-prep-polish
- generated_at: 2026-03-23T11:35:00+08:00

## What Changed

- Playwright 截图脚本新增登录页采集，自动生成 `00-login.png`
- 发布准备文档同步更新，截图资产说明从 11 张扩展到 12 张
- 重新执行 `make release-prep`，确认发布前验证和素材生成仍然通过

## Why

- 让自动化产物与提审清单完全一致，减少人工补拍和提审误差

## Validation

- `make release-prep`

## Next Steps

1. 如需商店首图风格统一，可在现有 12 张基础截图上再做裁切和版式整理。
2. 后续继续补 `roadmap` 时，可把导出 Excel、打印模板和成员停用流程排入下一轮。
