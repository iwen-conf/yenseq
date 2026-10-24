# YS-EX-016 · 数据库及附件完整恢复、旧版升级与候选制品发布门

> 阶段：R1/W5；优先级：P0；建议责任：运维+QA+领域后端；初估：L；**状态：PLANNED / NOT_RUN**。
> 依赖：YS-EX-015；[总台账](../16-execution-task-register.md) · [正确性实施设计](../12-security-data-integrity-plan.md) · [发布质量门](../14-quality-operations-release-plan.md)。

## 目标与现有情况

已有 backup usecase 与发布包基础，但缺当前候选对应的“备份→新实例还原→账实与权限核对”完整证据；`package.yml` 为 0.5.1，历史提交日志主要是 0.5.0。

## 建议读取/修改的位置

- [`backend/internal/usecase/backup/main.go`](../../../backend/internal/usecase/backup/main.go)
- [`backend/internal/infrastructure/gateways/storage`](../../../backend/internal/infrastructure/gateways/storage)
- [`package.yml`](../../../package.yml)
- [`lzc-manifest.yml`](../../../lzc-manifest.yml)
- [`Makefile`](../../../Makefile)
- [`docs/release-prep/submission-log.md`](../../../docs/release-prep/submission-log.md)

> 路径是源码核查入口，不代表全部代码都需要修改，执行前核对 Contract、Repo 以及真实部署版本。

## 详细实施步骤

1. 清点客户数据资产：数据库表、附件目录、系统配置、OIDC/微信密钥引用、文件 ACL 与版本；明确哪些加密/密钥不可直接备份且需重新注入。
2. 设计一致性快照与附件 manifest/hash；在有业务写入时模拟备份，避免 DB 提交和附件快照不在同一恢复点。
3. 从完全新实例执行恢复，不访问原实例共享文件；验证所有附件可检索、登录/权限正常、单据/库存/往来金额重算。
4. 选择旧版本样本在可授权测试环境执行升级；确认 migrate up、旧数据、新二进制/前端、必要 rollback/forward-only 修复的真实路径。
5. 重新打包并记录 commit、构建命令/依赖锁、版本、包 ID、SHA256、目标平台审核记录及实际运行结果；禁止借用旧提审 41 E2E 结果。
6. 为恢复失败、存储不足、迁移失败写 Runbook 和中断推广门禁。

## 强制回归和失败注入

- [ ] 备份后将原实例隔离或停止，在新实例恢复全部功能而非只读备份元数据。
- [ ] 附件缺失/损坏或密钥未配置，系统明确失败并给修复入口。
- [ ] 旧版升级前后 SKU/仓库存货及客户应收可重算且相同。
- [ ] 新部署安装/升级/回滚的健康探针和认证交互可用；制品 hash 与源码一致。

## 完成判定

- [ ] 在目标支持数据库/部署平台完成新实例恢复和回滚演练，RPO/RTO 目标标明是否达标。
- [ ] 版本/包名/构建 commit/平台状态完整对应并经 QA 签字。
- [ ] 恢复/升级问题可以由运维按书面步骤处理，不靠研发临时手动改库。

## 输出物与兼容决策

- 备份清单、恢复脚本/Runbook、脱敏检查和签字表、Release Candidate 证据档案。

**注意**：SQLite/PG 的迁移和恢复方式不同，不要用 PostgreSQL pg_dump 说明替代 SQLite 客户端备份。

> 所有实际结果必须注明 commit、DB 驱动/版本、fixture、断言与日志/SQL 证据、复测人、回滚方案。仅有实现代码或本文档不等于完成。
