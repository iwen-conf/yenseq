# 17 · 营序「领了就能做」执行手册（对人类和 Coding Agent 均适用）

> 版本：v1.0 · 2026-10-24 · 状态：可操作施工规范，非代码修复/验收通过声明。
> **目标**：执行者打开 [39 张任务卡](tasks/README.md) 后，不必询问产品负责人“下一步怎么做”。每张卡的「0 号施工指令」给定执行顺序、默认选择、代码位置、测试命令、成功/失败动作和提交标准。
> **权限边界**：明确不能在缺乏凭证、第三方批准、法律同意或真实客户授权时“自动替人决定”。这种情况按下文自动转为 BLOCKED、完成可离线做的工作、记录最小的外部阻断条件，而不是反复追问。

## 0. 先执行这一遍（所有任务统一）

使用**已授权访问** `iwen-conf/cloudpsi` 的本地 Git 工作副本。在仓库根目录按顺序运行：

```bash
git status --short
git branch --show-current
git rev-parse --short HEAD
go version
node --version
npm --version
```

默认版本依据：`backend/go.mod` 写 `go 1.25.2`；`ui/package.json` 要求 Node `^20.19.0 || >=22.12.0`。**不要安装 Rosetta 或无必要升级项目依赖。** 环境不满足时先依据项目文件安装兼容版本；不要为了通过测试直接把 `go.mod` / 锁文件版本改掉。

如果 `git status --short` 不为空：**禁止** `git reset --hard`、`git clean -fd`、覆盖他人更改。改用新工作树 `git worktree add ../cloudpsi-YS-EX-NNN -b task/YS-EX-NNN`（先检查分支不存在）；无法安全建立工作树就标 BLOCKED 并记录工作区证据。

如工作区干净：

```bash
git switch main
git pull --ff-only
git switch -c task/YS-EX-NNN
```

其中 `NNN` 替换为三位任务编号（例如 001），不是直接复制字母 N。若分支已存在：`git switch task/YS-EX-NNN`，检查其基础分支和未提交变更；不得覆盖已有工作。**默认不直接提交到 main**，除非仓库主人已明确授权且测试与评审完成。

## 1. 不允许猜测源码；照这个顺序定位

```bash
git ls-files 'backend/internal/usecase/*/*.go' | head -80
rg -n 'func .*Register|func .*Refresh|func .*Logout' backend/internal
rg -n 'IdempotencyKey|txManager.Exec|StockMovement|workflow.Start' backend/internal
rg -n 'auth-store|idempotency|dashboard' ui/src
```

卡片路径若不存在：`git ls-files | rg '关键词|模块名'` 找当前重命名文件；若多个候选，沿实际 Router→Controller→Usecase→Repository 调用链，记录所选路径。**禁止建立空的同名文件来凑路径**。若契约根本不支持任务提出的业务能力，先交一份可执行的最小接口与负例测试，再做实现，不猜外部 API。

## 2. 推荐真实可运行的测试命令（项目来源已核对）

在根目录按代码变化选择，**均为现有包真实命令，不是声称本轮已经运行**：

```bash
# 核心 Go 测试（先小后全）
cd backend
go test ./internal/usecase/auth -count=1
go test ./internal/usecase/purchaseinbound ./internal/usecase/salesoutbound -count=1
go test ./internal/usecase/settlement ./internal/usecase/workflow -count=1
go test ./... -count=1
go vet ./...
cd ..

# Web（需要 ui 依赖已安装）
cd ui
npm ci
npm run typecheck
npm run lint
npm test
npm run build
npm run test:e2e
cd ..

# 小程序（需要 miniapp 依赖已安装）
cd miniapp
npm ci
npm run verify
# 真实微信 AppID/合法域名未配置时，不运行正式发布，不能用 touristappid 冒充通过
cd ..

# 仓库已有组合门：后台测试+Web测试/构建/E2E
make verify
```

**执行策略**：单任务只要改 Go 就至少运行对应用例包、`go test ./...`；改 Web 加 `typecheck/lint/test/build`，高价值流程加 Playwright；改小程序加 `verify`，需要真机则由已授权正式环境验收。真实数据库的并发/故障注入和新实例恢复不能被内存测试代替。没有 `npm ci` 权限/网络时标 `NOT_RUN: deps_unavailable`，不可写绿色 PASS。

## 3. 零询问的决策算法（重要）

依次应用以下规则，而不是遇到 TODO 就停：

1. **安全/数据问题有确定正确答案时，优先安全不变量**：匿名注册不能修改旧账号；无权限不能访问别人的门店数据；同一经济事实不能重复入账；这类不需要产品拍板。
2. **已有成熟实现时，只补缺失负例和运行证据**：不能因为任务卡写“升级”就新建第二套账本、第二个 JWT 或复制审批状态。
3. **多个实现可选但同一数据库内可原子完成时，默认复用已有 TxManager 和事务查询；跨 DB/外部网络才比较 durable outbox**。先用故障测试证明，再决定新增抽象。
4. **商品/会计/时间/定价规则存在不可由代码推出的歧义时，默认保持现有线上数据/接口语义**；先做检测、负例和 ADR 草案，**不猜规则、不破坏性迁移**。任务可以将“分析与兼容设计”子阶段交付完，但完整任务因缺业务签署应标 BLOCKED。
5. **无真实客户、商标查询授权、微信主体/AppID 时**：完成本地可完成的代码、脚本、测试与资料模板；外部签署/客户实测显式 `BLOCKED_EXTERNAL`，禁止编造客户反馈、平台审批或法律结论。
6. **测试失败时**：确定是本次引入的新失败还是基线已有；保存失败命令与简短输出，在本任务作用域内修复；跨边界 P0 单开 Issue 并阻断发布。
7. **旧接口兼容与正确性冲突时**：先保正确、列出兼容升级/会话失效/迁移说明与回滚方案；不能为了让旧客户端成功而恢复漏洞。
8. **超出 10 人日的任务**：按诊断+测试（RED）→最小改动（GREEN）→迁移/端到端（RELEASE）拆为 PR-A/B/C；每个 PR 必须可独立构建，但完整卡不提前 DONE。

## 4. 每张卡必须执行的八步算法

- **S0 自检**：找到源文件、相关接口、Repo、现有测试；记当前 commit 与环境。
- **S1 画事实**：记录当前请求/业务动作、初始数据、期望状态与错误码；不用营销术语。
- **S2 写测试（RED）**：构造至少一个真实会出错的负例。新功能没有失败前置时先写期望测试，不直接大改代码。
- **S3 最小改动**：只改使该测试成功的业务切片；优先强类型、利用现有事务、服务端校验。
- **S4 失败注入**：重复请求、并发、越权、超时、崩溃/事务回滚里选择卡片明确列的必测项。
- **S5 回归**：依上面的 Go/Web/小程序命令执行，失败不能默默忽略。
- **S6 交付验证**：需要数据迁移、备份、真环境或客户使用时必须按卡片完成；没有外部条件时标 BLOCKED 而不造结果。
- **S7 留痕**：PR/Issue+测试证据+升级回滚说明+复验者；仅 `VERIFIED` 后可 `DONE`。

## 5. 测试数据默认值与常用断言

在完全隔离的测试数据库中优先使用以下固定业务场景，**不可导入生产**：

```text
Org A / Store A1 / Warehouse W1
Org B / Store B1 / Warehouse W2
SKU-001: W1 期初=10件, W2 期初=7件
采购入库 SKU-001 +5 → W1=15
销售出库 SKU-001 -6 → W1=9
销售退货 SKU-001 +2 → W1=11
盘点实际库存=10 → 合法调整-1 → W1=10
应收10000分 → 登记部分收款4000分 → 未结6000分
两笔并发独立请求各收款6000分 → 只能按已批准规则合法入账，总未结不得因竞态负数
同一业务 idempotency_key + 同 payload 重试 → 只生效一次
同一 idempotency_key + 不同 payload → 拒绝冲突
Org B 不能通过替换 DocID/StoreID/附件引用获取 Org A 经营数据
```

**唯一性注意**：初始库存、销售退货与盘点如何产生来源类型必须遵循当前合法状态，不能直接伪造真实仓库余额断言。幂等 key 不可代替单据来源/状态机/数据库唯一性，SQLite 与 PostgreSQL 的并发语义分别测。

## 6. 交付证据模板（复制为任务 PR 描述）

```markdown
# YS-EX-NNN · 任务名
- 基础提交、目标分支、合并提交：
- 对应本卡与已有 Issue：
- 变更前证据与业务不变量：
- 改动源码文件、API/数据库迁移/兼容策略：
- RED 测试命令 / 失败原因：
- GREEN 测试命令 / 实际结果：
- 并发/越权/超时/事务回滚/备份验证：
- 前端用户操作结果与截图（若需要）：
- 目标数据库、客户端版本、配置环境（不含秘密）：
- 升级方式、回滚/前滚策略：
- 影响既有客户/权限/数据的风险：
- 当前状态：PLANNED | READY | IN_PROGRESS | REVIEW | VERIFIED | DONE | BLOCKED
- 测试结论：PASS | FAIL | BLOCKED | NOT_RUN
- 独立复验人/时间/证据链接：
```

## 7. 禁止的“完成”假象

- 不允许只执行静态 `rg` 就宣称业务 E2E 通过。
- 不允许仅改 Task Markdown、添加 `TODO`、增加空测试或跳过 `t.Skip` 就标 DONE。
- 不允许在未获得真实客户许可时模拟出商业反馈、用户签字、商标/微信审核或线上发布。
- 不允许默认 `make install`：它会构建**并安装**本地包，可能修改运行实例；必须在明确授权的隔离环境中做。
- 不允许未经备份直接运行破坏性迁移，也不能随意 `git reset --hard` / `git clean -fd` / 无条件 `DROP TABLE`。
- 不允许把 `go test ./...` / `make verify` 的**未来要求**写成已运行结果。

**附注**：对 AI Agent，可原样提供某个任务卡 `YS-EX-NNN.md` 与本执行手册；其默认行为是：在本仓隔离开发分支执行可完成的步骤、真正运行测试、生成 PR/可审提交、不可自证则明确停在 BLOCKED，**不反复要求老板决定常规工程细节**。
