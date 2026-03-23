# Implementation Brief: v0.5-party-import

- generated_at: 2026-03-23T21:25:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户连续要求“继续”，当前阶段继续补齐主数据迁移链中的供应商 / 客户批量导入。
- notes:
  - 商品导入已落地。
  - 主数据页已有供应商和客户维护入口，但仍依赖手工录入。
  - 这轮目标是让供应商和客户也支持 `.csv` / `.xlsx` 批量导入。
- scope_hint:
  - 后端：`backend/internal/interfaces/rest/controllers/master_data_import.go`、主数据路由
  - 前端：`ui/src/api.ts`、`ui/src/workspace/hooks/useMasterDataWorkspace.ts`、`ui/src/workspace/pages.tsx`
  - 验证：控制器测试、Hook 测试、页面测试、浏览器上传回归
