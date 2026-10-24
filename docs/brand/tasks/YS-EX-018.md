# YS-EX-018 · 批量导入预检、字段映射、重复修复和可恢复导入

## 0. 直接执行（不要再提常规确认问题）

> 按 [执行手册](../17-no-questions-execution-handbook.md) 用独立 `task/YS-EX-018` 分支和隔离样本。源码已有功能就补最小缺口，不重复实现。

1. 执行 `rg -n 'Import|Preview|Product|Supplier|Customer' backend/internal/usecase/masterdata backend/internal/interface/restful/router/routes/master_data.go ui/src/features/master-data` 查现有导入入口。
2. 制作可提交的 30 商品+10 客户样本（含同名不同规格、重复条码、空 SKU、前导0码、非法单价）作为固定 fixture。
3. 先实现/补齐 preview 返回行号、字段、错误码、重复候选、批次哈希；用户明确选择跳过/修正/合法更新后才 commit。
4. commit 失败不能出现无说明的半导入；按 batch_id 查原批次状态，重复提交不新建重复商品。
5. Web 在页面显示成功/失败行统计，可下载错误行，并追加单元/E2E。

**执行回归：**
```bash
(cd backend && go test ./internal/usecase/masterdata -count=1)
(cd ui && npm run typecheck && npm test && npm run build)
```

**通过时必须看见：** 用户看到每行失败原因并可修复重导，重复提交安全，不能静默合并不同商品。

**异常流程：** 文件改名 `git ls-files | rg '关键方法名'`；发现线上业务规则与默认值冲突，先保留现状并以 ADR+负例交付可做部分，规则签收阻断保持 BLOCKED，不擅自破坏数据。测试未实际运行标 NOT_RUN。

**提交材料：** PR、现状/RED 和 GREEN 日志、DTO/数据迁移/回滚、前端提示（适用时）、真实 DB 断言与独立复验人。

---

> 版本/阶段：R2/W6–W7 · 优先级：P1 · 建议负责岗位：主数据 BE+Web · 粗估：L · 状态：**PLANNED（未编码/未验）**
> 依赖：YS-EX-017。索引：[任务台账](../16-execution-task-register.md) / [体验方案](../13-onboarding-and-experience-plan.md)。

## 业务场景与现状

商品/客户/供应商导入模板和 UI 历史已有。本任务补业务数据预检、重复建议、失败行报告与导入事务语义，而非再造一个上传按钮。

## 核查和代码落点（路径待分配 PR 时复核）

- [`backend/internal/usecase/masterdata/main.go`](../../../backend/internal/usecase/masterdata/main.go)
- [`ui/src/features/master-data/products/pages/products-page.tsx`](../../../ui/src/features/master-data/products/pages/products-page.tsx)
- [`ui/src/features/master-data`](../../../ui/src/features/master-data)
- [`backend/internal/interface/restful/router/routes/master_data.go`](../../../backend/internal/interface/restful/router/routes/master_data.go)

## 分步工作（建议每项形成可审的 PR）

1. 从现有导入 Controller/Repository 核实 CSV/XLSX 解码、边界、批次 ID、字段映射和错误行导出已有行为，列缺口矩阵。
2. 定义两阶段：preview（文件哈希/列映射/行号/校验错误/重复候选/本次可执行条数）→ commit（同批次数据/映射版本原子或清晰分批写入）。
3. 补错误分类：必填缺失、前导零条码被数字化、负价格/数量、名称/SKU 冲突、无效税率、公式注入及列编码异常。
4. 操作员明确决定重复项跳过/更新/单独新建，更新必须检查旧引用和权限；失败行修复导出保留行号/源位置。
5. 网络超时提交时按 import_batch_id 查询批次效果，不能重复插入；大文件可取消/限流并报告进度。

## 测试与失败分支

- [ ] 30 商品含名称/SKU/条码冲突；10 客户含重复手机号或名称，能 preview 并追到每行。
- [ ] 相同文件重复导入或两浏览器并发提交不无声生成双商品。
- [ ] 恶意/空白/乱码/超大 Excel 与公式导出安全，权限不足的角色不能执行导入。
- [ ] 导入失败后数据库未出现未标识的半成功，重试和修复文件可靠。

## 可操作的验收标准

- [ ] 真实试点样本可预览→按行修复→执行→回查，每行结果一致。
- [ ] 旧模板和旧导入 API 的兼容性有记录（或明确迁移），错误码前后端一致。
- [ ] 批次提交有审计、来源及可重算数量。

## 必须交付 / 暂不覆盖

- 预检 DTO/API 合同、导入批次/异常恢复实现、测试样本与 UI 截图。

**变更/兼容风险**：批次事务和大文件写入避免长期锁；客户数据只在授权范围处理。

**不做**：自动从外部 ERP 直接无授权抓取历史、自动智能合并客户。

> 完成状态必须附当前提交 SHA、隔离/目标 DB、用户角色、前后端版本、测试样本、实际结果、异常恢复录像或日志、迁移回滚和独立复验人；完成任务卡≠功能已实现。
