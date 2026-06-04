# ONC-Arch 总览 — 让 cloudpsi backend 模仿 ONC 架构（16 步 / 18 brief）

> 目标：把 `cloudpsi/backend`（GORM+SQLite，根级 wire.go）重构成 ONC
> （`/Users/iluwen/Documents/Code/HBuilder/ONC/backend`）的架构形状与技术栈。
> 用户已确认：**结构镜像 + 技术栈全量对齐 + 全部细粒度约定**，验收门槛 **build+vet+test 全绿**。
>
> 委托方式：当前 aitask 守护进程族离线（委托空转），改为**人工把每份 brief 交给 Codex**。
> 每份 brief 自包含、可直接粘贴。按编号顺序逐个推进，每步过 review 后再下一步。

## 核心策略：两阶段，每步保持可编译

- **阶段一 结构搬迁（T1–T9）**：只动目录/分层/文件组织，保持 GORM/SQLite，每步 `go build && go vet && go test` 全绿。
- **阶段二 技术栈替换（T10–T16）**：GORM→pgx、SQLite→Postgres、自研 scope→casbin、+redis/zap/viper、AutoMigrate→版本化 SQL。分组逐步回归。

为什么分两段：cloudpsi 的 23 个 usecase 直接吃 `*gorm.DB`、共 32 处 `db.Transaction`。若一上来换栈，会长期不可编译、无法逐步验收。先把形状搬成 ONC，再换底层。

## 执行顺序（严格串行；每个依赖前一个）

| 步 | brief 文件 | 内容 | 阶段 | 风险 |
|----|-----------|------|------|------|
| T1 | `onc-arch-T1.md` | 入口迁 `cmd/server/main.go` + 建 `internal/wire` 包 | 结构 | 低 |
| T2 | `onc-arch-T2.md` | 拆 `wire` 为 app/dependencies/repositories/usecases/controllers/seeds_data | 结构 | 低 |
| T3 | `onc-arch-T3.md` | 抽 `configs/` 包（viper + 嵌套 Config，保留全部 env/flag/toml 与默认值） | 结构 | 中 |
| T4 | `onc-arch-T4.md` | 建 `internal/constants` 占位包（镜像 ONC 的空骨架，**不**抽魔法字符串） | 结构 | 低 |
| T5 | `onc-arch-T5.md` | infra → `gateways/`+`support/`；建 zap logger 包；scope 移 `support/scopes` | 结构 | 中 |
| T6 | `onc-arch-T6.md` | `interfaces/rest` → `interface/restful`（单数；~66 文件改 import） | 结构 | 中 |
| T7 | `onc-arch-T7.md` | 仓储接口去 `Repository` 后缀（`UserRepository`→`User`） | 结构 | 低 |
| T8a | `onc-arch-T8a.md` | usecase 五文件拆分·核心组（auth/useradmin/aiquery/conversation/auditlog/settlement） | 结构 | 低 |
| T8b | `onc-arch-T8b.md` | usecase 五文件拆分·供应链组（11 个） | 结构 | 低 |
| T8c | `onc-arch-T8c.md` | usecase 五文件拆分·资产/运费/工作流组 | 结构 | 低 |
| T9 | `onc-arch-T9.md` | domain `{services,events,filters}` 占位 + 建 `bootstrap` 包（抽 seed） | 结构 | 中 |
| T10 | `onc-arch-T10.md` | Postgres pgxpool 连接 + 版本化 SQL 迁移（与 SQLite 并存） | 换栈 | 高 |
| T11 | `onc-arch-T11.md` | TxManager + de-gorm `shared` + 主数据仓储→pgx | 换栈 | **最高** |
| T12 | `onc-arch-T12.md` | 供应链仓储→pgx + usecase 去 gorm（含 32 处事务的主体） | 换栈 | 高 |
| T13 | `onc-arch-T13.md` | 资产/工作流仓储→pgx + 清掉所有 usecase 的 gorm 残留 | 换栈 | 高 |
| T14 | `onc-arch-T14.md` | casbin 授权引擎替换自研 scope（**须做权限平价测试矩阵**） | 换栈 | **最高** |
| T15 | `onc-arch-T15.md` | redis 缓存层（memory+redis 双引擎，memory 默认兜底） | 换栈 | 低 |
| T16 | `onc-arch-T16.md` | 删 GORM/SQLite + zap 全覆盖 + viper-only + 全量回归 + 更新文档 | 换栈 | 中 |

## 贯穿所有 brief 的硬约束（已写进每份）

- 交付 **unified diff patch**（`a/ b/` 前缀），不直接改工作树。
- 与工具/模型交互用 **English**；面向用户输出用中文（本编排页除外，供 coordinator 用）。
- **仅针对性改动**：不碰前端（`ui/`、`front/`、`src-vue`）与任何非后端文件。
- 以 repo 实际 `file:line` 为依据，严禁凭对话/一般知识猜测。
- 每步 `go build ./... && go vet ./... && go test ./...` 全绿，结尾附 **Verification Notes** + **Open Questions**。
- 从 RUNNING（带 heartbeat）状态 submit 以触发 review-task。

## 关键工程决策（已在 brief 内固化，供 review 复核）

1. **constants / domain{services,events,filters} 是空占位**：经直接核查 ONC，这些包仅含 package 声明 / 一行 doc，零引用。忠实镜像 = 建占位包，**不**发明内容（也符合「非必要不形成」）。见 T4、T9。
2. **构造器名保留 `NewService`**（ONC 用 `New`）：避免改名 ripple 进 DI 层。五文件拆分只对齐文件布局，不改构造器名。见 T8a/b/c。
3. **TxManager 是换栈前置**：ONC 有 `Tx/TxManager/TxFunc` 抽象；cloudpsi 的 usecase 自持 `db.Transaction`。T11 先建 TxManager + de-gorm `shared`，否则供应链组无法独立编译。
4. **casbin 须平价**：cloudpsi 现行权限 = 角色 × `admin_console` 设置（settings 驱动），不是 ONC 的静态表。T14 必须用平价测试矩阵证明 allow/deny 不变，而非照搬 ONC 的 course/teacher 策略。
5. **Lazycat 部署**：T16 更新 lzc-manifest 指向 Postgres（+可选 redis），保留永久存储意图、不破坏 file-picker/inject。Postgres 供给若需平台决策，作为 Open Question 上报。

## 备注

- 本地 TaskCreate 任务板（#1–#18）镜像本表，含 blockedBy 依赖链。
- 探测期间在 aitask backend 误建 3 个空壳任务（probe/probeA/probeC），因无 active run 无法清理，滞留 `delegated`（无害）。
