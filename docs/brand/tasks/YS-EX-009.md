# YS-EX-009 · 销售并发缺货保护与重复扣库存治理

> 阶段：R1/W3；优先级：P0；建议责任：销售/库存后端+QA；初估：L；**状态：PLANNED / NOT_RUN**。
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

- [ ] 两个不同订单竞争最后 1 件，至多一个合法过账成功，不出现 -1 库存。
- [ ] 同一出库操作 20 次重放不重复扣库存或生成应收。
- [ ] 部分退货、完全退货、不同仓/门店独立出库和禁用商品边界正确。
- [ ] 事务 commit 后 HTTP 超时，客户端能够读取原业务结果，不误新建一单。

## 完成判定

- [ ] 在受支持 SQLite、PostgreSQL 目标环境中完成并发证据；不支持的驱动明确标注。
- [ ] 库存 Oracle、应收和审计不变量在正常/竞争路径均保持。
- [ ] 用户可理解缺货冲突并安全恢复；不引入全局序列化队列。

## 输出物与兼容决策

- 销售库存竞争可复现脚本、库存状态锁/版本 ADR、源码修复及回归报告。

**注意**：不把并发测试固定次数通过等同于形式化绝对证明；需结合唯一约束和事务原子性复核。

> 所有实际结果必须注明 commit、DB 驱动/版本、fixture、断言与日志/SQL 证据、复测人、回滚方案。仅有实现代码或本文档不等于完成。
