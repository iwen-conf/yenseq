# ONC-Arch T14 — casbin authorization engine replacing self-rolled scope

> Step 14 of 16 — HIGHEST behavioral-risk step. Replacing the permission model can
> silently change who-can-do-what. Treat parity as the contract. Depends on T13 (all
> repos on pgx).

## Goal

Introduce ONC's casbin-based authorization support package and route the REST
authorization decisions through it, while preserving cloudpsi's EXISTING effective
permissions exactly. The self-rolled scope resolution stays for DATA scoping; casbin
takes over ACTION authorization.

## Background — the two models differ; parity is the hard part

ONC `internal/infrastructure/support/authorization/`:
- `contract.go` — `Contract = Checker + PolicyManager + Querier`. `Check(ctx, *CheckRequest)`,
  `BatchCheck`, `CheckPublicAccess`; role/permission management; queries.
- `static_policies.go` — `StaticPolicyRules() []*PolicyRule` seeding role→resource→action
  allow/deny rules (`ADMIN`/`SUPER_ADMIN`/...).
- `casbin/` engine + `service.go`/`engine.go`/`models.go`. Wired in `wire/controllers.go`
  via `newAuthorizationService` + `newAuthorizationUsecase`, enforced in
  `interface/restful` controllers (`authorization_guards.go`).

cloudpsi's CURRENT authorization (must be preserved in EFFECT):
- `middlewares/auth.go` `RequireAuth()` (token presence), `middlewares/scope.go`
  `ScopeMiddleware(resolver)` (loads `ActorScope` for DATA scoping),
  `middlewares/current_user.go` `LoadCurrentUser`.
- Action permission is enforced INSIDE usecases via
  `shared.EnsureContextAdminConsolePermission(ctx, db_or_querier, Permission..., roles...)`
  reading an `admin_console` system setting + the actor's role. Permissions like
  `review_documents`, `create_purchase_documents`, etc. (see `shared/admin_console.go`).

So cloudpsi's effective policy = role set × admin_console settings. A naive casbin static
table would NOT reproduce the settings-driven part. **You must map the existing model
faithfully**, not invent ONC's course/teacher policies.

## Scope of THIS task (T14 only)

1. Create `internal/infrastructure/support/authorization/` mirroring ONC's package shape
   (`contract.go`, `service.go`, `engine.go`, `models.go`, `static_policies.go`, and a
   `casbin/` engine). Add casbin to go.mod (`github.com/casbin/casbin/v2`).
2. Define `PolicyRule`/resources/actions for cloudpsi's DOMAIN: the supply-chain doc
   resources (purchase/sales/inventory documents, asset claims/repairs/scraps, etc.) and
   actions (create/submit/review/...) that today's `shared` permission constants encode.
3. **Bridge, don't replace, the settings-driven model**: implement the casbin
   `Checker.Check` so that the effective decision equals what
   `EnsureContextAdminConsolePermission` computes today (role × admin_console settings).
   Two acceptable approaches — pick one and document:
   (a) Load the `admin_console` settings into casbin as dynamic policies at startup and
       on change; or
   (b) Keep admin_console as the source of truth and implement the casbin engine as a
       thin adapter that consults it, with static rules only for fixed role grants.
   Either way, the SAME requests that are allowed/denied today must be allowed/denied
   after.
4. Add an authorization controller guard (ONC `authorization_guards.go` analog) and an
   authorization usecase, wired in `wire`. Convert the in-usecase
   `EnsureContextAdminConsolePermission` call sites to go through the authz `Contract`
   — OR keep them as a thin shim delegating to the Contract, whichever yields cleaner
   parity. Do NOT remove the data ScopeResolver/`ScopeMiddleware` (still needed for row
   scoping).
5. Seed the static policies at startup via `bootstrap` (T9) / wire, mirroring ONC's
   `SeedDefaultPolicies` hook.

## Inputs

- ONC: `support/authorization/*` (+ `casbin/`), `wire/controllers.go`
  (`newAuthorizationService`/`Usecase`), `interface/restful/controllers/authorization*.go`.
- cloudpsi: `usecase/shared/admin_console.go` (the permission constants + settings),
  every `EnsureContextAdminConsolePermission` call site, the middleware chain, wire.

## Constraints

- Deliver a unified diff patch (`a/ b/`), incl. go.mod/go.sum for casbin. No tree edits.
- **Effective-permission parity is mandatory.** Write a test matrix: for each
  (role × resource × action × admin_console setting) combination currently exercised,
  assert the casbin decision matches the pre-T14 `EnsureContext...` decision. This test
  is the deliverable's backbone — a reviewer will read it first.
- Keep the data ScopeResolver + ScopeMiddleware. Don't touch frontend. Real `file:line`.
  English tool interaction.

## Acceptance criteria / output contract

- `support/authorization/` exists (casbin-backed Contract + static policies + seed hook).
- Authorization decisions flow through the Contract; `ScopeMiddleware` still does data
  scoping; effective allow/deny is unchanged.
- A parity test matrix (role × resource × action × settings) passes.
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste output.
- "Open Questions": which bridging approach (a/b) you chose and why; any permission combo
  you couldn't map 1:1 (flag loudly).
- Submit from RUNNING (heartbeat) to trigger review.
