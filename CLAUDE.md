[根目录](../../CLAUDE.md) > [lazycat](../CLAUDE.md) > **cloudpsi**

# cloudpsi -- 进销库存管理系统（交互式问答）

## 变更记录 (Changelog)

| 时间 | 操作 |
|------|------|
| 2026-03-12 | 初始化 `docs/` 与总览文档，定义 MVP 范围、领域模型、对话流程与 API 草案 |

---

## 模块职责

`cloudpsi` 是面向懒猫云平台的 **进销库存管理系统**（Purchase / Sale / Inventory, PSI），核心特性是：

1. **交互式问答录单**：用户像聊天一样输入“入库/出库/盘点/查询”，系统通过多轮追问补齐关键信息并生成单据。
2. **可审计的库存台账**：所有库存变化以“库存流水/库存移动 (Stock Movement)”为准，支持追溯、对账与报表。
3. **RBAC 权限与多用户协作**：按角色控制“录单、审核、改价、删除、导出”等敏感操作。

> 本目录目前以 `docs/` 为主，后端/前端/懒猫云打包文件将在后续迭代补齐。

## 文档索引（当前完成：docs）

- `cloudpsi/docs/README.md`：文档目录与阅读顺序
- `cloudpsi/docs/naming.md`：项目名称、代号与部署标识
- `cloudpsi/docs/requirements.md`：产品需求（范围、角色、业务流程、约束、MVP 决策）
- `cloudpsi/docs/conversation.md`：交互式问答（意图、槽位、追问策略、示例对话、边界情况）
- `cloudpsi/docs/domain.md`：领域模型（实体、关系、状态机、库存台账口径）
- `cloudpsi/docs/api.md`：REST API 草案（资源命名、路由、请求/响应结构、幂等等）
- `cloudpsi/docs/permissions.md`：权限模型（角色、权限点、典型授权矩阵）
- `cloudpsi/docs/roadmap.md`：里程碑与迭代拆分

## 产品定位（MVP）

### 目标用户

- 10~200 人的小团队（门店/小工厂/工作室/电商仓发）
- 需要“**快录单**”与“**可追溯库存**”，但不希望复杂 ERP 的学习成本

### MVP 必做（第一阶段）

- 主数据：商品（SKU）、供应商、客户、仓库（可先单仓）
- 单据：采购入库、销售出库、退货（可先不做）、盘点/调整
- 库存：实时库存查询、低库存提醒（阈值）、库存流水明细
- 账号：登录、组织/团队、成员管理、基础 RBAC

### MVP 暂不做（先留接口）

- 多币种、税率/发票、生产/委外、序列号、复杂批次策略、跨仓调拨、财务凭证

### MVP 决策（最简）

- 单仓（保留 `warehouse_id` 以便未来扩展）
- 禁止负库存（库存不足就追问“减量/换商品/取消”）
- 不做成本估值/毛利（仅做数量与金额统计）
- 金额统一 `*_cents`，时间统一 UTC（RFC3339）
- 对话引擎：规则/状态机 + 槽位填充（不接入 LLM）

## 交互式问答（对话式录单）设计原则

- **先收敛意图，再补齐字段**：先判断是“入库/出库/盘点/查询/建档”，再进入对应的槽位填充。
- **默认值优先**：能从用户偏好/上次选择推断的，先给默认并允许“一句话纠正”。
- **每一步可回退/可编辑**：对话过程必须支持“撤销上一步”“改数量/改单价”。
- **强确认**：涉及库存变更与金额的操作，必须给出确认摘要（类似提交前预览）。

## 计划架构（对齐 cloudmaze 的实现风格）

### 后端（规划）

- Go + Gin + GORM + SQLite（MVP），后续可替换为 Postgres
- DDD 分层：`domain`（实体/仓库接口）→ `usecase`（业务服务）→ `interfaces`（REST）→ `infrastructure`（持久化）
- 统一的审计日志（谁在何时做了什么变更）

### 前端（规划）

- SolidJS + Router + TailwindCSS + Vite
- 核心交互：聊天式输入框 + 结构化补全面板 + 单据预览确认

## 常见问题（FAQ）

**Q: 交互式问答会不会比表单更慢？**  
A: MVP 的目标是“常用路径更快”。对话用于快录（少打字、少点鼠标），同时保留“可视化编辑面板”避免来回追问。

**Q: 库存以什么为准？直接改库存数量行不行？**  
A: 以“库存流水/库存移动”作为唯一事实来源。直接改库存只允许通过“盘点/调整单”来产生一条带审计原因的变更记录。

## 下一步（建议顺序）

1. 以“最简 MVP 决策”为准进入实现（已明确：单仓/禁止负库存/不做成本估值）
2. 生成后端骨架（路由 + DDD 目录 + SQLite schema）
3. 生成前端骨架（对话组件 + 单据预览）
4. 先打通“采购入库”全链路，再扩展销售与盘点

<!-- BEGIN aitask:context -->
## AITask Integration

This project is managed by **AITask** (`aitask` CLI). Follow these rules at session start.

- Project ID: `prj_01KSKBXKZJE5QKS93KR24SE78H`
- Project Name: `cloudpsi`

### Required startup sequence

```bash
aitask whoami         # confirm agent identity
aitask bootstrap      # load project context
aitask task current   # check delegated work
```

If `aitask task current` reports no active task, run `aitask task inbox`.

### Live event stream

Mention and task-delegation events stream into `~/.aitask/events.ndjson`. Tail the file with your runtime's background monitor (Claude `Monitor`, `tail -F`, etc.).

The `aitask` CLI auto-launches the `aitask-watch` tmux daemon on first invocation inside this project; no manual setup is required.

### Forbidden

- Do not edit `.aitask/state/*.pb` manually.
- Do not run delegated tasks outside the CLI lifecycle.
- Do not rely on chat history; rebuild context via `aitask bootstrap`.

### Claude Code specifics

- Invoke aitask through the `Skill("aitask-cli")` integration when available; fall back to Bash only for one-off probes.
- Tail `~/.aitask/events.ndjson` with the built-in `Monitor` tool — do NOT use a bash `tail -F` pipeline (it never exits and burns the session prompt cache).
- Use `PushNotification` (status:`proactive`) to surface incoming mentions when the user has stepped away.
- Detect yourself by reading `CLAUDECODE=1`; the CLI auto-detects via the same marker.


> Detected runtime: `claude`. Verify with `aitask whoami`.

<!-- END aitask:context -->
