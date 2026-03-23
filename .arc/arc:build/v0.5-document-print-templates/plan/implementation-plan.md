# Implementation Plan

- task_name: v0.5-document-print-templates
- generated_at: 2026-03-23T18:55:00+08:00

## Goal

- 为采购、销售、退货、盘点、调整详情页新增统一的浏览器打印预览模板。
- 保持当前页面结构不变，只在详情操作区补充打印能力。

## Scope

- 新增打印预览 HTML 生成器与打开逻辑。
- 在 `DocumentDetail` 中新增打印按钮入口。
- 为六类单据详情接入打印配置。
- 增加单测和浏览器弹窗回归。

## Steps

1. 编写统一打印预览模块。
2. 扩展 `DocumentDetail` 支持打印按钮。
3. 在采购、销售、退货、盘点、调整详情页接入打印动作。
4. 增加 Vitest 和 Playwright 回归。
5. 更新提审材料并执行 `make verify`。

## Risks

- 浏览器弹窗和打印流程很容易被 `window.open` 细节影响。
- 若直接调起 `window.print()`，自动化回归会变得不稳定。
- 六类单据都接打印时，需要避免每种单据复制一套模板。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除打印模块和详情页打印按钮。
- 文档回滚：从提审材料中移除打印模板相关表述。

## Verification Plan

- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
