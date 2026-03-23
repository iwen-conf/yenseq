# Execution Log

## 2026-03-23

- 新增 `SystemSetting` 模型与管理控制台读写接口。
- 新增高级管理控制台页面，支持权限矩阵和预警策略配置。
- 前端工作台权限改为读取“静态最小 RBAC 与控制台矩阵”的交集。
- Dashboard 预警改为读取控制台里的低库存、待审核、超期宽限策略。
- 增加后端 controller 测试、前端 hook / page 测试和 Playwright E2E。
- `make verify` 全量通过。
