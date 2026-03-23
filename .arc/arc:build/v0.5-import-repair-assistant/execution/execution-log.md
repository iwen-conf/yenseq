# Execution Log

## 2026-03-23

- 为失败模板 CSV 增加 `cloudpsi-repair-template` 元信息行。
- 后端 CSV 解析改为先去掉 BOM，再跳过元信息和空行。
- 前端导入 hook 新增修复模板识别和修复轮次上下文。
- 主数据页结果面板新增“修复导入助手”提示。
- 增加 Go 单测、Vitest 和 Playwright 回归，最后 `make verify` 通过。
