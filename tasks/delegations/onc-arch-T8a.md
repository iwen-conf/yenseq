# ONC-Arch T8a — usecase five-file convention · core group

> Step 8a of 16 (part 1 of the usecase reshaping). Pure intra-package file split to
> match ONC's usecase layout. Zero logic change. Project stays green. Depends on T7.
> Groups: **auth, useradmin, aiquery, conversation, auditlog, settlement**.

## Goal

Reorganize each listed usecase package into ONC's five-file convention, moving code
between files within the SAME package, changing zero behavior.

## ONC five-file convention (reference: internal/usecase/courses/)

Read `/Users/iluwen/Documents/Code/HBuilder/ONC/backend/internal/usecase/courses/`:
- `contract.go` — the `Contract` interface (the public service API) with doc comments.
- `main.go` — the `Service` struct + the constructor `New(...)` + method
  implementations. (ONC's constructor is named `New`, returning `Contract`.)
- `params.go` — all input/parameter structs (e.g. `ListOptions`, `CreateXParams`).
- `results.go` — all output/result structs (e.g. `ListResult`, `CreateXResult`,
  list-item DTOs).
- `errors.go` — sentinel `var Err... = errors.New(...)` declarations.

## cloudpsi current state (this group)

Every package here currently has just `contract.go` + `service.go` (auth also has
`oidc.go`; keep `oidc.go` as-is — it's an auth sub-concern, not part of the split):
- `auth/` (contract.go 45L, service.go 286L, oidc.go)
- `useradmin/`, `aiquery/`, `conversation/`, `auditlog/`, `settlement/`
- `settlement/contract.go` is 70L — likely already carries param/result types to extract.

cloudpsi's existing constructor is `NewService(...)` returning `Contract` (NOT ONC's
`New`). **Keep the existing `NewService` name** to avoid churn across wire/controllers
(ONC uses `New`, but renaming the constructor would ripple into the DI layer; that's
out of scope here). Document this intentional deviation. The FILE layout matches ONC;
the constructor name stays cloudpsi's.

## Scope of THIS task (T8a only)

For EACH of: `auth`, `useradmin`, `aiquery`, `conversation`, `auditlog`, `settlement`:
1. Keep `contract.go` as the interface home (trim any param/result struct out of it
   into `params.go`/`results.go` if present).
2. Rename `service.go` → `main.go`; it keeps the `Service` struct, `NewService(...)`
   constructor, and all method bodies. (Pure file rename + moving types out.)
3. Create `params.go`: move all input parameter structs (the `...Params`, `...Options`,
   request DTOs) here.
4. Create `results.go`: move all output/result structs (the `...Result`, list-item /
   detail DTOs) here.
5. Create `errors.go`: move all package-level sentinel errors
   (`var Err... = errors.New(...)`) here. If a package inlines `errors.New("CODE")` at
   call sites rather than declaring sentinels, do NOT manufacture new sentinels — leave
   call sites as-is and create an `errors.go` only if there are existing package-level
   error vars to relocate. (Faithful-but-minimal; note empty cases.)
6. If a package genuinely has no params/results/errors to extract, create the file only
   if ONC would (ONC always has the files for courses, but smaller usecases may legitimately
   omit some). Prefer matching ONC: create the file with the `package` decl even if it
   ends up holding only one or two types. Skip a file ONLY if it would be entirely empty;
   note skips.

## Inputs

- This group's current `contract.go` + `service.go` files.
- ONC reference: `internal/usecase/courses/{contract,main,params,results,errors}.go`.

## Constraints

- Deliver a unified diff patch (`a/ b/`). No working-tree edits.
- Same package per folder, so NO cross-package import changes expected. If any arise,
  list them (signals an accidental behavior change).
- Keep constructor name `NewService`. Pure file reorg, zero logic change. Keep GORM +
  SQLite. No new deps. Don't touch frontend. Real `file:line`. English tools.

## Acceptance criteria / output contract

- Each of the 6 packages has ONC-style files (`contract.go`, `main.go`, plus
  `params.go`/`results.go`/`errors.go` where non-empty); no `service.go` remains.
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste output.
- A per-package table: which types moved to params/results/errors, which files were
  skipped as empty.
- "Open Questions": the kept `NewService` name; any package that legitimately omits a file.
- Submit from RUNNING (heartbeat) to trigger review.
