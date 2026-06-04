# ONC-Arch T13 — Repos GORM→pgx · asset/workflow group + finish de-gorm

> Step 13 of 16 — completes the repository migration. After this task, NO GORM
> repository remains. HIGH behavioral risk; full regression required. Depends on T12.

## Goal

Migrate the remaining repositories (asset family + workflow family) and their usecases
from GORM to pgx, and clear any cross-group carry-overs left by T11/T12. After T13 every
repository runs on pgx and no usecase imports `gorm.io/gorm`.

## Scope group (this task)

Repos: `assetCategory, asset, assetEvent, assetClaim, assetRepair, assetScrap,
workflowDefinition, workflowInstance, workflowTask`.
Usecases: `asset`, `freightnotification`, `workflow` (the engine usecase), plus
`useradmin`, `aiquery`, `auditlog`, `settlement` if any still hold a `*gorm.DB`
(several core-group services took `db` directly — finish them here), plus any
carry-overs flagged by T11/T12.

## Scope of THIS task (T13 only)

1. **pgx repo impls** for the asset family and workflow family under
   `gateways/persistence/postgres/repository/*.go`, `New<Name>Repository(pool)` →
   `repositories.<Name>`. Preserve query semantics (asset event timelines, workflow
   instance/task lookups by biz type/id, `GetActiveByCode` for definitions).
2. **De-gorm the asset usecase**: its large constructor (asset categories/assets/events/
   claims/repairs/scraps + stores/orgs/users/suppliers) and
   `HandleWorkflowApproved/Rejected(ctx, bizType, bizID, actorID)` move to repos +
   `TxManager`, behavior-identical.
3. **De-gorm freightnotification + workflow engine usecases** similarly. The workflow
   engine reads/writes definitions/instances/tasks and resolves assignees via org/store/
   membership repos — route all through pgx repos + TxManager. Its `WithCallbacks`
   wiring stays intact.
4. **Finish core-group services** still on `*gorm.DB` (`useradmin` uses `WithDB(db)`;
   `aiquery` takes `db` + LLM + guard; `auditlog`, `settlement` take `db`). Migrate each
   to repos/TxManager or, where they run read-only ad-hoc SQL (e.g. aiquery's guarded
   query execution, BI/dashboard aggregations), give them a pgx querier instead of
   `*gorm.DB`. Preserve the AI-query SQL guard behavior exactly (it currently uses a
   Vitess-based guard over the gorm connection — keep the guard semantics; only the
   execution handle changes).
5. **wire**: all repos now pgx; remove the GORM repo constructors from the wiring.
   `ProvideDB` (GORM) may still exist transiently if something non-repo needs it, but
   prefer removing GORM from the repo/usecase wiring entirely here (full GORM/SQLite
   teardown is T16, but repo-level GORM should be gone now).
6. Clear ALL carry-over seams documented by T11/T12. Grep the usecase tree for
   `gorm.io/gorm` — it must be empty (outside any transitional infra slated for T16).

## Inputs

- ONC pgx repo impls.
- cloudpsi: GORM asset/workflow repos, the asset/freight/workflow usecases, remaining
  `*gorm.DB` core services, `aiquery` guard (`domain/aiquery/sqlguard*.go`), wire,
  TxManager (T11), supply-chain pgx work (T12), migrations (T10).

## Constraints

- Deliver a unified diff patch (`a/ b/`). No working-tree edits.
- **Behavioral parity** — asset workflow side effects, workflow engine routing/assignee
  resolution, AI-query SQL guard, audit logging, settlement. Port all `*_test.go` to pgx
  and keep them passing.
- After T13: `grep -rn "gorm.io/gorm" internal/usecase internal/infrastructure/gateways/
  persistence/postgres` returns nothing. (SQLite teardown + any residual GORM is T16.)
- Tree MUST compile and `go test ./...` MUST pass. Don't touch frontend. Real
  `file:line`. English tool interaction.

## Acceptance criteria / output contract

- All asset + workflow repos have pgx impls; no GORM repo remains under the postgres
  gateway; repo wiring in `wire` uses pgx exclusively.
- No `internal/usecase/**` file imports `gorm.io/gorm`.
- AI-query guard semantics preserved (note how the guard now binds to the pgx handle).
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste
  output (note `POSTGRES_DSN`-gated tests).
- A table: each remaining repo/usecase → migrated; confirmation all T11/T12 carry-overs
  are cleared.
- "Open Questions": AI-query guard binding; any residual GORM intentionally left for T16.
- Submit from RUNNING (heartbeat) to trigger review.
