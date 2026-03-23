# Implementation Brief: v0.5-product-import

- generated_at: 2026-03-23T20:40:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户连续要求“继续”，当前阶段继续兑现 `docs/roadmap.md` 里的“商品导入”条目。
- notes:
  - CloudPSI 已具备多类 Excel 导出和单据打印预览。
  - 主数据页当前只支持手工维护商品。
  - 这轮目标是让商品主数据支持批量导入，方便接管存量 Excel。
- scope_hint:
  - 后端：`backend/internal/interfaces/rest/controllers/master_data_import*.go`、商品仓库接口、主数据路由
  - 前端：`ui/src/api.ts`、`ui/src/workspace/hooks/useMasterDataWorkspace.ts`、`ui/src/workspace/pages.tsx`
  - 验证：控制器测试、Hook 测试、页面测试、浏览器上传回归
