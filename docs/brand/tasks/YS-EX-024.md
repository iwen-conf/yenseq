# YS-EX-024 · 库存余额、流水、来源单据和合法纠错链路

## 0. 照着执行

1. 先读 [统一手册](../17-no-questions-execution-handbook.md)，建立任务分支并使用临时数据库。
2. 查库存与盘点来源：`rg -n 'StockMovement|StockCount|Adjust' backend/internal/usecase/inventory backend/internal/usecase/stockcount backend/internal/usecase/stockadjust`。
3. 编写样本：账面100件、实物97件，应有差异-3。追加并发出库2件场景。
4. 补后端差异来源查询及合法更正，前端按库存→流水→来源单据展示，并记录权限与错误提示。
5. 执行 `cd backend && go test ./internal/usecase/inventory ./internal/usecase/stockcount ./internal/usecase/stockadjust -count=1`，然后回根目录执行 `cd ui && npm run typecheck && npm test`。
6. 只有余额和来源正确、异常可恢复、测试有实际日志才能提交。未执行的部分标 NOT_RUN。

---

> 版本/阶段：R2/W9 · 优先级：P1 · 建议负责岗位：库存 BE+Web · 粗估：L · 状态：**PLANNED（未编码/未验）**
> 依赖：YS-EX-007、009。索引：[任务台账](../16-execution-task-register.md) / [体验方案](../13-onboarding-and-experience-plan.md)。

## 业务场景与现状

当前库存服务和流水模型存在，但仓管是否能快速“看余额→找来源→解释差异→合法调整”缺当前用户研究证据。

## 核查和代码落点（路径待分配 PR 时复核）

- [`backend/internal/usecase/inventory/main.go`](../../../backend/internal/usecase/inventory/main.go)
- [`backend/internal/domain/entities/stock_movement.go`](../../../backend/internal/domain/entities/stock_movement.go)
- [`ui/src/features/inventory`](../../../ui/src/features/inventory)
- [`backend/internal/usecase/stockcount/main.go`](../../../backend/internal/usecase/stockcount/main.go)
- [`backend/internal/usecase/stockadjust/main.go`](../../../backend/internal/usecase/stockadjust/main.go)

## 分步工作（建议每项形成可审的 PR）

1. 将库存列表基于 SKU×仓库查询并提供明确计量单位、更新时间、低库存阈值，明确查询范围。
2. 流水按发生时间、来源类型/单据 ID、数量变化、经授权操作者展示，提供单据详情深链与审计回看。
3. 定义盘点差异比较的截止时点/版本与修改权限，填写实点量、差异原因与留证附件后生成新调整单。
4. 明确历史流水更正只能创建新的合法业务操作/冲正，不能删除原单或直接写余额。
5. 用 20 个 SKU×仓库抽样核对 UI 展示与 YS-EX-007 独立 Oracle，并在不同角色/门店权限下验证可见性。

## 测试与失败分支

- [ ] 库存100实盘97，调整后余额97，有 -3 来源及审核记录，原流水未删除。
- [ ] 盘点过程中并发出库2，系统按冲突/重算策略处理，绝不误改成错误余额。
- [ ] 单据撤销/退货/调拨的流水可逐条进入正确来源和合法仓库。
- [ ] 列表、详情、导出不可越权看另一门店库存与人员信息。

## 可操作的验收标准

- [ ] 仓管能在两分钟内找到指定差异来源并按正常流程申请调整。
- [ ] 历史业务来源与当前余额100%可由 fixture 重算，不依赖前端单独缓存。
- [ ] 无数据/无权限/网络错误/冲突都有业务提示与下一步恢复操作。

## 必须交付 / 暂不覆盖

- 库存页面升级、后台查询/更正接口合同、可重算 E2E 与角色体验报告。

**变更/兼容风险**：展示每次变动的单位和成本口径需与后端原事实一致，不计算未经定义的毛利。

**不做**：全仓高级预测补货、批次效期追溯。

> 完成状态必须附当前提交 SHA、隔离/目标 DB、用户角色、前后端版本、测试样本、实际结果、异常恢复录像或日志、迁移回滚和独立复验人；完成任务卡≠功能已实现。
