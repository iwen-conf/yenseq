# ONC-Arch T6 — Rename interface layer interfaces/rest → interface/restful

> Step 6 of 16. Pure directory/import rename to match ONC's singular `interface/restful`.
> Zero logic change. Project stays green. Depends on T5.
> Blast radius: ~66 files import `internal/interfaces/rest`.

## Goal

Rename the REST interface layer from cloudpsi's `internal/interfaces/rest` (plural
`interfaces`) to ONC's `internal/interface/restful` (singular `interface`, suffix
`restful`), moving `controllers/`, `middlewares/`, `router/`, `livesync/` along with it
and fixing every importer.

## Background

- ONC: `internal/interface/restful/{controllers,middlewares,router}/...` — note the
  SINGULAR `interface` directory and the `restful` segment.
  (`/Users/iluwen/Documents/Code/HBuilder/ONC/backend/internal/interface/restful/`).
- cloudpsi: `internal/interfaces/rest/{controllers,middlewares,router,livesync}/...`
  — PLURAL `interfaces`, segment `rest`. ~66 Go files reference this import prefix.

Note: `interface` is a Go keyword, but it is perfectly legal as a *directory/package
path segment* and as a package *import path* — ONC already does exactly this. The
package NAME inside (e.g. `package controllers`, `package router`) is unaffected; only
the path segment `interfaces/rest` → `interface/restful` changes.

## Scope of THIS task (T6 only)

1. Move the directory tree:
   - `internal/interfaces/rest/controllers/**` → `internal/interface/restful/controllers/**`
   - `internal/interfaces/rest/middlewares/**` → `internal/interface/restful/middlewares/**`
   - `internal/interfaces/rest/router/**` → `internal/interface/restful/router/**`
   - `internal/interfaces/rest/livesync/**` → `internal/interface/restful/livesync/**`
     (ONC has no `livesync`; keep cloudpsi's under the new prefix — do not delete it.)
2. Update EVERY import path `cloudpsi-backend/internal/interfaces/rest/...` →
   `cloudpsi-backend/internal/interface/restful/...` across all ~66 files (wire,
   controllers, router, middlewares, tests, and any cross-references).
3. Package names inside files stay the same (`package controllers`, `package router`,
   `package middlewares`, `package livesync`). Do NOT rename packages, only the path.
4. No behavior change. No route changes. No handler changes.

## Inputs

- All files under `internal/interfaces/rest/**`.
- Importers: `grep -rl "internal/interfaces/rest" --include="*.go"` (~66 files).
- ONC path reference: `internal/interface/restful/`.

## Constraints

- Deliver a unified diff patch (`a/ b/`). Capture the moves as delete+add hunks with
  matching content, plus the import-path edits in every referencing file. No tree edits.
- Pure rename. Zero logic change. Keep GORM + SQLite. No new deps.
- Don't touch frontend. Base claims on real `file:line`. English tool interaction.
- This is mechanical but wide — be exhaustive. A single missed importer breaks the build.

## Acceptance criteria / output contract

- `internal/interface/restful/{controllers,middlewares,router,livesync}/**` exist;
  `internal/interfaces/rest/**` no longer exists.
- `grep -r "internal/interfaces/rest"` over `backend/` returns nothing.
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste output.
- "Open Questions": none expected; note anything that wasn't a clean path swap.
- Submit from RUNNING (heartbeat) to trigger review.
