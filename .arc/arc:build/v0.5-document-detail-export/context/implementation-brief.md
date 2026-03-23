# Implementation Brief: v0.5-document-detail-export

- generated_at: 2026-03-23T20:10:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户连续要求“继续”，当前阶段继续兑现 `docs/roadmap.md` 里的“单据导出”条目。
- notes:
  - CloudPSI 已具备结算导出、经营报表导出、库存导出和打印预览。
  - 六类单据详情页已经具备稳定的数据结构和浏览器回归。
  - 这轮目标是补齐采购、销售、退货、盘点、调整的 Excel 明细导出。
- scope_hint:
  - 后端：`backend/internal/interfaces/rest/controllers/document_export*.go`、相关路由
  - 前端：`ui/src/api.ts`、`ui/src/App.tsx`、`ui/src/workspace/components.tsx`、`ui/src/workspace/pages.tsx`
  - 验证：控制器测试、浏览器下载回归、提审材料同步
