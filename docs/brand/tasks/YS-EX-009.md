# YS-EX-009 · 销售并发缺货保护与重复扣库存治理

## 0. 直接照做：零询问施工单

> 执行前读 [手册](../17-no-questions-execution-handbook.md)，使用隔离数据；2026-10-25本票沿用`task/YS-EX-008`整合候选，保留采购与账号安全补丁，避免再制造互不包含的候选。不对生产跑故障注入。

**① 查当前实现：**
```bash
rg -n 'Create|Approve|stock|QtyDelta|available' backend/internal/usecase/salesoutbound backend/internal/usecase/inventory
```

**② 先写失败测试：** W1 SKU-001 库存=1，两个独立销售各要1件；并发 fixture 先测合法成功数和最终库存，再测相同业务键重试20次。

**③ 做最小修复：** 定位唯一出库生效点；不一致时在现有 DB 事务内加入条件扣减/行级并发保护、来源唯一键与状态 CAS，并保留冲突后用户改量或换仓的恢复路径。

**④ 依次执行并记录真实退出码：**
```bash
(cd backend && go test ./internal/usecase/salesoutbound -count=1)
(cd backend && go test ./internal/usecase/salesoutbound -race -count=1)
```

**⑤ 正确结果：** 两个独立单最多一个成功，最终库存0；同一单重放不二次扣库存/应收。

**⑥ 异常默认处理：** 若已有明确允许负库存的业务规则，先出默认“不更改现有规则”的 ADR，测试已声明策略而非私改生产配置。 文件改名用 `git ls-files | rg 关键词` 查当前调用链，环境缺失记录 NOT_RUN/BLOCKED，不反复追问。

**⑦ 提交**：PR 必须包含当前 SHA、失败及修复前后日志、DB版本、独立 SQL/HTTP 断言、回滚和审阅人；仅修复了代码不标 DONE。

---

> 阶段：R1/W3；优先级：P0；建议责任：销售/库存后端+QA；初估：L；**状态：[/] IN_PROGRESS / FAIL（PostgreSQL跨单库存）**。同单状态与重复SKU行修复已整合，本地回归通过；跨单超卖在`.60`独立PG18.6实测失败。[执行证据](../task-evidence/YS-EX-009.md)。未部署，不能标DONE。
> 依赖：YS-EX-007；[总台账](../16-execution-task-register.md) · [正确性实施设计](../12-security-data-integrity-plan.md) · [发布质量门](../14-quality-operations-release-plan.md)。

## 目标与现有情况

销售用例已有业务逻辑和库存流转；并发竞争最后一件库存、先检查后写入的 TOCTOU 风险需在所宣称支持的数据库验证。不能用前端锁按钮或全局 SERIALIZABLE 掩盖业务冲突。

## 建议读取/修改的位置

- [`backend/internal/usecase/salesoutbound/main.go`](../../../backend/internal/usecase/salesoutbound/main.go)
- [`backend/internal/usecase/salesoutbound/service_test.go`](../../../backend/internal/usecase/salesoutbound/service_test.go)
- [`backend/internal/usecase/inventory/main.go`](../../../backend/internal/usecase/inventory/main.go)
- [`backend/internal/domain/entities/stock_movement.go`](../../../backend/internal/domain/entities/stock_movement.go)

> 路径是源码核查入口，不代表全部代码都需要修改，执行前核对 Contract、Repo 以及真实部署版本。

## 详细实施步骤

1. 识别销售单审批/出库真正扣减库存的唯一生效点、单位转换/退货和仓库范围。
2. 为同仓同 SKU 最后 1 件商品构造至少两个不同意图并发出库；区分同 key 重放与两个真实销售单竞争。
3. 核对事务内余额判断、相关行锁/条件写入/版本 CAS 和唯一来源约束；按 SQLite 与 PostgreSQL 分别调整，不强制一种锁机制适用于所有 DB。
4. 实现明确库存冲突错误及恢复流程：重新获取最新可用量，允许合法减量、改仓或取消，不静默降低数量。
5. 和销售应收建立同一业务最终状态合同，失败时不能库存已扣应收未记还返回成功。

## 强制回归和失败注入

2026-10-25：新增`TestSalesConcurrentApprovePostsOnce`、`TestSalesStaleActionsCannotUndoApproval`、`TestSalesDuplicateProductLinesCannotOversell`，原候选RED后修复GREEN；审计SQL故障回滚与重试、合法同SKU多价格、真实HTTP错误合同及本轮测试race三轮通过。`TestSalesPostgresCompetingDocumentsCannotOversell`在独立PG上仍FAIL：success=2、stock=-1、流水/应收/审批审计各2。首个下游工作是共享库存事务保护，不能以本地门禁通过关闭本票。

- [ ] 两个不同订单竞争最后 1 件，至多一个合法过账成功，不出现 -1 库存。
- [ ] 同一出库操作 20 次重放不重复扣库存或生成应收。
- [ ] 部分退货、完全退货、不同仓/门店独立出库和禁用商品边界正确。
- [ ] 事务 commit 后 HTTP 超时，客户端能够读取原业务结果，不误新建一单。

### 下一修复边界（先模型和合同，后实现）

同一warehouse_id×product_id的余额/成本读取、盘点差量计算与库存流水写入需处于相同事务、遵守相同锁顺序。共享保护必须覆盖销售、采购退货、库存调整、盘点、报损、调拨出库及正向入库，不能只给销售加私有锁。报损和发运还需把库存与单据状态原子提交。具体证据及接口局限见执行记录；不以全局SERIALIZABLE、进程内mutex或前端禁用按钮替代数据库保护，不在旧流水行上加锁冒充保护空库存。

当前跨单PG测试用第一个销售在实际写流水前的屏障，等待第二笔完成或`pg_stat_activity`观察到锁后再释放，支持修复后的真实串行化；不得为了绿色移除屏障或削弱SQL守恒断言。该测试仅允许`POSTGRES_DSN`数据库名以`_test`结尾，并使用自动清理的独立schema。

## 完成判定

- [ ] 在受支持 SQLite、PostgreSQL 目标环境中完成并发证据；不支持的驱动明确标注。
- [ ] 库存 Oracle、应收和审计不变量在正常/竞争路径均保持。
- [ ] 用户可理解缺货冲突并安全恢复；不引入全局序列化队列。

## 输出物与兼容决策

- 销售库存竞争可复现脚本、库存状态锁/版本 ADR、源码修复及回归报告。

**注意**：不把并发测试固定次数通过等同于形式化绝对证明；需结合唯一约束和事务原子性复核。

> 所有实际结果必须注明 commit、DB 驱动/版本、fixture、断言与日志/SQL 证据、复测人、回滚方案。仅有实现代码或本文档不等于完成。
