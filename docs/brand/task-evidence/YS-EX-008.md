# YS-EX-008 · 执行证据

状态：`REVIEW / PARTIAL`

## 已通过

- `red-001`：20 个并发审批在旧实现中产生 20 条库存流水，确认状态预检与写入之间存在竞态。
- `red-004`：采购创建同 key 重放生成第二张单，换 payload 未冲突。
- `TestPurchaseConcurrentApprovePostsOnce`：状态 CAS 后库存只增加一次、采购流水只写一次。
- `TestPurchaseStaleCancelCannotUndoApproval`：旧快照作废不能覆盖已完成采购。
- `TestCreateDraftReplaysByIdempotencyKey`：同用户同 key 同 payload 返回原单，草稿不写库存或应付。
- `TestCreateDraftRejectsIdempotencyKeyReuse`：同 key 换 payload 返回 `IDEMPOTENCY_KEY_REUSED`。
- `TestCreatePurchaseInboundHTTPReplaysByIdempotencyKey`：真实 Controller HTTP 入口两次请求只创建一张原单。
- `TestApprovePurchaseInboundHTTPReplaysActionResponse`：审核请求用同一动作 key 重放时返回原单，未重复执行副作用。
- `TestPurchaseApproveRollsBackMovementAndActionRecordOnFailure`：库存写入后注入失败时，采购状态、库存、应付和审核动作记录一并回滚。
- `TestMultiLineTaxRoundingAndPartialPurchaseReturnReconcilesSource`：两 SKU 同时覆盖未税/含税税率舍入、原单总额、部分退货来源行关联、退货库存流水和应收台账。

## 实现边界

- 采购创建通过 `(created_by, idempotency_key)` 持久唯一索引保存请求指纹；SQLite 使用 AutoMigrate，PostgreSQL 使用 `000010` 迁移。
- HTTP 创建要求 `Idempotency-Key`；内部桥接调用仍可省略 key，避免破坏既有 usecase 调用方。
- HTTP 提交、审批、作废要求 `Idempotency-Key`，动作 key 与用户、单据、动作和请求指纹持久绑定；同 key 重试返回原单，换动作或请求返回 `IDEMPOTENCY_KEY_REUSED`。
- 提交、审批、作废通过同事务内状态 CAS 保护副作用；副作用失败时动作记录随事务回滚。
- 前端采购创建白名单和 Playwright 采购 helper 已补 key；小程序写请求已有统一 key 注入。

## 未运行 / 残留风险

- 生产 PostgreSQL 主版本未知，测试 PG18.6 不能声明与生产一致；完整 G0–G31、死锁/序列化恢复、COMMIT 结果未知和 backup/restore 未验。早期 `.31` SSH 超时及初次 PG 失败日志作为历史保留；后续已获授权并完成 `.60` 专用测试库的采购专项，见下文。
- 真实 TCP 代理断线注入：`NOT_RUN`；本轮通过 Playwright 在服务端提交后丢弃浏览器响应，证明客户端对无响应错误的处理，但不等价于物理网络故障验收。
- 跨刷新/离开页面恢复：`NOT_RUN`；当前 intent key 仅保存在 hook ref，结果未知时刷新或换内容可能产生新建单意图，需先查询原单。
- 其他 `salesoutbound`、`salesreturn`、`purchasereturn`、`stockcount`、`stockadjust` 仍有相同的事务外状态预检，留给后续任务。

## 复验记录（2026-10-25）

- SQLite：`go test ./... -count=1`、采购入库/采购退货/Controller 竞态 `go test -race`、`go vet ./...` 均通过。
- Web：`npm run lint`（0 errors）、`npm test`（10 suites / 37 tests）、`npm run typecheck`、`npm run build` 均通过。
- Web 安装条件：无 lockfile；普通安装因 `@zxing/browser` / `@zxing/library` peer 冲突失败。本次使用 `--legacy-peer-deps` 安装既有依赖，并临时补装 `@testing-library/dom@10.4.2`（`--no-save`）。未修改依赖清单，干净环境安装的可复现性尚未解决。
- 客户端请求：`npx playwright test e2e/capture.spec.ts --project chromium` 通过（真实 HTTP + SQLite 文件数据库）；采购相关 smoke 用例当前 13 项均为仓库已有 `skip` 占位，未将其计为通过。
- 严格门禁：`gate.sh check --task purchase-posting-integrity --strict --require-red` 为 `0 FAIL`；SQLFluff 因仓库未配置 SQL 方言保持 `NOT_RUN`。
- UI 增加 `.prettierrc.json` 对齐现有无分号、单引号风格；只格式化三个已有改动的 UI 文件。
- 上述通用 UI 测试与截图不替代采购幂等冲突、TCP 断线及客户端未知结果恢复的专项验收；任务继续保持 `REVIEW / PARTIAL`。

## 客户端恢复补验（2026-10-25）

- 基础提交：`9622e650423cc6d9c58422af6071e69517cf08c0`；分支 `task/YS-EX-008`，本轮为未提交改动。复验者：Codex 自动执行，尚无独立人工复验。
- 根因：共享 Axios 客户端只处理 401；采购 mutation 每次调用重新生成 key，导致服务器已提交但响应丢失后，再次点击可能创建第二张单。
- RED：`.arc/artifacts/purchase-response-recovery/red/red-001.json`，真实 React Query hook + Axios 边界测试 10 项中 5 项断言失败，证明无响应错误未恢复。
- 修复：仅采购创建/提交/审核/作废且携带 key 的 POST，在无 HTTP 响应的网络错误/超时后自动重试一次，复用原请求；当前页面同内容手动重试保留 key，成功或变更输入后开始新意图。HTTP 409/500、主动取消、GET 和其他单据不重试。
- GREEN：`cd ui && npm test`，11 suites / 51 tests 通过（含 14 项恢复专项）；`npm run typecheck`、`npm run build`、`npm run lint` 通过，lint 为 0 errors / 19 既有 warnings。
- 真实入口：`cd ui && npx playwright test e2e/purchase-recovery.spec.ts --project chromium`，1 passed。fixture 为隔离 `/tmp/cloudpsi-e2e.db`，bootstrap 测试 owner，采购期初 10 件，再采购 5 件 × 1000 分；随机供应商/SKU 避免测试互相污染。
- 故障：`route.fetch()` 等待后端真实提交，再 `route.abort('connectionreset')` 丢弃浏览器响应；创建连续两次失败后显示网络错误，用户原内容重试第 3 次成功，三次 key 相同。其余动作自动恢复，同 key 换 payload 通过真实 API 返回 `409 / IDEMPOTENCY_KEY_REUSED`，成功后新草稿 key 不同。
- 独立只读 SQL：库存 `15`；目标采购库存流水 `1`、应付 `1`、金额 `5000` 分；创建/提交/审核审计各一次（合计 `3`）。另建草稿作废后状态 `CANCELED`、库存流水/应付均 `0`、作废审计 `1`；供应商名下共 `3` 张单（期初、目标采购、作废草稿）。输出摘录：`.arc/artifacts/purchase-response-recovery/logs/browser-recovery.txt`。
- 回滚：客户端改动不增加数据结构，可回退到此前 Web 代码，服务端持久 key 与 CAS 仍须保留；回退后响应未知的创建请求应先查原单，不能盲目新建。后端 `000010` 后续已在授权 PG18.6 专用测试库完成 down/up 与旧数据/索引检查；这不授权生产回滚，也不证明备份恢复。
- 观测：通过 `Idempotency-Key` 对比失败请求与重试请求，并检查已有单号、`IDEMPOTENCY_KEY_REUSED`、库存来源、应付来源和审计次数；连续失败必须保留错误提示。
- 本阶段不升级依赖；前述临时本地依赖与无 lockfile 的安装可复现性缺口仍保留。任务继续 `REVIEW / PARTIAL`。
- 严格门禁：恢复阶段 `.arc/artifacts/purchase-response-recovery/reports/gate-20261025T040819Z.txt` 为 `0 FAIL / 0 NOT_RUN / 1 WARN`；整体 `.arc/artifacts/purchase-posting-integrity/reports/gate-20261025T040846Z.txt` 为 `0 FAIL / 1 NOT_RUN / 2 WARN`。SQLFluff 缺 SQL 方言配置保持 `NOT_RUN`；RED 后变更已核对为新增覆盖/cleanup/key header/格式化，未弱化断言。33 文件作用域包括前序持久幂等实现、合同和生成的索引日志；`git diff --check` 通过。

## PostgreSQL 与 SQL 故障矩阵补验（2026-10-25）

- 授权范围：用户明确“60去自己测试”；仅 `.60` 新建的任务自有 rootless Podman 4.9.3 容器，镜像 PostgreSQL 18.6，远程 loopback `127.0.0.1:25471`，库 `yenseq_ys008_test`。按测试隔离 schema，不接触生产或共享业务数据。Go 1.27.3 由 mise 管理；源码为上述基础提交加本工作树候选。生产 PG 主版本尚未确认。
- 当前 GREEN：`.arc/artifacts/purchase-postgres/logs/green-both-constraints.txt` 全 PASS，覆盖 `TestPostgresWarehouseConcurrentInitialization` default/by-ID 两读屏障、`TestPostgresPurchaseConcurrentCreateAndApprove` 的20并发创建与审批，以及 `TestPostgresPurchaseSQLFaultsRollbackAndRetry` 在 stock_movements / settlement_ledgers / audit_logs 三处真实 PG 触发器失败后的整事务回滚与同 key 恢复。独立 SQL 核对库存15、目标来源1条、CNY/PAYABLE 5000分1条及动作/审计次数。
- 迁移：`TestPostgresPurchaseIdempotencyMigrationRoundTrip` 对 `000010` down/up 每步核对原采购5000分/1明细行，恢复后验证 nullable key / 空 fingerprint 与3个索引；`TestApplyProjectMigrationsUpAndDown` 全10迁移往返和 repository suite 同一 GREEN 日志通过。不是生产 down 或备份恢复演练。
- 根因与修复：repository `isNoRows` 原先只认 pgx ErrNoRows，而 adapter 可归一化为 sql.ErrNoRows；现用 `errors.Is` 同时识别两者及包装错误，其他错误仍抛出。两处 shared Ensure 原 SELECT-INSERT 在 PG 初始化竞态触发唯一冲突并中止事务，现 `ON CONFLICT DO NOTHING` 同时覆盖 id/name 两个唯一约束并强制重读，未匹配身份仍失败。完整迁移回滚还暴露缺少 `000008` down，补齐后保留原“迁移记录归零”断言，并将实际迁移数6→10增强；回滚000008会删除外部身份绑定，生产执行须另有备份与受控回滚计划。
- RED 历史：`.arc/artifacts/postgres-empty-result/red/`、`postgres-default-warehouse/red/`、`postgres-migration-rollback/red/` 及 `purchase-postgres/logs/existing-integration.txt`、`purchase-integration.txt` 保留，不以最终 GREEN 覆盖失败事实。迁移数6与实际10不符是旧测试观测缺陷；缺 down 是独立迁移缺陷。
- SQLite：`sql_fault_test.go` 共8场景（审批4、提交/作废3、创建1）；`.arc/artifacts/purchase-fault-matrix/logs/sql-faults.txt` 通过。每次真实触发器错误、状态/库存/应付/审计/key 无部分写入，撤销故障后同 key 恢复；临时工作树移除事务的 `logs/sensitivity-no-transaction.txt` 在目标状态和副作用断言处失败，正常候选通过。早期 observer 错误日志保留，不能当作产品 RED。
- race：`.arc/artifacts/purchase-postgres/logs/race-current.txt` 的采购入库/shared/Controller 全 PASS；它不证明数据库死锁或所有其他单据可靠性。
- 门禁：仓库初始化 `postgres-default-warehouse/reports/gate-20261025T043858Z.txt`（strict）及迁移 `postgres-migration-rollback/reports/gate-20261025T043950Z.txt`（affected）均为 `0 FAIL / 1 NOT_RUN / 1 WARN`。SQLFluff 未安装且无方言配置，SQL lint 保持 NOT_RUN；WARN 为生成截图及同轮其他修复引起的作用域扩大。截图后来从原 tar 恢复，不改写历史 gate。两份 gate 均不代表 PG G0–G31 完整放行。
- Web 当前复验：`.arc/artifacts/web-regression/logs/unit-current.txt` 11 suites/51 tests、`typecheck-current.txt` 与 `lint-current.txt`（0错误/19 warnings）通过。旧selector/locator修复完成；生产构建E2E为34 passed / 38 skipped / 0 failed，3项DEV sandbox测试在开发模式通过。38项历史skip保持NOT_RUN。采购恢复专项的既有 PASS 保持其原范围。
- 部署边界：懒猫0.5.5私有升级已完成；安装及实机验证范围、用户授权和回滚限制见下文。当前任务仍为 REVIEW / PARTIAL，不构成完整可靠性或商店发布批准。


## 私有部署收尾（2026-10-25）

- 用户已授权0.5.5超限包的本次私有安装，并授权仅恢复指定inactive OIDC账号；账号恢复有审计，实际OIDC登录进入已登录页。
- 0.5.5 LPK为53,849,088 bytes，无内嵌镜像；实机backend摘要与包内一致，重启后版本0.5.5 / Status_Running / healthy。包摘要、备份与安装命令见[验收报告](../../../.arc/artifacts/lazycat-upgrade/reports/verify.md)。
- 实机38页导航通过；创建并作废标注测试单PI-20261025-D42B，重启后保留，创建/作废审计各1条。采购数6→7，库存流水1→1，应付台账1→1，SQLite quick_check=ok。懒猫云盘实际保存并读回7256字节Excel，ZIP完整且含预期单号。
- 最终Web：生产构建34 passed / 38 skipped / 0 failed（`.arc/artifacts/web-regression/logs/production-journeys.txt`）；3项DEV-only sandbox测试另在开发模式通过。临时预览配置归档，ui目录已清理，生成截图恢复原tar。既有skip不作成功声明。
- 初始0.5.4暂停态被CLI `project start --release`自动构建安装为本地0.5.1，已披露；后续明确安装0.5.5修正。没有原0.5.4包，不能承诺一键回滚。备份是0.5.5安装前、意外0.5.1安装后的数据，仓外解包SQLite检查通过，未作整机恢复或PG恢复验收。
- 实机验收不改变跨刷新恢复、物理TCP故障、COMMIT未知、其他单据可靠性、完整PG发布资格等NOT_RUN。任务保持REVIEW / PARTIAL；未Git提交/推送或提审商店。
