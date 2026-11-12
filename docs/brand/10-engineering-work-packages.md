# 10 · 营序产品路线到工程改造的落地清单

> 2026-10-24 · 提案。这里是产品任务到代码的**建议落点**，不等于源码已修复、测试已执行或接口已经更改。先读取当前 Contract / Repository / Controller / API，若与下述建议不同，以真实代码为准并回写 ADR。
> 源： [07 产品裁决](07-product-strategy-and-gap-decisions.md)、[08 路线图](08-product-roadmap.md)、[09 体验规格](09-core-experience-and-release-gates.md)。

**详细任务入口**：可领的工作包及优先依赖见 [16 · 执行台账](16-execution-task-register.md)；[11 · 16 周计划](11-execution-master-plan-2026Q4-2027Q1.md) 对应优先批次。技术、体验和运营的验收方案分别在 [12](12-security-data-integrity-plan.md)、[13](13-onboarding-and-experience-plan.md)、[14](14-quality-operations-release-plan.md)、[15](15-pilot-and-commercial-plan.md)。本文继续保留代码入口地图，不重复另起任务编号。

## 任务实施规约

每个工作包在实现前必须填好：**需求编号、当前行为、涉及数据的业务不变量、影响文件、外部契约与兼容策略、失败/并发测试、发布/回滚方法、真实验收结果**。不可一口气重写多个业务域，也不可直接拿 PRD 充当当前源码证据。

## A 组：最紧急的安全补丁

| 工作项 / 优先级 | 建议核查/修改的当前代码 | 实施内容（须在隔离环境验证） | 红绿测试 |
| --- | --- | --- | --- |
| A-01 / P0 | [auth/main.go](../../backend/internal/usecase/auth/main.go)、[auth/controller](../../backend/internal/interface/restful/controllers/auth.go)、[auth tests](../../backend/internal/usecase/auth/service_test.go) | 公开 Register 遇到已有账户必须拒绝或走独立已认证绑定；将现有测试的非授权绑定成功行为改成拒绝；补用户本人已验证后的绑定 API/恢复流程。关联 [Issue #1](https://github.com/iwen-conf/cloudpsi/issues/1) | 现有外部身份同邮箱匿名注册不能改 PasswordHash、Nickname，不能获得该用户 token；合法初次注册仍通过 |
| A-02 / P0 | [auth controller](../../backend/internal/interface/restful/controllers/auth.go)、[JWT 服务](../../backend/internal/infrastructure/support/security/jwt_service.go)、[Web auth store](../../ui/src/lib/stores/auth-store.ts) | 持久 refresh session 与轮换/撤销/重放检测；注销/停用/改密需要服务端失效语义；前端调整存储策略和刷新失败交互 | refresh A 成功后再使用 A 不能继续签发；全设备登出和停用真实失效；浏览器多 Tab 与小程序兼容 |
| A-03 / P0 | [auth middleware](../../backend/internal/interface/restful/middlewares/auth.go)、[AI Query](../../backend/internal/usecase/aiquery/main.go)、[Scope middleware](../../backend/internal/interface/restful/middlewares/scope.go) | 审核 URL Query Token 用途和日志暴露，拒绝意外走 URL 带 token 的高敏操作；所有导出、附件、自然语言 SQL 查询范围服务端闭合 | 跨门店/角色/组织 ID 替换的访问和 SQL 查询均被拒绝；合法范围正常 |

**提醒**：这个阶段不要顺手把整套身份体系接入 Authgebra 或改成新的单点登录中心。先保证现有用户升级和撤销行为能独立验收，集成新认证/授权基础设施须另立 ADR。

## B 组：采购、销售、库存与往来一致性

| 工作项 / 优先级 | 主要代码入口 | 建议改变的业务合同 | 最低验收 |
| --- | --- | --- | --- |
| B-01 / P0 | [采购入库](../../backend/internal/usecase/purchaseinbound/)、[销售出库](../../backend/internal/usecase/salesoutbound/)、[库存](../../backend/internal/usecase/inventory/)、[流水模型](../../backend/internal/domain/entities/stock_movement.go) | 明确 SKU × 仓库（含门店 scope）余额与来源流水，审查单据状态、来源唯一性、并发扣减与更正，不依赖进程锁保障数据库事务 | 并发争抢、重复 submit、负库存边界和盘点更正结果可独立重算 |
| B-02 / P0 | [调拨](../../backend/internal/usecase/storetransfer/main.go)、[工作流](../../backend/internal/usecase/workflow/main.go)、[发运](../../backend/internal/usecase/shipment/) | 定义单据创建→workflow.Start、审批→发货、发货→部分收货的一致提交/持久恢复边界。仓储事务、补偿与巡检取舍必须通过 ADR 明示 | 注入失败后无不可恢复单据/任务；重复审批/签收不会重复过账 |
| B-03 / P0 | [前端幂等](../../ui/src/lib/api/idempotency.ts)、[供应链路由](../../backend/internal/interface/restful/router/routes/supply_chain.go)、[结算](../../backend/internal/usecase/settlement/) | 列出所有影响账实的写操作，统一业务意图标识、服务端唯一约束、状态机与恢复原响应；前端重试复用 key，服务端不依赖前端单飞 | 相同业务请求重放/网络未知结果只产生一次有效业务效果 |
| B-04 / P0 | [往来模型](../../backend/internal/domain/entities/settlement_ledger.go)、[结算用例](../../backend/internal/usecase/settlement/) | 记录来源单据、应收/应付、部分核销、冲销、原因与审核；定义人民币分、币种、含税与退款时的金额守恒，不以控制台可见余额代替凭证 | 应收/应付来源唯一，重复收付款安全；抽样能从原单据重算余额 |
| B-05 / P0 | [持久化 SQLite](../../backend/internal/infrastructure/gateways/persistence/sqlite/)、[PostgreSQL 迁移](../../backend/internal/infrastructure/gateways/persistence/postgres/migrations/) | 明确默认支持的单实例数据库/事务隔离级别；跨数据库并发契约测试使用**同样业务不变量**；禁止在未取得迁移证据前承诺任意切换数据库 | 两数据库各自从空库启动、数据迁移、并发故障测试、恢复与回滚具证据 |

如要新增 Unit of Work，应先检查现有 SQLite 的 transaction.go / tx_compat.go 和 PostgreSQL 仓储实现，不要从“业务代码有多次 Create”直接推出必须再造一套全局事务抽象。共享 Contract 需明确业务边界而非通过数据库 Row 泄漏层次。

## C 组：客户开通、商品与录单体验

| 工作项 / 优先级 | 建议代码入口 | 目标改造与关键约束 | 验收 |
| --- | --- | --- | --- |
| C-01 / P1 | [商品模型](../../backend/internal/domain/entities/product.go)、[主数据用例](../../backend/internal/usecase/masterdata/)、[商品 Web](../../ui/src/features/master-data/products/) | 定义主键、SKU、条码、同名不同规格、停用/合并规则；单位/价格与历史引用的兼容迁移。现有 Name 为 unique，SKU/Barcode 只有普通 index，**不应未经业务确认就直接删唯一索引** | 重复 SKU/名称/条码有明确选择，不错合并；旧单据对原商品引用不失效 |
| C-02 / P1 | [主数据用例](../../backend/internal/usecase/masterdata/)、[主数据前端](../../ui/src/features/master-data/) | 导入前预检、重复候选、逐行错误定位、修复模板；期初数据创建为可追溯业务记录而非直接置换余额 | 含 10% 错误行的真实样本可修复并复导，不留半提交差错 |
| C-03 / P1 | [对话用例](../../backend/internal/usecase/conversation/main.go)、[Web 录单](../../ui/src/features/chat/)、[单据页](../../ui/src/features/documents/pages/)、[小程序](../../miniapp/src/) | 表格/扫码/对话共享已定义的业务草稿和服务端校验；明确 draft/save/preview/commit/recovery；跨重启会话能恢复时需界定保留/隐私周期 | 三入口产生相同单据和库存/往来效果；断网/刷新恢复草稿，响应未知不多建单 |
| C-04 / P1 | [看板用例](../../backend/internal/usecase/dashboard/)、[Web dashboard](../../ui/src/features/dashboard/)、[BI](../../backend/internal/usecase/bi/) | 将统计 UI 升级为低库存/逾期应收/待审核等“异常→单据”可下钻任务，明示数据更新时间和范围 | 老板查 3 个问题不求助；值来自可重算账本/流水，而不是仅有图表 |
| C-05 / P1 | [Web 路由](../../ui/src/lib/router.tsx)、[小程序导航](../../miniapp/src/) | 按角色精简导航；老板、仓管、录单员只见与自己动作相关入口；保留现有多门店/资产等合法页面供适配角色使用 | 角色可用性测试、菜单权限负例与深链访问均通过 |

## D 组：发布、数据迁移和商业交付

| 工作项 / 优先级 | 代码/文档入口 | 交付物 | 验收 |
| --- | --- | --- | --- |
| D-01 / P0 | [备份用例](../../backend/internal/usecase/backup/)、[对象/本地存储](../../backend/internal/infrastructure/gateways/storage/) | 数据库/附件/配置备份一致性与密钥恢复说明，异常重试、灾备新实例恢复流程 | 全新隔离实例恢复后库存、往来、附件与用户访问权限一致 |
| D-02 / P0 | [构建脚本](../../Makefile)、[build.sh](../../build.sh)、[构建与历史提审](../release-prep/README.md)、[更名方案](05-rename-migration.md) | commit↔版本↔hash↔环境↔审核证据，升级兼容和旧品牌检索别名 | 能用历史 `dist/` 产物在保留数据情况下升级及回滚，无凭空宣称渠道已批准 |
| D-03 / P1 | [品牌首页](../../README.md)、[文档导航](../README.md)、[产品定位](01-positioning-and-brand.md) | 产品截图来源、售前演示数据许可、客户支持流程、常见问题、试点反馈模板 | 非研发人员按手册完成一次真实交付、升级与客户培训 |
| D-04 / 条件项 | [小程序说明](../../miniapp/README.md) 和 [项目配置](../../miniapp/project.config.json) | 真实 AppID/合法域名/真机、工作台按角色的到货签收或库存移动链路 | 微信上线证据、真机权限/弱网/上传测试全部通过后才宣传为正式产品 |

## 工作包之间的硬依赖

A-01/A-02 → 安全门（R0），B-01/B-02/B-03/B-04/D-01 → 可信经营门（R1）；之后 C-01/C-02 → C-03 → C-04/C-05（R2）；D-02/D-03 + 真实商家试点 → R3。D-04 与完整门店 E2E 是 R4 的门，**不是基础版必须等待的“功能开发完成”**，但若对外宣传小程序，则必须满足该门。

**不要用全局 SERIALIZABLE 或跨网络大事务解决一切并发**；优先按业务行/资源粒度使用原子条件更新、行锁、唯一约束、幂等和状态机，在真实目标数据库验证冲突与回滚。具体隔离等级、锁策略由数据库实验决定，而不是在产品文档中先宣称全部交易绝无冲突。

## 每张工程任务的 Definition of Done

1. **证据**：链接当前源码、需求和失败或不足的客观证据；没有测试结果标 NOT_RUN。
2. **契约**：定义输入/结果/错误码、状态前置条件、数据不变量、权限 scope 和兼容迁移。
3. **测试**：单测 + 两角色负例 + 并发/重试/网络丢响应 + 真数据库集成（涉及状态和账务时）。
4. **体验**：空/成功/失败/冲突/响应未知五种状态至少正确，中文错误可读。
5. **交付**：版本与制品可核验、数据可升级/回滚、配置及秘密不写仓库。
6. **用户价值**：产品负责人附一条可观察的真实用户任务及结果，不能以“PR 合并”替代交付。

**注意：本文不是让研发立刻在所有目录加新模块。** 能够通过纠正状态合同、配置默认与现有功能体验解决的，就不创建额外服务或抽象。
