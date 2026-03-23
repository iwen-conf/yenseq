# Implementation Plan

- task_name: v0.5-import-repair-assistant
- generated_at: 2026-03-23T13:53:00+08:00

## Goal

- 让失败模板在下载后具备自描述能力。
- 让重新导入时能自动识别修复模板，并在页面明确展示修复轮次和结果。

## Scope

- 为失败模板 CSV 增加修复元信息行。
- 前端导入 hook 识别修复模板或修复入口来源，生成修复导入上下文。
- 主数据页结果面板展示“修复导入助手”信息。

## Steps

1. 生成带元信息的失败模板 CSV。
2. 后端 CSV 解析支持 BOM 和元信息行。
3. 前端识别修复模板，区分首轮导入和修复导入。
4. 补齐单测和 E2E，再执行 `make verify`。

## Risks

- 若修复模板不带上下文，用户重命名文件后系统无法识别二次导入。
- 若后端不兼容 BOM 和元信息行，修复模板会无法重新上传。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除修复模板元信息和修复导入上下文展示。
- 文档回滚：从任务记录和 arc 交付物移除本轮描述。

## Verification Plan

- `cd backend && go test ./internal/interfaces/rest/controllers`
- `cd ui && npm test -- src/workspace/helpers.test.ts src/workspace/hooks/useMasterDataWorkspace.test.tsx src/workspace/pages.test.tsx`
- `cd ui && npm run test:e2e -- -g "product import uploads csv and refreshes master data list"`
- `make verify`
