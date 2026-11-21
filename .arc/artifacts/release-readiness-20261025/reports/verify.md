# 上线资格复核 · 2026-10-25

结论：**NO-GO，不可正式上线或作为可处理真实账务的商店版本发布。**

## 候选和环境

- 主仓：`/Users/iluwen/Documents/Code/iwenconf/yenseq`，main，基线 `9622e650423cc6d9c58422af6071e69517cf08c0`；另有未合入任务工作区。
- 实测工作区：`/Users/iluwen/Documents/Code/iwenconf/yenseq-YS-EX-008/backend`，相同基线加未提交改动。
- Go 1.27.3 darwin/arm64；测试使用既有临时 SQLite fixture，无线上数据库写入。未启动本机 PostgreSQL、容器或执行 Rust 编译。
- salesoutbound/main.go 在主仓和008工作区 SHA256 相同：`a4531bf9ac7108ec38b3ded57ef5dda7120acd7829e30f0cdaf059d00df3eb20`。
- salesoutbound/concurrency_test.go SHA256：`23ecef28b036fd0dfc6aa70ce1541a8e5aab2e31ea23120eb867a904837cda47`。
- 本轮只评估上线资格。未修改源码、测试、配置；未提交、推送、部署或上架。

## 本轮证据

命令：`go test ./internal/usecase/salesoutbound -run 'TestSalesConcurrentApprovePostsOnce|TestSalesStaleActionsCannotUndoApproval|TestSalesDuplicateProductLinesCannotOversell' -count=1 -v`。
同一候选运行两次均 exit 1，日志见 ../logs/sales-attempt-1.txt 和 sales-attempt-2.txt。

| 必要业务规则 | 结果 | 观察 |
| --- | --- | --- |
| 同一销售审批最多扣库存一次 | FAIL | 20请求全部成功，产生20条扣库存流水和20条审批审计；40件售1件后剩20，应为39 |
| 旧请求不能改写已完成销售状态 | FAIL | 旧submit覆盖为PENDING_REVIEW；旧cancel覆盖为CANCELED，已有库存及应收副作用仍保留 |
| 单内同商品合计需求不得超过库存 | FAIL | 库存1、同SKU两行各1，审批成功，库存-1，产生2条扣库存流水和应收 |
| 本地候选拒绝匿名改写已有OIDC账号 | PASS（限定） | 认证与Controller两个指定负例执行exit0；仅覆盖本地008候选，不能传递至已安装旧制品 |
| 可辨认的候选包含必要安全补丁 | NOT_RUN / 不满足放行条件 | 补丁未合入main；既有整合报告明确已安装0.5.5不含后续安全补丁 |
| 备份整体验证与兼容回滚 | NOT_RUN | 既有私有部署报告只有SQLite备份副本完整性检查，无整机恢复，缺原0.5.4包 |
| 完整关键业务验收 | NOT_RUN | 既有Web回归38项skip，其他单据/结算、跨刷新结果未知恢复仍未完整验证 |
| PostgreSQL发布资格 | NOT_RUN | 本轮未跑PG；既有PG18.6采购专项不能证明销售跨单并发或全项目完整资格 |

认证命令：`go test ./internal/usecase/auth ./internal/interface/restful/controllers -run 'TestRegisterRejectsExistingOIDCAccountWithoutVerifiedOwnership|TestRegisterHTTPRejectsExistingAccountsWithoutMutation' -count=1`。
日志见 ../logs/auth-targeted.txt。不宣称其他认证、会话撤销或真实OIDC已通过本轮验收。

## 根因与修复交接

- salesoutbound/main.go:208先在事务外读状态；223进入事务后未重新原子认领状态。多个旧快照都能继续创建库存副作用。
- salesoutbound/main.go:235每行检查余额，267才统一写流水；重复SKU行检查同一旧余额，缺合计需求校验。
- Cancel及transition同样使用旧快照整体更新，需要与Approve统一事务内状态条件更新，防止已过账状态回退。
- 最小修复应覆盖销售状态转移、同来源一次生效、重复SKU需求、同仓同SKU跨单竞争及HTTP结果未知重试合同；真实PG跨单并发必须单独验证，SQLite写锁不能代替。
- 回归直接复用本轮3个失败测试；增加两个独立单争最后1件的真实PG屏障测试，独立SQL核对库存、应收与审计。所有扣库存入口须遵守同一库存并发边界。

## 已有部署事实及适用限制

008工作区 `.arc/artifacts/lazycat-upgrade/reports/verify.md` 记录0.5.5已私有安装，OIDC、38页面可达、采购草稿作废、重启持久性与云盘读回通过；这些是历史记录，本轮未重新连接实机。
`docs/brand/task-evidence/YS-EX-001-002-integration.md:11` 明确已安装0.5.5仍是旧制品，安全修复未重新打包部署。
因此既有安装成功及采购专项绿色不能推导正式上线合格。

## 放行前必须完成

1. 修复并复验上述销售错账和状态竞态，验证同单重放与跨单库存竞争。
2. 合并认证/采购等候选，生成唯一版本和摘要的新制品，核对安全补丁实际进入安装包并升级验收。
3. 对首发承诺功能完成权限、库存/往来对账、升级与隔离恢复验证；skip与缺失依赖继续单列，不冒充PASS。

已有私有实例仅宜用于隔离演示/排障。出现重复流水、负库存、异常状态或身份异常时停止相关业务写入、保全审计和数据，再走受控修复；本轮未执行停服、回滚、改账或生产故障注入。

检索：arc-idx版本符合要求，index/daemon已启动；系统ctags不支持所需参数，符号表生成失败。本轮使用arc-idx文本索引和已知路径直接读取，未替换检索引擎、未安装工具。git diff --check 在主仓和008工作区通过。
