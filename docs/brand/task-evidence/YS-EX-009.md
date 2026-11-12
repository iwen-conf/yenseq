# YS-EX-009 · 销售状态与库存并发证据

2026-10-25 · 状态`[/] IN_PROGRESS`。候选：9622e650423cc6d9c58422af6071e69517cf08c0加task/YS-EX-008已存在采购/auth补丁和本轮销售变动。没有提交、推送、部署或改生产数据。**业务裁决FAIL：PG跨单超卖尚未修复，公开发布NO-GO。**

## 原候选与根因

Observed：同单20个并发审批全部成功，20条扣库存和20条审批审计；旧Submit/Cancel覆盖已完成状态；库存1、同SKU两行各1仍可生效。Expected：同单最多一次生效，合法终态不被旧状态快照覆盖，同商品总量不超过库存。

Surface：`ApproveSalesOutbound` HTTP→salesoutbound.Approve→现有TxManager→成本/库存流水/应收/状态/审计。假设H1“事务外快照+事务内无条件Update”与H2“逐行查同一余额、末尾批量扣减”均由当前候选RED确认。

`.arc/artifacts/sales-posting-safety/red/red-002.json`记录exit1/kind assertion，是有效的修复前RED。red-001还包含测试观察器使用错误审计字段resource_id的失败，已改为实际doc_type/doc_id并保留历史记录；不能以观察器错误证明审计守恒失败。修复前有效断言同样证明业务缺陷。

## 已实现及验证

- 在Approve、Cancel、transition三个同类入口的现有事务中，以来源状态谓词更新并检查RowsAffected=1，失败返回既有INVALID_STATUS。没有改变DTO、schema或状态集合。
- 同单按ProductID累计需求，保留合法重复商品的不同行价格及现有成本口径，不用禁止重复行掩盖累计不足。
- 原负例修复后GREEN；新增真实SQLite审计写失败触发器，验证成本、库存、应收、状态一并回滚，移除故障后可再次审批。
- HTTP handler集成测试验证不足库存409 INSUFFICIENT_STOCK、成功200与再次审批409 INVALID_STATUS，原错误合同不变。测试用真实Controller/Usecase/SQLite，手工测试路由，不声称已完成浏览器E2E。
- `go -C backend test ./internal/usecase/salesoutbound ./internal/interface/restful/controllers -run 'TestSales' -count=1`通过；`logs/sales-targeted-final.txt`。未配置DSN时PG测试skip属于NOT_RUN，不能计PASS。
- 本轮用例三轮race通过：`go -C backend test -race ./internal/usecase/salesoutbound ./internal/interface/restful/controllers -run '^TestSales(ConcurrentApprovePostsOnce|StaleActionsCannotUndoApproval|DuplicateProductLinesCannotOversell|DuplicateProductLinesWithinStockKeepSeparatePrices|AuditFailureRollsBackPostingAndCanRetry|ApprovalHTTPRejectsOversellAndReplay)$' -count=3`，日志`logs/sales-race-owned.txt`。
- 首轮严格代码门禁PASS，0 FAIL / 0 NOT_RUN / 1 WARN：`reports/gate-20261025T075730Z.txt`。其全量Go测试/vet/格式与原RED命令通过，只代表默认本地运行范围，不覆盖PG业务FAIL。WARN是原RED后增加用例，原负例断言未弱化。

日志相对`.arc/artifacts/sales-posting-safety/`。最初HTTP测试错误地期待成功code为空，已按现有responses.CodeSuccess对齐后通过，未改生产响应。

## PostgreSQL明确失败

用户已授权`.60`独立测试。远程rootless Podman、已缓存Postgres18.6镜像，新建本任务容器`yenseq-ys009-pg18-test-20261025`，监听服务器回环25472；数据库`yenseq_ys009_test`仅假数据。测试强制数据库名以_test结尾，每次创建sales_test_UUID schema，使用项目10条migration并自动DROP自有schema。Go1.27.3。

真实应用测试`TestSalesPostgresCompetingDocumentsCannotOversell`暂停第一笔销售在读取成本与余额之后、实际库存INSERT之前；第二笔用不同单据/独立事务运行。观察第二笔完成或真实PG锁等待后释放第一笔，不用sleep制造调度假设。

命令为远程候选目录中`POSTGRES_DSN=<隔离库连接> /home/luwen/.local/bin/mise exec -- go test ./internal/usecase/salesoutbound -run TestSalesPostgresCompetingDocumentsCannotOversell -count=1 -v`。

**FAIL**：success=2、stock=-1、movements=2、receivables=2、audits=2，测试退出1，日志`logs/postgres-competing-clean.txt`。这不是mock、不是死锁或超时；两笔实际提交破坏库存不变量。说明H3“现有ReadCommitted事务已足够保护不同单据竞争”被推翻。

首次远程运行`logs/postgres-competing-first.txt`未进入业务：macOS tar元数据生成的._SQL被迁移器误读；这是传输harness故障，不作为产品PG业务证据。用禁用xattrs/mac metadata的源码归档和独立新目录重新传输后才得到上述真实FAIL；没有修改migration来回避问题。

## 共享根因与下一完整修复边界

读→计算→写之间没有warehouse×product保护；PG事务为ReadCommitted。只给销售加锁不能防止其它出库入口并发，也不能纠正锁前算好的成本和盘点差量。

| 路径（backend/internal/usecase/下） | 余额/写入证据 | 处理 |
| --- | --- | --- |
| salesoutbound/main.go | CurrentInventoryMetrics→批量CreateManyWithQuerier；本轮只解决同单状态与累计需求 | 跨单真实FAIL，下一修复必须覆盖 |
| purchasereturn/main.go:217/238/248 | 读余额→负流水→批量写，重复SKU也可能共享旧余额 | 同一共享库存边界，需增加实际负例 |
| stockadjust/main.go:189/208/221 | 负调整先读后写 | 同上 |
| stockcount/main.go:180/185/212 | 用当前余额计算盘点差量后写 | 保护必须早于读，不能只锁INSERT |
| stockdamage/main.go:184/233/244/252 | 无余额检查；CreateMany后更新单据，未统一事务 | 补业务事务及状态一次生效边界 |
| shipment/main.go:251/309/320/343 | 调拨出库CreateMany后更新发运与父单状态 | 同上，真实生效点是Shipment.Ship |
| 采购/销售退货/调拨签收等正向写 | 影响平均成本、盘点基数及同一库存身份 | 必须遵守同一保护协议 |

现有FOR UPDATE只保护商品分类序号，未发现库存共享锁。StockMovement repository的CreateMany用普通pool/DB并逐条INSERT，没有整批原子性。报损与发运的wire当前未注入TxManager。`shared.NewTxQuerier(tx).Dialect()`硬编码Postgres，SQLite事务也报PG；不能据此选择锁SQL。下一阶段先定义锁身份、排序与业务事务合同，复用真实基础querier方言或完善适配器，再逐入口改造并跑跨模块真库矩阵。

此段除销售×销售外为静态边界证据，未冒充各模块都已动态复现。对应007/009/011/013，不另建重复一级任务。独立代理只读核对完整路径，但不等同安全/业务owner签收。

## 其它验收限制与回滚

较宽`-run TestSales -count=3 -race`还触发了未修改的历史`TestSalesOutboundsRespectActorWarehouseScope`内存库复用导致unique单号冲突；在main基线用同一个测试重复三次同样失败，证据`logs/scope-race-baseline.txt`。保留该失败，未改旧测试或断言；本轮新增测试各自关连接、单独race三轮通过。历史fixture隔离问题需独立测试维护，不作为生产已超卖的证据。

未做PG完整G0–G31、COMMIT未知/物理TCP断线、跨刷新恢复、跨模块实际矩阵或完整备份恢复；未独立人工复验。没有schema改动，无数据迁移；回退源码会重新开放本轮已修复的同单问题，不能把旧制品作为安全发布方案。监控既有动作错误与库存负余额/来源重复，不输出凭据；未读取生产观测。

真实PG FAIL优先于本地默认代码门禁PASS，任务不能DONE。Lark的task_base未配置，未猜目标或创建资源；任务状态保留在本地统一台账。实机仍是旧0.5.5，未含本轮代码。

最终严格门禁`reports/gate-20261025T080402Z.txt`退出0：0 FAIL / 0 NOT_RUN / 2 WARN。其一为RED后追加正例/故障测试，原断言未弱化；其二为11项超过初估10项，额外一项是索引daemon.log，其余10项全部是本轮销售源/测试与同步文档。59项其它既有文件摘要无变化，文档链接和git diff --check通过。本地默认门禁不覆盖PG真实FAIL。

收尾：独立PG剩余sales_test_% schema数量为0，随后仅停止本任务容器，inspect状态exited；`logs/postgres-cleanup.txt`。未操作同机其他项目容器。远程候选保留于`/tmp/yenseq-ys009-clean.PD7MBu/backend`供核对，下一轮必须重同步新源码。
