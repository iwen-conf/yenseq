# Implementation Plan

- task_name: v0.5-party-import
- generated_at: 2026-03-23T21:25:00+08:00

## Goal

- 为供应商和客户补齐 `.csv` / `.xlsx` 批量导入能力。
- 让主数据三类对象的导入体验保持一致。

## Scope

- 主数据导入控制器扩展为商品、供应商、客户三类。
- 前端供应商 / 客户页新增导入按钮。
- 增加控制器测试、Hook 测试、页面测试和浏览器上传回归。

## Steps

1. 复用现有文件解析和表头映射能力。
2. 新增供应商 / 客户导入接口。
3. 主数据页新增供应商 / 客户导入入口。
4. 补齐测试与材料。
5. 执行 `make verify`。

## Risks

- 如果供应商 / 客户仍按手工录入，迁移成本会显著偏高。
- 导入表头若不兼容常见中文列名，现场使用成本会偏高。
- 若没有浏览器上传回归，主数据页按钮容易只停留在界面层。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除供应商 / 客户导入接口和页面入口。
- 文档回滚：从提审材料中移除供应商 / 客户导入描述。

## Verification Plan

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
