# Brief 18 — Backend: Current-actor scope / accessible-stores endpoint (v1)

**Assignee:** Codex
**Type:** Backend additive (small)
**Estimated scope:** 1 read-only endpoint exposing the current actor's resolved scope (accessible stores + mode)
**Prereqs:** None — `ScopeMiddleware` already populates `ActorScope` in context for every authed request

## Why this brief exists

The frontend BI dashboard (Brief 15) needs to render a **store/region selector limited to what the current user may access**, but `GET /api/v1/me` returns only the raw `User` object — no `user_store_memberships`, no `actorScope`. Brief 01a and Brief 16 both document this limitation, and Brief 13 worked around it by gating on `role` only and letting the backend return `FORBIDDEN`. For BI that workaround is not enough: the UI must *list* the accessible stores to populate a selector, not just react to a 403.

Good news — the data already exists server-side. `ScopeMiddleware(rm.scopeResolver)` runs on the authed group (`router_manage.go` line 54) and sets `authdomain.CtxKeyActorScope` to a fully resolved `*ActorScope{ UserID, BaseRole, Mode, OrgNodeIDs, StoreIDs, WarehouseIDs }` (`internal/domain/auth/scope.go`). This brief exposes a thin read of that already-computed scope, plus the human-readable store names, so the frontend can build a scoped selector.

## Goal (1 sentence)

An authenticated user can `GET /api/v1/me/scope` and receive their resolved scope mode plus the list of stores (id + name) they are allowed to see, so the frontend can render scope-correct selectors instead of guessing or over-offering.

## In scope

### Endpoint

```
GET /api/v1/me/scope
```

Response (mirror `responses.Success`):

```json
{
  "mode": "org",                       // "global" | "org"  (from ActorScope.Mode)
  "base_role": "store_manager",        // from ActorScope.BaseRole
  "store_ids": ["store_a"],            // from ActorScope.StoreIDs
  "org_node_ids": ["org_store_a"],     // from ActorScope.OrgNodeIDs
  "stores": [                           // resolved id+name for selector rendering
    { "id": "store_a", "name": "门店A" }
  ]
}
```

Semantics:
- `mode = "global"` → the actor sees everything. Return `mode: "global"` and the **full** store list (so a global actor's selector lists all stores). Do not return an empty list for global actors.
- `mode = "org"` → return only the actor's `StoreIDs` (and their resolved names). Region/org context comes from `OrgNodeIDs`.
- `stores[]` is built by resolving the scope's store IDs (or all stores for global) to `{id, name}` via the existing store repository.

### Implementation

- Add `GetCurrentUserScope` to `controllers/user_admin.go` (next to the existing `GetCurrentUser`), reading the scope via `actorScopeFromGin(ctx)` (defined in `controllers/supply_chain.go`). The scope is already in context — do **not** re-resolve memberships in the controller.
- For `mode=org`, resolve store names from `repos.Stores` (e.g. `GetByID` per `StoreIDs`, or a batch list); for `mode=global`, list all stores via the existing store repo list method (verify the real method name in `repositories.StoreRepository` before coding).
- Register the route in `internal/interfaces/rest/router/routes/user_admin.go` next to `r.GET("/me", c.GetCurrentUser)` as `r.GET("/me/scope", c.GetCurrentUserScope)`.

## Hard constraints

1. Read-only. This endpoint exposes already-resolved scope; it must not mutate anything and must not re-run heavy membership resolution beyond what `ScopeMiddleware` already did (read `actorScopeFromGin`, then resolve names).
2. Do **not** widen what the browser learns beyond the caller's own scope. A user only ever gets their own accessible stores; never another user's. (Global actors legitimately see all stores — that is their scope.)
3. Reuse the existing `ScopeResolver` / `ActorScope` / `actorScopeFromGin` plumbing. Do not add a parallel resolver or a new middleware.
4. No new tables, no schema change. This is a pure read of existing scope + store master data.
5. Store-name resolution uses the existing `StoreRepository`; verify the actual list/get method names before coding (do not invent).
6. If `actorScopeFromGin` returns `nil` (scope not populated for some reason), fail safe: return `mode:"org"` with an empty store list rather than leaking all stores.

## Don't touch

- `ScopeMiddleware` / `ScopeResolver` internals
- The `/me` (`GetCurrentUser`) contract — add a sibling endpoint, do not change `/me`
- Frontend code
- Any schema / migration

## Acceptance checklist

1. ✅ `GET /api/v1/me/scope` as an org-scoped `store_manager` of store A returns `mode:"org"` with exactly store A in `store_ids` + `stores`.
2. ✅ The same call as a global actor (`owner`/`admin`) returns `mode:"global"` and the full store list.
3. ✅ A store B user does not see store A in their scope response (isolation).
4. ✅ The endpoint performs no writes and adds no new table.
5. ✅ Store names resolve correctly via the existing `StoreRepository` (no fabricated method).
6. ✅ `nil`-scope fail-safe returns an empty store list, never all stores.
7. ✅ `go test ./...` passes with coverage for the org vs global branches and the isolation case.

## Deliverable format

Single `unified diff patch` with `a/` `b/` prefixes; do not write files directly. End with `Verification Notes` + `Open Questions` (e.g. whether region grouping should also return org-node names for a region selector).

## Reference docs

- `backend/internal/domain/auth/scope.go` (`ActorScope` fields)
- `backend/internal/interfaces/rest/middlewares/scope.go` (`ScopeMiddleware` populates `CtxKeyActorScope`)
- `backend/internal/interfaces/rest/controllers/user_admin.go` (`GetCurrentUser` — sibling pattern)
- `backend/internal/interfaces/rest/controllers/supply_chain.go` (`actorScopeFromGin`)
- `backend/internal/interfaces/rest/router/routes/user_admin.go` (route registration; `/me` is here)
- `backend/internal/domain/repositories` (`StoreRepository` — verify list/get method names)
