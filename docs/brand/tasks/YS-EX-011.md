# YS-EX-011 · 所有有副作用 REST/小程序接口的幂等覆盖矩阵

## 0. 直接照做：零询问施工单

> 执行前读 [手册](../17-no-questions-execution-handbook.md)，使用隔离数据与分支 `task/YS-EX-011`；不对生产跑故障注入。

**① 查当前实现：**
```bash
rg -n 'Idempotency-Key|IdempotencyKey|idempotency' ui/src/lib/api/idempotency.ts backend/internal/usecase backend/internal/interface/restful/router/routes
```

**② 先写失败测试：** 先生成副作用接口表：采购/销售/退货/盘点/结算/审批/发运/签收各写出 API、业务键、当前服务端去重依据与响应未知恢复路径。

**③ 做最小修复：** 逐接口补缺失的服务端业务意图唯一性与原响应恢复；同 key 同 body 复用结果、同 key 不同 body 冲突；按业务域拆 PR，不能只在前端加按钮锁。

**④ 依次执行并记录真实退出码：**
```bash
(cd backend && go test ./internal/usecase/purchaseinbound ./internal/usecase/salesoutbound ./internal/usecase/settlement ./internal/usecase/workflow ./internal/usecase/shipment -count=1)
(cd ui && npm run typecheck && npm test)
```

**⑤ 正确结果：** 全部 P0 写端点在矩阵中可核对，每条有对应重复/并发测试；HTTP 丢响应后同 key 可查询原操作。

**⑥ 异常默认处理：** 不支持幂等头时先检查自然唯一键与状态机，不凭前端白名单断言后端有漏洞；没有证据的标 NOT_RUN。 文件改名用 `git ls-files | rg 关键词` 查当前调用链，环境缺失记录 NOT_RUN/BLOCKED，不反复追问。

**⑦ 提交**：PR 必须包含当前 SHA、失败及修复前后日志、DB版本、独立 SQL/HTTP 断言、回滚和审阅人；仅修复了代码不标 DONE。

---

> 阶段：R1/W3–W4；优先级：P0；建议责任：接口后端+QA；初估：XL（必须拆为单据/供应链/结算小票）；**状态：PLANNED / NOT_RUN**。
> 依赖：YS-EX-008、009、010；[总台账](../16-execution-task-register.md) · [正确性实施设计](../12-security-data-integrity-plan.md) · [发布质量门](../14-quality-operations-release-plan.md)。

## 目标与现有情况

Web `idempotency.ts` 自动注入白名单没有覆盖所有扩展供应链路径；小程序另有请求注入。前端是否携带 key **不代表**后端有/无幂等，必须逐端点核对持久约束和业务来源。

## 建议读取/修改的位置

- [`ui/src/lib/api/idempotency.ts`](../../../ui/src/lib/api/idempotency.ts)
- [`backend/internal/interface/restful/router/routes/supply_chain.go`](../../../backend/internal/interface/restful/router/routes/supply_chain.go)
- [`backend/internal/interface/restful/router/routes/settlement.go`](../../../backend/internal/interface/restful/router/routes/settlement.go)
- [`miniapp/src/services`](../../../miniapp/src/services)
- [`backend/internal/usecase/shared/settlement.go`](../../../backend/internal/usecase/shared/settlement.go)

> 路径是源码核查入口，不代表全部代码都需要修改，执行前核对 Contract、Repo 以及真实部署版本。

## 详细实施步骤

1. 扫描 Router 的全部 POST/PATCH/DELETE；标注写主数据、库存、往来、审批、附件或外部通知的副作用级别。
2. 逐条从 Controller→Usecase→Repository 查 `Idempotency-Key` 的入口、持久化 scope、唯一约束、状态、响应重放与超时语义。
3. 形成统一矩阵：endpoint、actor/scope、body 摘要、business_intent、危险副作用、重复行为、目标数据库约束、测试案例 ID。
4. 分批优先修采购/销售/结算，再修调拨/发运/审批/盘点；客户端必须重试复用 key，后端保证跨进程生效。
5. 给失败/结果未知的操作提供查询原业务结果的入口/状态；拒绝同 key 不同 body 和过期不受控复用。
6. 生成接口幂等合约校验脚本或维护表，并纳入 CI，避免未来加端点又漏。

## 强制回归和失败注入

- [ ] 同 key 同 body 并发20次只生效一次；同 key 不同 body 返回固定冲突。
- [ ] 网络已提交但 HTTP 丢响应，客户端同 key 取回原业务结果。
- [ ] 换 actor/organization 的 key 不泄露其他组织结果，非法 scope 被拒绝。
- [ ] 审批、发运、收货、报损与收款各至少一个服务端重放场景。

## 完成判定

- [ ] 全部 P0 写路径被枚举、明确支持/不支持及补救责任人，不能留下“未知”而宣称通过。
- [ ] 所有已列正式支持的高风险路径有服务端持久幂等+约束与自动化回归。
- [ ] 前后端错误码、查询恢复路径一致，不出现按钮禁用当幂等。

## 输出物与兼容决策

- 写端点幂等覆盖表、分域 PR/自动化负例、API 合同与失败恢复说明。

**注意**：某些操作不适合单纯用请求 key；自然唯一源约束和状态转移是第二道防线。

> 所有实际结果必须注明 commit、DB 驱动/版本、fixture、断言与日志/SQL 证据、复测人、回滚方案。仅有实现代码或本文档不等于完成。
