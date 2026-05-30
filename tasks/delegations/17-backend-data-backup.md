# Brief 17 — Backend: Full data export + 网盘 backup endpoint (v1)

**Assignee:** Codex
**Type:** Backend additive
**Estimated scope:** backup-snapshot endpoint + attachment manifest + download wiring
**Prereqs:** None

## Why this brief exists

The product requirement says **「数据层面：网盘存储完整的数据」**. The platform fact (verified against the LazyCat manifest spec): only `/lzcapp/var` and `/lzcapp/cache` survive a restart, and the live DB already runs from a persistent path (`lzc-manifest.yml` routes `/api/` to `exec://8115,/lzcapp/pkg/content/backend --db /lzcapp/var/backend.db`). So the **live business DB is already on permanent storage** — that part needs no change.

The locked interpretation (confirmed with the product owner): "完整数据存网盘" means a **full-data export / backup that the user can save to the 懒猫网盘** — not turning transactional tables into 网盘 JSON/CSV files (which would lose indexes, transactions, and concurrency). The 网盘 destination is reached through the existing file-picker **inject**, which intercepts standard browser download/save. This brief delivers the backend export; no inject changes are needed (`lzc-manifest.yml` already configures `lzc-file-chooser-inject.js`).

## Goal (1 sentence)

An `owner` / `admin` can trigger a single full-data backup download (DB snapshot + a manifest of referenced attachments) that streams with a standard `Content-Disposition: attachment` so the LazyCat inject lets the user save it to local **or** 懒猫网盘.

## In scope

### 1. Backup snapshot endpoint

```
POST   /api/v1/admin/backups            # create + stream a backup archive (admin/owner only)
GET    /api/v1/admin/backups/manifest   # JSON: what a backup would contain (counts, sizes) — cheap preview
```

A backup archive is a single downloadable file (recommended: a `.zip` or `.tar.gz`) containing:
1. **A consistent SQLite snapshot** of the live DB. Do **not** copy the live file byte-for-byte while it may be mid-write — use SQLite's online backup / `VACUUM INTO` to produce a consistent point-in-time copy, then add it to the archive. Verify the GORM/driver path in `backend/internal/infrastructure/persistence/sqlite` and `wire.go::ProvideDB` before choosing the snapshot mechanism; the DB path comes from the `--db` flag / `SQLITE_DSN`.
2. **Referenced attachments**: the files under the upload dir that are still referenced (reuse the existing reference-resolution pattern in `settlement_attachment.go::listReferencedSettlementAttachmentFiles`). Include a `manifest.json` describing each file (stored name, original name, size, biz reference).

The endpoint sets:
```
Content-Type: application/zip            (or application/gzip)
Content-Disposition: attachment; filename="cloudpsi-backup-<UTC-timestamp>.zip"
```
mirroring the existing pattern in `dashboard_export.go::ExportDashboardOperationsReport` (`ctx.Header("Content-Disposition", ...); ctx.Data(...)`).

### 2. Manifest preview

`GET /admin/backups/manifest` returns counts + estimated sizes without building the archive:
```json
{
  "db_path": "backend.db",
  "db_size_bytes": 0,
  "attachment_count": 0,
  "attachment_total_bytes": 0,
  "generated_at": "2026-05-29T00:00:00Z"
}
```

### 3. Restore is OUT of scope

This brief is export/backup only. Restore (re-importing a snapshot) is a separate, higher-risk operation — file it as an Open Question, do not implement it here.

## Hard constraints

1. Admin/owner only. Gate at the route layer with the existing admin middleware (verify how `/api/v1/admin/*` routes are currently protected before adding — read `backend/internal/interfaces/rest/router` and the admin route group). Do not invent a new auth mechanism.
2. The DB snapshot must be **consistent** — never archive a raw live `.db` that may be mid-transaction. Use `VACUUM INTO` or the SQLite online backup API into a temp file, archive that, then clean up the temp file.
3. Stream/clean up: build the archive in a temp location (under the existing upload dir base or `os.TempDir()`), stream it, then remove it. Do not leak temp files; mirror the cleanup discipline in `settlement_attachment.go`.
4. **No 网盘-specific backend code.** The archive downloads via standard `Content-Disposition: attachment`; the LazyCat inject (already configured in `lzc-manifest.yml`) handles the 本地/网盘 save dialog in the browser. Do **not** write directly to `/_lzc/files/...` from Go — that bypasses the inject contract documented in `docs/supply-chain-extension.md` §8.3.
5. The live DB and its `--db` path are unchanged. This brief reads a snapshot; it does not move or repoint the live database.
6. Postgres-readiness note: the snapshot mechanism is SQLite-specific today. Guard it so a future Postgres deployment can swap in `pg_dump` without changing the REST contract — put the abstraction seam (a `Backuper` interface or equivalent) in place and note the Postgres path as future work in Open Questions.
7. No secrets in the archive beyond what the DB already contains; do not bundle `config.toml` / JWT secret / env into the backup.

## Don't touch

- `lzc-manifest.yml` (inject already configured)
- The live DB path / `ProvideDB` wiring
- Frontend code (the download is triggered by a standard link/button; a small admin-console button can be a follow-up frontend task, noted in Open Questions)
- Existing settlement attachment endpoint contract (reuse its helpers read-only)

## Acceptance checklist

1. ✅ `POST /api/v1/admin/backups` as `owner`/`admin` streams a single archive with `Content-Disposition: attachment`.
2. ✅ A non-admin role receives 403.
3. ✅ The archived DB is a consistent snapshot (produced via `VACUUM INTO` / online backup, not a raw mid-write copy) and opens as a valid SQLite DB.
4. ✅ The archive includes referenced attachments + a `manifest.json` with stored name / original name / size.
5. ✅ `GET /api/v1/admin/backups/manifest` returns counts + sizes without building the archive.
6. ✅ Temp files used to build the archive are removed after the response (no leak on success or error).
7. ✅ No backend code writes to a 网盘 path directly; download relies on the standard attachment disposition + inject.
8. ✅ A `Backuper` seam exists so Postgres `pg_dump` can be added later without changing the REST contract.
9. ✅ `go test ./...` passes, covering the manifest endpoint, the admin gate (403 path), and snapshot validity.

## Deliverable format

`unified diff patch` (`a/` `b/` prefixes). End with `Verification Notes` + `Open Questions` (cover restore, the Postgres snapshot path, and whether an admin-console download button should be a paired frontend task).

## Reference docs

- `docs/supply-chain-extension.md` §8 (file inject constraints), §9 (Postgres-ready)
- `lzc-manifest.yml` (inject + `--db` route — already configured)
- `backend/internal/interfaces/rest/controllers/dashboard_export.go` (attachment download + `ctx.Data` pattern)
- `backend/internal/interfaces/rest/controllers/settlement_attachment.go` (referenced-file resolution + temp cleanup discipline)
- `backend/wire.go` (`ProvideDB`, upload-dir config, admin wiring)
- `backend/internal/infrastructure/persistence/sqlite` (DB open path / driver)
