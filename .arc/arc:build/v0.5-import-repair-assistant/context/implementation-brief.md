# Implementation Brief: v0.5-import-repair-assistant

- generated_at: 2026-03-23T13:53:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户继续推进 roadmap，当前阶段补齐失败行修复后的二次导入助手。
- notes:
  - 主数据页已支持导入结果面板、失败模板下载和重新上传入口。
  - 当前缺口是系统还不能稳定识别修复模板来源，也没有明确展示修复轮次。
  - 这轮目标是让失败模板可自描述，并让前后端都能识别修复导入上下文。
- scope_hint:
  - 前端：`helpers.ts`、`useMasterDataWorkspace.ts`、`pages.tsx`
  - 后端：`master_data_import.go`
  - 验证：Vitest、Playwright、`make verify`
