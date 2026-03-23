# Implementation Plan

- task_name: v0.5-masterdata-template
- generated_at: 2026-03-23T22:30:00+08:00

## Goal

- 为商品、供应商、客户三类主数据提供标准导入模板下载。

## Scope

- 新增三类模板下载接口。
- 主数据页增加模板下载按钮。
- 增加控制器测试、页面测试和浏览器下载回归。

## Steps

1. 新增 workbook 模板生成器。
2. 接入三类模板下载端点。
3. 主数据页增加模板下载按钮。
4. 补齐测试与提审材料。
5. 执行 `make verify`。

## Risks

- 若模板表头和导入解析不一致，现场实施会出问题。
- 若只给商品模板，不给供应商 / 客户模板，迁移链仍不完整。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除模板下载接口和前端按钮。
- 文档回滚：从提审材料中移除模板下载描述。

## Verification Plan

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
