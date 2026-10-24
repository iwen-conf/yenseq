# YS-EX-015 · SQLite/PostgreSQL 实际支持矩阵与迁移兼容验证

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
