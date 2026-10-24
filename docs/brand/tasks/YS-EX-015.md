# YS-EX-015 · SQLite/PostgreSQL 实际支持矩阵与迁移兼容验证

## 0. 照此执行：零询问施工步骤

执行前读 [统一手册](../17-no-questions-execution-handbook.md)，在独立 `task/YS-EX-015` 分支及隔离环境工作。

1. 在根目录运行 `find backend/internal/infrastructure/gateways/persistence -maxdepth 3 -type f | head -80`，记录 SQLite、PostgreSQL、MySQL 的实际 Repo/迁移入口。
2. 建立仅测试数据的采购→销售→收款 fixture；SQLite 使用临时数据库；PostgreSQL 使用经授权的隔离库，不能直接使用线上 DSN。
3. 先逐库跑 migration up/重复 up/迁移失败中断，再执行相同的金额、库存、并发和权限测试；生成驱动×场景 PASS/FAIL/NOT_RUN 表。
4. 数据库差异如果影响余额和幂等，优先按当前已支持驱动修复；没有 PG 环境则记录 BLOCKED_EXTERNAL，不把 SQLite 通过写成 PostgreSQL PASS。

**立即执行的既有命令**：
```bash
(cd backend && go test ./internal/infrastructure/gateways/persistence/sqlite ./internal/infrastructure/gateways/persistence/postgres -count=1)
(cd backend && go test ./... -count=1)
```

**PASS**：每个正式支持数据库的事务/唯一性/迁移/恢复测试具真实通过记录；未测驱动明确非正式支持。

**失败/阻断**：记录命令、错误、运行环境和恢复动作；需要外部凭证/真实客户或平台操作时只完成离线部分，标 BLOCKED_EXTERNAL。禁止用文档或历史测试代替实际成功。

**提交**：PR、变更文件、迁移/回滚、RED/GREEN、DB 断言、独立复验人；未运行项目为 NOT_RUN，不能直接 DONE。

---

> 阶段：R1/W5；优先级：P0；建议责任：数据后端+运维；初估：XL（按驱动拆票）；**状态：PLANNED / NOT_RUN**。
> 依赖：YS-EX-008～014；[总台账](../16-execution-task-register.md) · [正确性实施设计](../12-security-data-integrity-plan.md) · [发布质量门](../14-quality-operations-release-plan.md)。

## 目标与现有情况

目录已有 SQLite 和 Postgres Gateway/SQL 迁移以及 MySQL 支路；存在目录不等于发布成熟。本任务明确**哪些驱动经完整合同验证**，防止对外夸大兼容与跨驱动默默错账。

## 建议读取/修改的位置

- [`backend/internal/infrastructure/gateways/persistence/sqlite/connect.go`](../../../backend/internal/infrastructure/gateways/persistence/sqlite/connect.go)
- [`backend/internal/infrastructure/gateways/persistence/sqlite/transaction.go`](../../../backend/internal/infrastructure/gateways/persistence/sqlite/transaction.go)
- [`backend/internal/infrastructure/gateways/persistence/postgres/connect.go`](../../../backend/internal/infrastructure/gateways/persistence/postgres/connect.go)
- [`backend/internal/infrastructure/gateways/persistence/postgres/migrate.go`](../../../backend/internal/infrastructure/gateways/persistence/postgres/migrate.go)
- [`backend/internal/infrastructure/gateways/persistence/mysql`](../../../backend/internal/infrastructure/gateways/persistence/mysql)

> 路径是源码核查入口，不代表全部代码都需要修改，执行前核对 Contract、Repo 以及真实部署版本。

## 详细实施步骤

1. 列出每个驱动启动/DDL/migration/Repo/事务实现覆盖面与当前安装部署使用者，冻结“支持/实验/明确不支持”矩阵。
2. 分别搭建真实 SQLite 文件实例和真实 PostgreSQL 目标版本（隔离 DB），执行从空库迁移、已有版本数据增量迁移与必要的回滚/前滚。
3. 在两个引擎执行同一组采购/销售/结算/审批/权限/并发测试，特别核查锁、唯一索引、外键、金额精度与 upsert 语义。
4. 比较事务失败/超时后数据最终结果、deadlock/busy 分类、重试预算和迁移 checksum；结果不同必须记录产品限制并修复或限定正式支持。
5. 在 10k/100k 行代表性数据上记录索引、延迟、锁等待及资源使用；发现不支持的 SQL 方言不能仅靠 mock 通过。
6. 出具正式驱动支持声明和版本适配/备份恢复计划，并与 016 联动。

## 强制回归和失败注入

- [ ] 全新数据库从0迁移完成且不虚假返回 Ready，重复执行 migrations 幂等。
- [ ] 历史旧版数据升级后账实/附件/权限与旧运行版本兼容。
- [ ] 跨 DB 并发出库、收款、审批及数据 Scope 得出一致的业务判定。
- [ ] 迁移中断/DDL 部分失败可恢复或停止，不允许静默丢表/丢数据。

## 完成判定

- [ ] 每个正式支持驱动有目标版本、测试报告、升级/恢复脚本和运行环境。
- [ ] 无法达标的 MySQL 或 PG 路径只能标实验/未支持，不阻断已通过 SQLite 的合法产品定位。
- [ ] 核心账实不变量没有数据库驱动特化的错账差异。

## 输出物与兼容决策

- 驱动支持与 SQL 功能矩阵、各引擎真库测试、migration 升级/回滚和性能基线。

**注意**：不要将“所有数据库都跑同一接口”作为设计目标导致不必要的抽象；以客户真实部署条件作为取舍。

> 所有实际结果必须注明 commit、DB 驱动/版本、fixture、断言与日志/SQL 证据、复测人、回滚方案。仅有实现代码或本文档不等于完成。
