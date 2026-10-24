# YS-EX-038 · 多数据库、多实例与托管 SaaS 的可行性裁决

## 0. 按此施工：无须追问常规决策

先执行 [统一手册](../17-no-questions-execution-handbook.md) 的环境自检，在独立 `task/YS-EX-038` 分支处理。本任务属于条件性工作：前置 Gate 不满足时，自动完成离线内容，外部事项保持 BLOCKED。

1. 检查当前是否真的有客户提出多节点/托管服务需求，且单实例 R3 已通过；没有需求时默认停在研究计划态，不建设分布式架构。
2. 运行 `rg -n 'sessions|liveSync|SSE|Database|Postgres' backend/internal/usecase/conversation backend/internal/interface/restful/router/routes/live_sync.go backend/internal/infrastructure/gateways/persistence`，列出进程内和持久状态。
3. 以真实/隔离基线统计 10k/100k 商品、并发请求数、资源/备份开销，给出 A 单机扩容、B PG 单实例、C 多节点、D SaaS 的成本与复杂度对照。
4. 选择默认 A 或 B 直到证据证明不可行；租户隔离、附件、会话、消息和灾备必须单独测试。只产出 ADR 与 PoC，不重写当前线上代码。

**可以立即运行的检查命令：**
```bash
(cd backend && go test ./internal/usecase/conversation ./internal/infrastructure/gateways/persistence/postgres -count=1)
```

**通过标准：** 有可复核的容量拐点、成本与安全裁决；如果未获真实需求/规模证据，明确决定暂不扩展并保留现有单实例模式。

**兜底规则：** 禁止借用其他版本的测试证明，禁止未经批准安装生产制品、签署对客合同或制造客户/平台审批数据；不能真实执行的内容写 NOT_RUN 或 BLOCKED_EXTERNAL。

**应交付：** 任务编号、版本与 commit、源代码或 ADR、测试数据/日志、环境及成本证据、签字/批准人和回滚策略。完成文档本身不构成 DONE。

---

> 阶段：R4/R5 条件性研究 · 优先级：P2 / 条件性任务 · 建议负责人：架构+数据库+安全+运维 · 规模初估：L（研究）/XL（实施需另立案） · 状态：**PLANNED，启动条件未证明达标**
> 前置：真实规模与客户采购需求；现有单实例通过 R3 · [总台账](../16-execution-task-register.md) · [版本路线](../08-product-roadmap.md) · [客户试点](../15-pilot-and-commercial-plan.md)。

## 立项目的与启动条件

当前单实例 SSE liveSync 与对话会话内存态限制明确；persistence 有 SQLite/PG 等路径，但多数据库不等于多节点，更不等于多租户 SaaS。目标是用容量/成本/故障语义决定是否投入，而不是为技术先进而扩容。

**必须满足启动检查**：
- [ ] 客户确实需要跨地域、多租户公有云、多实例高可用或正式 PostgreSQL 支持。
- [ ] 已有单实例可靠性/成本与真数据库数据可比基线；安全 Scope 达标。
- [ ] 有明确愿意支付相应成本的目标客户。

## 当前源码/方案入口

- [`backend/internal/usecase/conversation/main.go`](../../../backend/internal/usecase/conversation/main.go)
- [`backend/internal/interface/restful/router/routes/live_sync.go`](../../../backend/internal/interface/restful/router/routes/live_sync.go)
- [`backend/internal/infrastructure/gateways/persistence`](../../../backend/internal/infrastructure/gateways/persistence)
- [`docs/brand/14-quality-operations-release-plan.md`](../../../docs/brand/14-quality-operations-release-plan.md)
- [`README.md`](../../../README.md)

## 具体实施计划（不允许在本轮直接开工）

1. 采集代表性请求、并发人数、SKU/单据规模、峰值内存、I/O、SSE 会话与附件占用，估算单实例何时真正成为瓶颈。
2. 梳理单实例状态：内存对话、SSE Bus、附件、本地 DB、鉴权缓存，列多实例会丢什么/如何恢复。
3. 提出 A 单实例扩容、B PostgreSQL 单实例、C 多节点+共享存储/事件、D 托管 SaaS 几种方案，比较正确性、租户隔离、成本、恢复和故障半径。
4. 为真正必要的方案做最小压力/故障 PoC，包括租户隔离、消息丢失、会话恢复、幂等和附件共享，明确无法满足的范围。
5. 产出选型 ADR、成本模型和新的工程立项范围；不在本任务直接替换生产数据库架构。

## 风险与测试矩阵

- [ ] 单节点崩溃、跨节点转发和 SSE 重连对于事件重放/业务状态的真实影响可测。
- [ ] 双租户相同外部 ID、跨租户数据访问和批量查询安全测试独立于多门店 scope。
- [ ] 冷启动、迁移/回滚、恢复时间与成本在目标硬件/数据规模上有真实数据。

## 交付与退出标准

- [ ] 比较方案有明确推荐、启动/停止边界、容量拐点和商业证据。
- [ ] 如选择不做分布式，清楚记录单实例 SLA 和部署限制。
- [ ] 如需推进 SaaS，拆独立 P0 安全/数据隔离/计费与运维项目，不偷渡当前任务。

## 限制与决策

过早泛化多租户和多数据库可能让基础版复杂且容易越权，任何 SaaS 架构必须另做安全威胁模型。

**不包含**：本任务直接上线多节点、多活、分布式事务或云托管商业系统。任务完成必须附申请方、预算、人力、commit、实际环境、测试和业务签收材料；未达到启动条件时保持 BLOCKED/PLANNED，不视为缺陷。
