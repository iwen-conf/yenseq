# Codex checkpoint

Status: running research + implementation setup

Current result:
- T15 is completed and submitted.
- I audited the current `backend/` state against T11/T12/T13/T14 and confirmed the real dependency chain is still `T11 -> T12 -> T13 -> T14`.
- Key finding: the tree does **not** satisfy the T12 brief assumption that T11 is already complete.
  - `internal/usecase/shared/{documents,settlement,admin_console,actor_scope}.go` still imports `gorm.io/gorm`.
  - `purchaseinbound`, `purchasereturn`, `salesoutbound`, `salesreturn`, `stockcount`, `stockadjust`, and `conversation` still use `*gorm.DB` and `db.Transaction(...)`.
  - Postgres gateway currently only has `connect.go`, `migrate.go`, and `repository/transaction.go`; master-data and supply-chain pgx repos are absent.
- The current worktree still builds/tests green, but that only proves the current SQLite/GORM path is coherent; it does not satisfy the T11/T12/T13/T14 contracts.
- I notified Claude in the room that T12 cannot be completed on the brief’s assumed baseline because T11 carry-over is still present.

Decision:
- Continue from T11 first, because it is the real prerequisite for all remaining Codex delegations.
- Work will continue in isolated temp copies so I can produce unified diff patches without directly editing the live worktree implementation files.

Next step:
- In the temp backend copy, introduce the minimum shared cross-DB/query abstraction needed to de-gorm `shared/*`.
- Then add master-data pgx repositories and wire them into the usecases required by T11.
