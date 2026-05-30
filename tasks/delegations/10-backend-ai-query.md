# Brief 10 — Backend: AI Text-to-SQL query endpoint + pluggable LLM client (v1)

**Assignee:** Codex
**Type:** Backend additive
**Estimated scope:** 1 REST endpoint + 1 usecase service + pluggable `LLMClient` interface (one reference impl) + optional query-audit table, all wired through the existing `aiquery.SQLGuard`
**Prereqs:** None — `aiquery.SQLGuard` / `VitessSQLGuard` and `scopes.ApplyStoreScope` already exist and are the load-bearing safety layer

## Background

The repo already ships a complete SQL-safety guard but it is wired to nothing:

- `backend/internal/domain/aiquery/sqlguard.go` defines the interface:
  ```go
  type SQLGuard interface {
      Inject(ctx context.Context, rawSQL string, actor *authdomain.ActorScope) (string, error)
  }
  ```
- `backend/internal/domain/aiquery/sqlguard_vitess.go` is the FULL implementation, built on `vitess.io/vitess/go/vt/sqlparser`. It already:
  1. rejects blacklisted keywords (`DROP/UPDATE/DELETE/INSERT/ALTER/TRUNCATE`) via `containsBlacklistedKeyword`
  2. parses with `sqlparser` (no string concat) and accepts only `*sqlparser.Select`
  3. for non-global actors, injects `<scopeColumn> IN (storeIDs)` via `buildScopePredicate`
  4. uses `StaticScopeColumnResolver` mapping `order_requests→store_id`, `store_transfers→from_store_id`, `stock_damages→store_id`, `stores→id`
  5. bypasses injection for global-scope actors (`actor.Mode == ScopeModeGlobal`)
  6. **rejects multi-table queries**: `if len(stmt.From) != 1 { return "...multi-table queries not supported" }`

There is **no LLM client anywhere in the repo** (confirmed by search). This brief wires NL→SQL→guard→read-only execution and adds a small pluggable `LLMClient`. It does **not** rewrite the parser.

This is a NEW "数据问答/分析" surface, distinct from the existing rule-based `conversation` 录单 usecase, which is not touched (per `docs/supply-chain-extension.md` §9: "现有 conversation AI 录单 usecase 不动").

## Goal (1 sentence)

A user can POST a natural-language business question and receive a table of rows produced by an LLM-generated single-table `SELECT` that was forcibly passed through `aiquery.SQLGuard.Inject` with the caller's `ActorScope` and executed read-only — with no code path that can execute LLM output bypassing the guard.

## Multi-table scope (read carefully)

For v1, AI free-form query is **single-table analytical queries only**, because `buildScopePredicate` rejects `len(stmt.From) != 1`. Do **not** promise cross-table / JOIN AI queries. When the guard returns the multi-table error, the endpoint surfaces a clear "暂不支持跨表查询" message. True cross-table BI is delivered by the dashboard briefs (14/15), not here. JOIN support is filed as an Open Question, not in-scope work for this batch.

## In scope

### Part A — Pluggable LLM client

Add `backend/internal/domain/aiquery/llm.go`:

```go
type LLMClient interface {
    // GenerateSQL turns a NL question + a role-pruned schema hint into a single candidate SELECT.
    GenerateSQL(ctx context.Context, question string, schemaHint string) (sql string, err error)
}
```

- Provide at least **one** config-driven reference implementation under `backend/internal/infrastructure/llm/` (e.g. a generic OpenAI-compatible HTTP client — most self-host/proxy gateways speak this).
- Provider / model / endpoint / API key come from env or `config.toml`, mirroring how `wire.go` reads OIDC (`firstNonEmpty(os.Getenv(...))` + `loadConfigFromToml`). Suggested keys: `AI_QUERY_LLM_PROVIDER`, `AI_QUERY_LLM_ENDPOINT`, `AI_QUERY_LLM_MODEL`, `AI_QUERY_LLM_API_KEY`.
- The **interface** is the deliverable; the concrete vendor is an Open Question. Do not hardcode a single vendor as the only option, and do not commit any key.
- When no LLM is configured, the endpoint must fail closed with a clear error (never execute, never fall back to a hardcoded query).

### Part B — Schema hint (role-pruned)

Per `docs/supply-chain-extension.md` §7.1, the LLM sees only a **role-pruned schema subset** — a static DDL/column hint string built from the tables the guard knows how to scope (the `StaticScopeColumnResolver` keys: `order_requests`, `store_transfers`, `stock_damages`, `stores`). Keep this a small, curated, hand-written hint; do not dump the full DB schema or any table the guard cannot scope.

### Part C — Usecase

Add `backend/internal/usecase/aiquery/service.go`. Flow per request:

1. NL question → `LLMClient.GenerateSQL(ctx, question, schemaHint)`
2. candidate SQL → `SQLGuard.Inject(ctx, sql, actor)`
3. if `Inject` returns an error (parse fail / blacklist / non-SELECT / multi-table / no scope column / empty store set) → **reject, never execute**
4. execute the returned safe SQL **read-only** against `*gorm.DB` (e.g. `db.Raw(safeSQL).Rows()`); enforce a row cap and a context timeout
5. return column names + rows + the safe SQL (echoed back for transparency)

The actor's `ActorScope` (`actorScopeFromGin`) must flow into `Inject`; the guard enforces store scoping for global vs org actors, staying consistent with `scopes.ApplyStoreScope`. There must be **no second execution path** that runs unguarded SQL.

### Part D — Query audit table (recommended)

Persist one row per AI query attempt for traceability. Add a `entities.AIQueryLog` struct + an `AutoMigrate` entry in `sqlite.InitSchema` (this project uses GORM AutoMigrate over entity structs; there is no migrations package and no raw `CREATE TABLE` in `InitSchema`). Keep field tags Postgres-ready (TIMESTAMPTZ via `time.Time`, BIGINT via `int64`, named index tags).

Equivalent Postgres-ready DDL the entity must map to:

```sql
CREATE TABLE ai_query_logs (
    id            VARCHAR(64) PRIMARY KEY,
    user_id       VARCHAR(36) NOT NULL REFERENCES users(id),
    question      VARCHAR(2048) NOT NULL,
    generated_sql TEXT,
    executed_sql  TEXT,
    status        VARCHAR(32) NOT NULL,   -- ok | rejected | llm_error | exec_error
    reject_reason VARCHAR(256),
    row_count     BIGINT NOT NULL DEFAULT 0,
    duration_ms   BIGINT NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_ai_query_logs_user    ON ai_query_logs(user_id);
CREATE INDEX idx_ai_query_logs_status  ON ai_query_logs(status);
CREATE INDEX idx_ai_query_logs_created ON ai_query_logs(created_at);
```

### Part E — Wiring

Wire in `wire.go` mirroring the existing assembly: construct `NewVitessSQLGuard(nil)` (default resolver), construct the LLM client from config, build the aiquery service, pass it into `controllers.NewControllers` (add a field on `Controllers`). Register the route in a new `backend/internal/interfaces/rest/router/routes/ai_query.go` mirroring `RegisterSupplyChainRoutes`, hung under the same authenticated `/api/v1` group as supply-chain routes.

## REST surface

```
POST /api/v1/ai-query        # { "question": "上个月哪个门店报损最多" }
```

Canonical success response (mirror `responses.Success`):

```json
{
  "question": "上个月哪个门店报损最多",
  "sql": "select store_id, count(*) from stock_damages where store_id in ('store_a') group by store_id",
  "columns": ["store_id", "cnt"],
  "rows": [{ "store_id": "store_a", "cnt": 12 }],
  "row_count": 1
}
```

Use the controller pattern in `controllers/supply_chain.go`: `actorScopeFromGin(ctx)`, `ctx.GetString("user_id")`, and `responses.*`. Map guard rejections to `responses.BadRequest` with a stable code (e.g. `UNSAFE_SQL` / `UNSUPPORTED_QUERY`); map missing-config / LLM failure to a 4xx/5xx that never leaks keys.

## Hard constraints

1. REUSE the existing `aiquery.SQLGuard` / `VitessSQLGuard` — do **not** rewrite, fork, or weaken the parser, blacklist, or scope injection.
2. LLM output is **untrusted**. The guard is the only thing between it and the DB. Every execution path MUST pass through `Inject`. There must be **no raw-execute bypass**, no debug flag that skips the guard, and no string concatenation of LLM output into SQL.
3. Execution is **read-only**: only the guard-approved `SELECT` runs; enforce a hard row cap and a per-request context timeout.
4. The actor's `ActorScope` from the request flows into `Inject`; org-scoped actors get store-filtered results, global actors do not — same row-level model as `scopes.ApplyStoreScope`.
5. v1 supports **single-table** queries only; surface a clear "暂不支持跨表查询" error when the guard reports multi-table. Do not attempt to extend `buildScopePredicate`.
6. LLM provider is pluggable via the `LLMClient` interface; provider/model/endpoint/key via env or `config.toml`. No secrets committed; fail closed when unconfigured.
7. New DDL is added to `sqlite.InitSchema` via an entity + AutoMigrate; Postgres-ready conventions (TIMESTAMPTZ/NOW/BIGINT, named FK + index). No migrations package.

## Don't touch

- The `aiquery` guard internals (`sqlguard_vitess.go` parser/blacklist/scope logic)
- The existing `conversation` 录单 usecase
- `scopes/data_scope.go`
- Frontend code
- Existing workflow / audit / settlement schemas

## Acceptance checklist

1. ✅ `POST /api/v1/ai-query` returns columns + rows for a valid single-table NL question, with the safe SQL echoed back.
2. ✅ Every execution path routes LLM output through `SQLGuard.Inject`; a test proves no code path executes un-injected SQL.
3. ✅ Blacklisted SQL (DROP/UPDATE/DELETE/INSERT/ALTER/TRUNCATE) from the LLM is rejected and never executed.
4. ✅ A non-SELECT statement from the LLM is rejected.
5. ✅ A multi-table / JOIN candidate is rejected with the "暂不支持跨表查询" message (guard's `multi-table queries not supported`).
6. ✅ Scope isolation holds: an org-scoped actor for store A only sees store A rows; a global actor sees all — verified against `stock_damages`/`order_requests`.
7. ✅ When no LLM is configured, the endpoint fails closed with a clear error and executes nothing.
8. ✅ `ai_query_logs` rows are written for ok / rejected / llm_error / exec_error outcomes; DDL stays Postgres-ready.
9. ✅ A swapped fake `LLMClient` in tests drives the full guard+execute path deterministically without a network call.
10. ✅ No API key or secret appears anywhere in the patch.
11. ✅ `go test ./...` passes with coverage for guard-reject paths (blacklist, non-SELECT, multi-table), scope injection (org vs global), and read-only execution.

## Deliverable format

Single `unified diff patch` with `a/` `b/` prefixes; do not write files directly. End with `Verification Notes` + `Open Questions`.

## Reference docs

- `docs/supply-chain-extension.md` §7 (AI Text-to-SQL boundary), §3 (Data Scope)
- `backend/internal/domain/aiquery/sqlguard.go` / `sqlguard_vitess.go`
- `backend/internal/infrastructure/persistence/scopes/data_scope.go`
- `backend/internal/interfaces/rest/controllers/supply_chain.go` (controller + `actorScopeFromGin` + `responses.*`)
- `backend/internal/interfaces/rest/router/routes/supply_chain.go` (route registration)
- `backend/internal/infrastructure/persistence/sqlite/schema.go` (`InitSchema` AutoMigrate)
- `backend/wire.go` (`ProvideRepositories`, `NewControllers`, OIDC config-loading pattern)
