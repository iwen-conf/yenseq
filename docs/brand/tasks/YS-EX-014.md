# YS-EX-014 · 两组织/门店/仓库及 AI 查询/附件导出的权限负例

> 阶段：R1/W4；优先级：P0；建议责任：安全+后端+QA；初估：L；**状态：PLANNED / NOT_RUN**。
> 依赖：YS-EX-005；[总台账](../16-execution-task-register.md) · [正确性实施设计](../12-security-data-integrity-plan.md) · [发布质量门](../14-quality-operations-release-plan.md)。

## 目标与现有情况

项目存在 Auth/Scope/Authorization Middleware 与 SQL Guard，但具体跨组织、跨门店、附件与导出路径的有效授权边界未在本轮做完全测试；隐藏菜单不构成安全边界。

## 建议读取/修改的位置

- [`backend/internal/interface/restful/middlewares/authorization.go`](../../../backend/internal/interface/restful/middlewares/authorization.go)
- [`backend/internal/interface/restful/middlewares/scope.go`](../../../backend/internal/interface/restful/middlewares/scope.go)
- [`backend/internal/usecase/aiquery/main.go`](../../../backend/internal/usecase/aiquery/main.go)
- [`backend/internal/interface/restful/router/routes/backup.go`](../../../backend/internal/interface/restful/router/routes/backup.go)
- [`backend/internal/interface/restful/router/routes/ai_query.go`](../../../backend/internal/interface/restful/router/routes/ai_query.go)

> 路径是源码核查入口，不代表全部代码都需要修改，执行前核对 Contract、Repo 以及真实部署版本。

## 详细实施步骤

1. 确认是否有 tenant_id/OrgNodeID/StoreID/WarehouseID 区分的资源层级，绘制角色操作矩阵和横向/纵向越权允许表。
2. 构建 A/B 两组织、每组两个门店/仓、owner/store_manager/warehouse_clerk 真实登录 fixture，并把复杂来源单据连接到库存/附件。
3. 扫描 URL Path ID、Query scope、JSON body store_id、导出参数、附件引用与 AI SQL Guard；逐层查服务端资源归属校验。
4. 编写自动化负例，依业务规范在 403/404 间选择不泄露策略，不依赖前端 Role 检测。
5. 对发现的缺口以具体 endpoint 补 scope 查询条件、Repo 约束和必要审计，既测直接 ID 替换也测 join/导出/附件。
6. 在不同角色信息展示中去除不必要敏感字段，日志/AI 请求不暴露其他门店数据。

## 强制回归和失败注入

- [ ] B 门店用户替换 A 单据、库存流水、供应商或附件 ID 不能读写。
- [ ] AI SQL 嵌套 SELECT、JOIN、计数汇总不绕过授权范围或读取敏感列。
- [ ] 导出下载、备份读、审批详情、通知/SSE 在路径和资源层拒绝非法作用域。
- [ ] owner 合法访问本企业范围，权限收紧后旧 token/缓存按既定安全策略失效。

## 完成判定

- [ ] 全路由（至少全部高风险）权限清单与角色×资源负例自动化。
- [ ] 未授权数据永不通过错误提示、空状态、聚合数字或附件泄露。
- [ ] 已有正常角色业务流保持可用；发现缺口均有修复或明确 BLOCKED。

## 输出物与兼容决策

- 资源级授权矩阵与负例 fixture、漏洞修复 PR、审计/敏感字段处理说明。

**注意**：不能以跨组织用例通过推断单企业内跨仓全都安全；两个粒度应分别建测试。

> 所有实际结果必须注明 commit、DB 驱动/版本、fixture、断言与日志/SQL 证据、复测人、回滚方案。仅有实现代码或本文档不等于完成。
