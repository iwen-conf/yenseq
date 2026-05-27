# 供应链扩展方案 (supply-chain-extension)

本文档把 cloudpsi 从“单店进销存底座”推进到“多门店连锁供应链”所需的完整后端设计。讨论结论已在项目 room 与 Codex / Gemini 对齐（见 2026-05-27 讨论记录）。

## 0. 范围

**新增**：多门店组织、Data Scope 行级数据权限、独立工作流引擎、字段级审计、AI Text-to-SQL 权限注入、文件 inject 接入约束、Postgres-ready schema。

**复用（不重写）**：商品/SKU/条码/分类、供应商/客户、库存流水（StockMovement）、采销与退货单据、盘点/调整、结算、OIDC、现有 audit_log、现有 RBAC capability 矩阵。

**显式不做**：流程可视化编辑器、AND 并签、会签比例、动态分支网关、流程编辑器（但流程实例必须快照绑定 definition）。

## 1. 角色与单据

### 1.1 角色

| Role | 数据可见域 | 关键能力 |
|---|---|---|
| `store_clerk` 店员 | 本店 | 录订货单（DRAFT）、扫码盘点、报损录入 |
| `store_manager` 店长 | 本店全量 | 订货单初审、本店盘点复核、本店报损审批 |
| `product_lead` 产品负责人 | 全公司（按品类可扩） | 订货单业务审（与运营或签） |
| `operations_lead` 运营负责人 | 全公司 | 订货单业务审（与产品或签） |
| `supply_chain_lead` 供应链负责人 | 全公司 | 采购下单、配货发货、调货审批 |
| `admin` / `owner` | 全局 | 主数据、权限、流程定义、审计查询 |

现有 `User.Role` 字段值集扩展为以上加既有 `owner` / `admin`；不引入 RBAC1 角色继承（保持 RBAC0 + 权限矩阵）。

### 1.2 核心审批链

```
订货需求单：store_clerk 提交 → store_manager 初审 →
            (product_lead OR operations_lead) 业务审 →
            supply_chain_lead 执行（采购/配货）→
            发货 → 门店收货 → 入库流水
```

其它需走工作流的单据：门店间调货、报损、临时性采购、固定资产领用/维修/报废。

## 2. 多门店组织模型

### 2.1 表结构（Postgres-ready）

```sql
-- 组织树节点（公司 → 区域 → 门店；用 Adjacency List + path 冗余便于子树查询）
CREATE TABLE org_nodes (
    id           VARCHAR(64)  PRIMARY KEY,
    parent_id    VARCHAR(64)  REFERENCES org_nodes(id),
    kind         VARCHAR(32)  NOT NULL,  -- company | region | store
    code         VARCHAR(64)  NOT NULL UNIQUE,
    name         VARCHAR(128) NOT NULL,
    path         VARCHAR(512) NOT NULL,  -- /company/region-east/store-001
    depth        INT          NOT NULL,
    status       VARCHAR(32)  NOT NULL DEFAULT 'active',
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_org_nodes_parent ON org_nodes(parent_id);
CREATE INDEX idx_org_nodes_path   ON org_nodes(path varchar_pattern_ops);

-- 门店（kind='store' 的 org_node 的业务侧扩展）
CREATE TABLE stores (
    id              VARCHAR(64)  PRIMARY KEY,  -- = org_nodes.id where kind='store'
    org_node_id     VARCHAR(64)  NOT NULL UNIQUE REFERENCES org_nodes(id),
    warehouse_id    VARCHAR(64)  NOT NULL REFERENCES warehouses(id),
    contact         VARCHAR(128),
    address         VARCHAR(512),
    timezone        VARCHAR(64)  NOT NULL DEFAULT 'Asia/Shanghai',
    status          VARCHAR(32)  NOT NULL DEFAULT 'active',
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- 用户-门店归属（一对多，支持区域经理跨店）
CREATE TABLE user_store_memberships (
    id           VARCHAR(64) PRIMARY KEY,
    user_id      VARCHAR(36) NOT NULL REFERENCES users(id),
    org_node_id  VARCHAR(64) NOT NULL REFERENCES org_nodes(id),
    role         VARCHAR(64) NOT NULL,  -- store_clerk / store_manager / region_manager
    is_primary   BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, org_node_id, role)
);
CREATE INDEX idx_usm_user ON user_store_memberships(user_id);
CREATE INDEX idx_usm_node ON user_store_memberships(org_node_id);
```

**选型说明**：Adjacency List（`parent_id`）+ 物化 `path` 字段。理由：层级浅（最多 3-4 级）、需要"子树内查询"用 `path LIKE '/company/region-east/%'`、避免 Closure Table 的 N² 维护成本。Postgres 与 SQLite 都原生支持。

### 2.2 与现有 `Warehouse` 衔接

`stores.warehouse_id` 强制非空：每个门店对应一个默认仓库。现有 `warehouses` 表保留，作为物理仓储节点；门店是组织维度，仓库是物流维度，不合并。HQ 中央仓也是一条 `warehouses` 记录，但不挂任何 store。

### 2.3 现有 `User.Role` 的处理

- 保留 `users.role` 作为"用户基础角色"（owner/admin/store_clerk/...）
- 新增 `user_store_memberships` 处理"哪个用户在哪个门店扮演什么角色"
- 解析当前用户能做什么时：基础角色看 `users.role`，数据 scope 看 `user_store_memberships`

## 3. Data Scope Middleware

### 3.1 ActorScope 数据结构

```go
// internal/domain/auth/scope.go
package auth

type ScopeMode string

const (
    ScopeModeGlobal ScopeMode = "global" // owner/admin/HQ 角色：全局可见
    ScopeModeOrg   ScopeMode = "org"     // 限定到 org_nodes 子树
)

type ActorScope struct {
    UserID      string
    BaseRole    string
    Mode        ScopeMode
    OrgNodeIDs  []string   // Mode=org 时：用户可见的所有 org_node id（已展开到叶子）
    StoreIDs    []string   // Mode=org 时：用户可见的所有 store id
    WarehouseIDs []string  // 由 store -> warehouse 解析得到
}
```

### 3.2 Middleware 契约

```go
// internal/interfaces/rest/middlewares/scope.go
func ScopeMiddleware(resolver auth.ScopeResolver) gin.HandlerFunc

// internal/domain/auth/resolver.go
type ScopeResolver interface {
    // 根据 user_id 解析当前 actor 可见的 org 子树、门店、仓库
    // 内部展开 user_store_memberships → org_nodes 子树（按 path 前缀匹配）
    Resolve(ctx context.Context, userID string) (*ActorScope, error)
}

// 写入 context
const CtxKeyActorScope = "actor.scope"
```

### 3.3 GORM Scope 套用

```go
// internal/infrastructure/persistence/scopes/data_scope.go
package scopes

// ApplyStoreScope 自动给 query 加 store_id IN (?)，全局 actor 跳过
func ApplyStoreScope(actor *auth.ActorScope, storeCol string) func(*gorm.DB) *gorm.DB {
    return func(tx *gorm.DB) *gorm.DB {
        if actor.Mode == auth.ScopeModeGlobal {
            return tx
        }
        if len(actor.StoreIDs) == 0 {
            return tx.Where("1=0")
        }
        return tx.Where(fmt.Sprintf("%s IN ?", storeCol), actor.StoreIDs)
    }
}
```

### 3.4 强制约束

- 所有新增/改造的 Repo 方法必须在签名里接收 `*ActorScope`，禁止从 ctx "可选"读
- 任何聚合查询（库存视图、报表、看板）、导出接口、AI Text-to-SQL 执行入口都必须经过同一个 scope 包；旁路视为 bug
- 不允许在 handler/usecase 里临时拼 `store_id` 条件——所有 scope 注入收敛到 `scopes/data_scope.go`

## 4. Workflow 引擎

### 4.1 核心表（Postgres-ready）

```sql
-- 流程定义（不做可视化编辑器，初期手工 seed）
CREATE TABLE workflow_definitions (
    id           VARCHAR(64) PRIMARY KEY,
    code         VARCHAR(64) NOT NULL,  -- order_request / store_transfer / asset_lifecycle ...
    version      INT         NOT NULL,
    name         VARCHAR(128) NOT NULL,
    body_json    JSONB       NOT NULL,  -- 节点/路由/条件的完整定义
    status       VARCHAR(32) NOT NULL DEFAULT 'active',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (code, version)
);

-- 流程实例（每张业务单据走流程时创建一条）
CREATE TABLE workflow_instances (
    id                VARCHAR(64) PRIMARY KEY,
    definition_id     VARCHAR(64) NOT NULL REFERENCES workflow_definitions(id),
    definition_code   VARCHAR(64) NOT NULL,
    definition_version INT        NOT NULL,
    definition_snapshot JSONB     NOT NULL,  -- 创建时刻完整快照，规则改了在途单据不受影响
    biz_type          VARCHAR(64) NOT NULL,  -- 业务单据类型
    biz_id            VARCHAR(64) NOT NULL,
    biz_org_node_id   VARCHAR(64) NOT NULL,  -- 单据归属（用于审批人解析的数据域）
    current_node      VARCHAR(64) NOT NULL,
    status            VARCHAR(32) NOT NULL,  -- running | completed | canceled | rejected
    context_json      JSONB       NOT NULL,  -- 流转过程中的变量（金额、命中规则等）
    started_by        VARCHAR(36) NOT NULL,
    started_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at       TIMESTAMPTZ,
    UNIQUE (biz_type, biz_id)
);
CREATE INDEX idx_wf_inst_status ON workflow_instances(status);
CREATE INDEX idx_wf_inst_biz    ON workflow_instances(biz_type, biz_id);

-- 流程任务（节点的"待办"，OR-join 在同节点产生多条 candidate）
CREATE TABLE workflow_tasks (
    id            VARCHAR(64) PRIMARY KEY,
    instance_id   VARCHAR(64) NOT NULL REFERENCES workflow_instances(id),
    node          VARCHAR(64) NOT NULL,
    assignee_type VARCHAR(32) NOT NULL,  -- role_based | org_superior | user_direct
    assignee_ref  VARCHAR(128) NOT NULL, -- role:product_lead / userId / orgNodeId 等
    candidate_user_id VARCHAR(36),       -- 解析出的具体候选人（OR-join 时一行一人）
    status        VARCHAR(32) NOT NULL,  -- pending | done | superseded | canceled
    action        VARCHAR(32),           -- approve | reject | (空 = 未操作)
    comment       VARCHAR(1024),
    acted_by      VARCHAR(36),
    acted_at      TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_wf_task_inst        ON workflow_tasks(instance_id);
CREATE INDEX idx_wf_task_candidate   ON workflow_tasks(candidate_user_id, status);
```

### 4.2 流程定义 JSON 结构

```json
{
  "code": "order_request",
  "version": 1,
  "start_node": "store_manager_review",
  "nodes": [
    {
      "id": "store_manager_review",
      "name": "店长初审",
      "assignee": {"type": "role_based", "role": "store_manager", "scope": "same_store"},
      "next": "biz_review"
    },
    {
      "id": "biz_review",
      "name": "产品或运营业务审",
      "assignee": {
        "type": "role_based",
        "roles": ["product_lead", "operations_lead"],
        "scope": "global",
        "join_mode": "or"
      },
      "routes": [
        {"when": "context.total_amount_cents > 1000000", "to": "owner_approve"},
        {"when": "default", "to": "supply_chain_execute"}
      ]
    },
    {
      "id": "owner_approve",
      "name": "金额超阈值升级老板审",
      "assignee": {"type": "role_based", "role": "owner", "scope": "global"},
      "next": "supply_chain_execute"
    },
    {
      "id": "supply_chain_execute",
      "name": "供应链执行",
      "assignee": {"type": "role_based", "role": "supply_chain_lead", "scope": "global"},
      "next": "__end__"
    }
  ]
}
```

### 4.3 审批人解析（Resolver）

```go
// internal/domain/workflow/resolver.go
package workflow

type AssigneeResolver interface {
    Resolve(ctx context.Context, node NodeDef, inst *Instance) ([]string, error)
    // 返回候选 user_id 列表；OR-join 节点返回多个，引擎按 candidate 数生成 N 条 task
}

// 内置 resolver:
//   - RoleBasedResolver  : 按 role + scope (same_store/region/global) 在 user_store_memberships 找
//   - OrgSuperiorResolver: 按当前单据 org_node_id 向上找 N 级，再按 role 过滤
//   - UserDirectResolver : 节点直接指定 user_id
```

**关键**：`role_based + scope=same_store` 时，从 `workflow_instances.biz_org_node_id`（=门店 id）找该门店挂的目标 role 候选人；`scope=global` 时全公司找。这就是为什么 `biz_org_node_id` 必须冗余在 instance 上。

### 4.4 OR-join 语义

- 解析出 N 个候选人 → 同节点生成 N 条 `workflow_tasks` 行（`status='pending'`）
- 任一候选人 `approve` → 该节点完成，其余 task 标 `superseded`，引擎按 routes 流转
- 任一候选人 `reject` → 整个 instance 标 `rejected`，其余 task 标 `canceled`（业务单据回 `DRAFT` 由发起人重提）

### 4.5 条件路由

`routes[].when` 是简单表达式，支持 `context.<field> <op> <literal>`（`>`, `<`, `==`, `!=`, `in`）。`default` 是兜底。不引入第三方表达式引擎；自写词法 + 求值器（约 200 行）。

### 4.6 引擎主接口

```go
// internal/domain/workflow/engine.go
type Engine interface {
    Start(ctx context.Context, code string, biz BizRef, ctxVars map[string]any) (*Instance, error)
    Act(ctx context.Context, taskID string, actor string, action Action, comment string) error
    Cancel(ctx context.Context, instanceID string, actor string, reason string) error
    GetMyTasks(ctx context.Context, userID string, scope *auth.ActorScope) ([]Task, error)
}

type BizRef struct {
    Type      string  // OrderRequest / StoreTransfer / Asset...
    ID        string
    OrgNodeID string  // 数据归属，决定审批人解析的 scope 锚点
}
```

### 4.7 与既有 usecase 的衔接

现有 `purchase_inbound` / `sales_outbound` 等 usecase 的 `Submit`/`Approve` 内联状态机**保持不动**——一期只接 3 类新单据走 workflow（订货请求、门店间调货、报损），既有进销存照旧。这样保证：

- 不回归既有业务
- workflow 引擎从 day 1 就被 3 个真实场景验证，不做空抽象
- 老单据走 workflow 的迁移作为后续话题

## 5. 新增业务单据（接入 workflow）

### 5.1 订货请求单 `order_requests`

```sql
CREATE TABLE order_requests (
    id           VARCHAR(64)  PRIMARY KEY,
    no           VARCHAR(64)  NOT NULL UNIQUE,
    store_id     VARCHAR(64)  NOT NULL REFERENCES stores(id),
    org_node_id  VARCHAR(64)  NOT NULL REFERENCES org_nodes(id),  -- 冗余便于 scope 查询
    status       VARCHAR(32)  NOT NULL,  -- draft | submitted | approved | fulfilled | canceled
    total_amount_cents  BIGINT NOT NULL DEFAULT 0,
    remark       VARCHAR(1024),
    created_by   VARCHAR(36)  NOT NULL,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_or_store ON order_requests(store_id);
CREATE INDEX idx_or_status ON order_requests(status);

CREATE TABLE order_request_items (
    id           VARCHAR(64) PRIMARY KEY,
    request_id   VARCHAR(64) NOT NULL REFERENCES order_requests(id) ON DELETE CASCADE,
    product_id   VARCHAR(64) NOT NULL REFERENCES products(id),
    quantity     DECIMAL(18,4) NOT NULL,
    unit_price_cents BIGINT,  -- 可选，提交时由系统按门店价目表填
    remark       VARCHAR(512)
);
CREATE INDEX idx_or_items_req ON order_request_items(request_id);
```

`Submit` 时调 `engine.Start("order_request", BizRef{...})`；`Approve` 最终节点（supply_chain_execute）触发既有 `purchase_inbound` usecase 完成入库。

### 5.2 门店间调货单 `store_transfers`、报损单 `stock_damages`

结构类似 `order_requests`，省略；都挂 workflow。

## 6. 审计与字段级 diff

### 6.1 现有 `audit_logs` 保留

继续作为"动作摘要"用，不动结构。

### 6.2 新增 `audit_changes`

```sql
CREATE TABLE audit_changes (
    id          VARCHAR(64) PRIMARY KEY,
    audit_id    VARCHAR(64) NOT NULL REFERENCES audit_logs(id) ON DELETE CASCADE,
    field_path  VARCHAR(255) NOT NULL,  -- items[0].quantity / total_amount_cents
    before_val  TEXT,
    after_val   TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_audit_changes_log ON audit_changes(audit_id);
```

需要字段级 diff 的场景（如改价、改数量）由 usecase 主动调 `audit.RecordChange(...)` 写入；不引入 GORM hook 自动捕获（避免性能不可控）。

## 7. AI Text-to-SQL 权限注入边界

### 7.1 硬约束

- LLM 只读到"可见 schema"子集（按角色裁剪过的 DDL 提示）
- LLM 生成的 SQL 必须经过 **AST 解析**（用 `vitess/parser` 或 `pingcap/parser`），不允许字符串拼接
- 解析后强制注入 `WHERE org_node_id IN (?, ?, ...)`（或对应表的 store_id 列）
- 注入失败（无法解析、命中黑名单关键字 `DROP/UPDATE/DELETE/INSERT`）→ 拒绝执行
- 执行入口与 REST 走**同一个** `scopes/data_scope.go` 包，禁止旁路

### 7.2 接口

```go
// internal/domain/aiquery/sqlguard.go
type SQLGuard interface {
    // 接收 LLM 原始 SQL，返回经 scope 注入与校验后的安全 SQL
    Inject(ctx context.Context, rawSQL string, actor *auth.ActorScope) (safeSQL string, err error)
}
```

具体 LLM 调用、prompt 设计不在本文档范围（后续 `docs/ai-query.md` 单写）。

## 8. 文件 inject 接入约束

### 8.1 lzc-manifest.yml 改造

参考 `https://developer.lazycat.cloud/lazycat-file-picker-auto-intercept.html`：

```yml
application:
  injects:
    - id: open-save-chooser
      on: browser
      when:
        - /*
      do:
        - src: file:///lzcapp/pkg/content/lazycat-injects/lzc-file-chooser-inject.js
          params:
            diskRoot: /_lzc/files/home/cloudpsi
            hooks:
              fileSystemAccess: true
              fileInput: true
            text:
              zh-CN:
                openTitle: 打开
                saveTitle: 保存
                openLocal: 从本地打开
                openLazyCat: 从懒猫网盘打开
                saveLocal: 保存至本地
                saveLazyCat: 保存至懒猫网盘
                cancel: 取消
```

### 8.2 前端约束

前端**必须**按浏览器标准 API 实现文件相关：`<input type="file">`、`showOpenFilePicker()`、`showSaveFilePicker()`。**禁止**为懒猫云写专属适配代码；inject 会接管。

### 8.3 后端约束

附件下载链接走标准 HTTP `Content-Disposition: attachment`，让浏览器原生 picker 触发（即被 inject 接管）。不要在后端做"直接推送到网盘"的旁路。

## 9. Postgres-ready Schema 硬约束

**当前 SQLite 继续跑，但所有新增表必须用 Postgres 兼容 DDL**，避免二次迁移。

| 必须遵守 | 必须规避 |
|---|---|
| `TIMESTAMPTZ` + `NOW()` | SQLite 的 `DATETIME` + `CURRENT_TIMESTAMP` |
| `JSONB`（在 SQLite 上 GORM 映射为 TEXT） | SQLite 特有 `json_extract()` SQL |
| `DECIMAL(18,4)` 表示数量 | `REAL` / `NUMERIC` 无精度 |
| 显式主键 `PRIMARY KEY` 不依赖 `AUTOINCREMENT` | `INTEGER PRIMARY KEY AUTOINCREMENT` |
| 命名外键 `REFERENCES table(id)` | 隐式连接 |
| 索引名以 `idx_<table>_<col>` 规范 | 匿名索引 |
| `UNIQUE (col1, col2)` 复合唯一 | 仅靠应用层去重 |
| 用 GORM tag 写 `type:timestamptz`、`type:jsonb` | 依赖 GORM 默认类型推导 |

GORM model 用 `time.Time` + 自定义 JSON 字段类型；通过 `datatypes.JSON` 或自实现 `Scanner`/`Valuer`，避免方言差异。

## 10. 与现有代码的衔接

### 10.1 需要触及的目录

| 路径 | 改动 |
|---|---|
| `backend/internal/domain/entities/` | 新增 `org_node.go`、`store.go`、`user_store_membership.go`、`order_request.go`、`store_transfer.go`、`stock_damage.go`、`workflow_definition.go`、`workflow_instance.go`、`workflow_task.go`、`audit_change.go` |
| `backend/internal/domain/auth/` | 新建 `scope.go`（ActorScope）、`resolver.go`（ScopeResolver 接口） |
| `backend/internal/domain/workflow/` | 新建 `engine.go`、`resolver.go`、`condition.go`（路由表达式求值） |
| `backend/internal/domain/aiquery/` | 新建 `sqlguard.go` 接口（实现可留二阶段） |
| `backend/internal/domain/repositories/` | 新增 OrgNode/Store/UserStoreMembership/OrderRequest/StoreTransfer/StockDamage/WorkflowDefinition/WorkflowInstance/WorkflowTask 仓储接口 |
| `backend/internal/infrastructure/persistence/sqlite/` | 实现以上仓储；DDL 走 Postgres-ready 约束 |
| `backend/internal/infrastructure/persistence/scopes/` | 新建 `data_scope.go`（GORM Scope 工厂） |
| `backend/internal/usecase/orderrequest/` | 新增订货请求 usecase；Submit 时挂 workflow |
| `backend/internal/usecase/storetransfer/` | 新增 |
| `backend/internal/usecase/stockdamage/` | 新增 |
| `backend/internal/usecase/workflow/` | workflow 引擎实现（实例创建、推进、查我的任务） |
| `backend/internal/interfaces/rest/middlewares/scope.go` | 新增 ScopeMiddleware |
| `backend/internal/interfaces/rest/controllers/` | 新增 order_request / store_transfer / stock_damage / workflow_task / workflow_definition 控制器 |
| `backend/internal/interfaces/rest/router/router.go` | 注册新路由，挂 ScopeMiddleware |
| `backend/wire.go` | 装配新仓储 / usecase / engine |
| `lzc-manifest.yml` | 加 `injects` 段配置文件选择器 |

### 10.2 不动的部分

- 现有 `purchase_inbound` / `purchase_return` / `sales_outbound` / `sales_return` / `stock_count` / `stock_adjust` usecase 不动
- 现有 `audit_log` 表结构不动
- 现有 `users.role` 字段不动（值集扩展即可）
- 现有 RBAC capability 矩阵保留
- 现有 `conversation` AI 录单 usecase 不动（AI Text-to-SQL 是独立模块）

### 10.3 数据库迁移路径

- 当前 GORM `AutoMigrate` 在启动时跑——新表加入自动迁移列表
- 现有表无 schema 变更（添加列、改类型等需要走显式 migration——本期不动现有表）
- 新增表第一次启动自动创建；本地老库重启后自动 ready

## 11. 验收清单

后端代码必须达成：

1. ✅ 启动后 `AutoMigrate` 创建全部新表，DDL 与本文档第 2、4、5、6 节一致
2. ✅ 后台手工 seed 一个 `workflow_definitions` 行（order_request v1，按 4.2 JSON 结构）
3. ✅ 创建 1 个公司 + 1 个区域 + 2 个门店、5 个用户（覆盖 6 角色）的 seed 数据
4. ✅ 调用 `POST /api/order-requests`（store_clerk 身份）能创建订货单 + 自动起 workflow + 生成 store_manager_review 的 pending task
5. ✅ store_manager 调 `POST /api/workflow/tasks/:id/approve` 推进到 biz_review 节点 + 同时给 product_lead 和 operations_lead 各生成一条 pending task
6. ✅ product_lead approve → operations_lead 那条变 `superseded` + 流程进入 supply_chain_execute
7. ✅ 总金额 >100 万分时，biz_review 后路由到 owner_approve（条件路由验证）
8. ✅ store_clerk B 店看不到 A 店的订货单（Data Scope 验证）
9. ✅ supply_chain_lead 完成执行 → 触发既有 purchase_inbound usecase 写库存流水
10. ✅ 单元测试覆盖 workflow engine 的：or-join 推进、条件路由、reject 回退、scope 隔离
11. ✅ 所有新增 DDL 在 Postgres 14+ 上可执行（CI 跑一遍 docker postgres 验证）
12. ✅ `lzc-manifest.yml` injects 段已配置，部署后浏览器测试可弹出"本地 / 懒猫"二选一

## 12. 本方案显式不覆盖

以下内容与本方案解耦，留独立设计，不在此处定义：

- 固定资产生命周期模型 → `docs/asset-management.md`（待写）
- AI Text-to-SQL 的 LLM 调用与 prompt 设计 → `docs/ai-query.md`（待写），本文档只定义 `SQLGuard` 接口
- BI 经营看板图表与 UI → 前端设计文档，数据 scope 由本方案承载
- 运费记录、临时性采购、扫码拍照前端组件 → 前端任务，本文档只约束接入方式
- Postgres 实际切换 → 切换时机由数据规模决定，schema 已 ready

## 13. 参考

- 项目内：`docs/domain.md`、`docs/permissions.md`、`docs/api.md`
- 平台：`https://developer.lazycat.cloud/lazycat-file-picker-auto-intercept.html`、`https://developer.lazycat.cloud/extensions.html`
- 讨论：room `room_01KSKBXKZJE5QKS93KR5FY71V2` 2026-05-27 时间线
