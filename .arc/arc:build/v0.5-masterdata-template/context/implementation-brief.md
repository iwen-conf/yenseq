# Implementation Brief: v0.5-masterdata-template

- generated_at: 2026-03-23T22:30:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户连续要求“继续”，当前阶段继续补齐主数据迁移效率中的导入模板下载。
- notes:
  - 主数据三类对象已经支持 `.csv` / `.xlsx` 导入。
  - 当前缺口是业务侧缺少标准模板，落地时仍需要手工整理表头。
  - 这轮目标是补齐商品、供应商、客户导入模板下载。
- scope_hint:
  - 后端：`backend/internal/interfaces/rest/controllers/master_data_template*.go`
  - 前端：`ui/src/api.ts`、`ui/src/App.tsx`、`ui/src/workspace/pages.tsx`
  - 验证：控制器测试、页面测试、浏览器模板下载回归
