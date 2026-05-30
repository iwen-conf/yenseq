# Brief 15 — Frontend: Multi-dimension BI dashboard page (v1)

**Assignee:** Gemini
**Type:** Frontend feature (replace dashboard placeholder)
**Estimated scope:** real `/dashboard` page with dimension/date selectors + lazy-loaded charts + drill-down + TanStack Query data layer + Playwright
**Prereqs:** Backend brief 14 `/api/v1/bi/*` endpoints (build against their documented chart-ready shapes); backend brief 18 `GET /api/v1/me/scope` (the scope-aware store/region selector source)

## Background

The `/dashboard` route is currently a placeholder: `router.tsx` lazy-imports `@/app/pages/dashboard-placeholder`, and the nav entry `经营看板 → /dashboard` already exists in `ui/src/shell/sidebar/nav-items.ts`. There is no real dashboard.

`recharts@^2.15.0` is **already a dependency** in `ui/package.json` but is **imported nowhere** — so it currently ships in **no** bundle. The moment you import it eagerly you pay for the whole charting lib in the default chunk. It must stay behind a dynamic import / lazy route, mirroring how brief 05 keeps `@zxing/browser` behind a dynamic import.

This page consumes the backend BI endpoints from brief 14 (`/api/v1/bi/sales|purchase|inventory`), which are scope-safe: org-scoped users receive only their own stores'/region's aggregates. The UI must respect that — never offer store options the user cannot access.

This is the curated BI dashboard, distinct from any AI free-form query UI (briefs 10/11).

## Goal (1 sentence)

`/dashboard` is a real multi-dimension dashboard with dimension + date-range selectors, line/bar/pie charts, and store/region/category drill-down — with the charting library isolated in its own dynamic chunk and org-scoped users seeing only data they are permitted to see.

## In scope

- Replace the `DashboardPage` placeholder import in `ui/src/app/router.tsx` with the real page (keep the `/dashboard` route path and the existing nav entry intact).
- **Controls:** dimension selector (`by store / region / time / product / category / supplier-customer` — only the dimensions the backend actually serves), date-range picker (reuse `react-day-picker` / existing date utilities), and a time-bucket toggle (`day / week / month`) where applicable.
- **Charts:** at least line (trend over time), bar (grouped-by-dimension comparison), and pie (composition share). All chart components live behind a dynamic import (see constraints).
- **Drill-down:** clicking a store/region/category point narrows the active dimension/filter and refetches (e.g. region → its stores; category → subcategories/products).
- **Data layer:** TanStack Query (`@tanstack/react-query`, already a dep) keyed by `{ endpoint, group_by, bucket, from, to }`; loading / empty / error states for every panel.
- **Scope-aware UI:** the store/region selector only lists options the current actor can access. Fetch these from **`GET /api/v1/me/scope`** (brief 18), which returns `{ mode, store_ids, org_node_ids, stores:[{id,name}] }` — a global actor gets all stores, an org actor gets only theirs. Do not derive scope from `/api/v1/me` (it returns the raw `User` only, no memberships). Do not render selector options for stores outside `me/scope`; the backend also rejects them, but the UI must not offer them.

## Component / file shape

- New feature folder, e.g. `ui/src/features/dashboard/` with the page, hooks, and chart components.
- Chart components imported via `React.lazy` (or a dynamic `import()` inside the page), so recharts lands in a **separate chunk** loaded only when the dashboard renders.
- Full TypeScript types for every BI response; no `any`.

## Hard constraints

1. **Charting lib behind a dynamic import.** `recharts` must NOT enter the default/entry bundle. Wrap chart components in `React.lazy` / dynamic `import()` so Vite emits a separate chunk; mirror brief 05's `@zxing` discipline. Verify in the build output.
2. **Respect scope in the UI.** Org-scoped users must not see store/region selector options outside their access. Never request a store the user cannot access.
3. **Do not change the legacy `/dashboard/*` API contract** or assume new shapes beyond what brief 14 documents. Build the BI panels against the `/bi/*` chart-ready series; if you also surface legacy overview/trends/alerts data, consume their existing shapes unchanged.
4. TanStack Query for all data; every panel has explicit loading / empty / error UI.
5. Full TypeScript types; no `any`. No new ESLint warnings.
6. Keep the `/dashboard` route path and the `经营看板` nav entry; only swap the placeholder for the real page.
7. Money values are `*_cents` from the API — format to currency in the view layer; do not mutate raw values.

## Out of scope

- Backend BI endpoints themselves (brief 14).
- AI free-form natural-language query UI (briefs 10/11).
- Adding a new charting dependency (recharts is already present — use it).
- CSV/PDF export of charts.
- Saved/custom user-defined dashboard layouts.

## Acceptance checklist

1. ✅ `/dashboard` renders the real multi-dimension dashboard; the placeholder import is gone and the nav entry still works.
2. ✅ Dimension selector, date-range picker, and time-bucket toggle drive refetches via TanStack Query.
3. ✅ Line, bar, and pie charts render from `/bi/*` series.
4. ✅ Drill-down by store / region / category narrows the query and refetches.
5. ✅ Every panel shows loading / empty / error states correctly (verified with mocked API).
6. ✅ Org-scoped users see only store/region selector options they can access; no request is made for an inaccessible store.
7. ✅ `recharts` is confirmed in a **separate dynamic chunk** in the Vite build output, not the entry/default bundle.
8. ✅ Playwright covers selector → chart-render → drill-down with mocked BI responses, plus loading/empty/error states.
9. ✅ `cd ui && npm run typecheck && npm run build` pass; build output confirms the chart chunk is split.
10. ✅ No new ESLint warnings; full types, no `any`.

## Deliverable format

Single `unified diff patch` with `a/` `b/` prefixes; do not write files directly. End with `Verification Notes` (chart-chunk confirmation from build output, scope-option behavior) + `Open Questions`.

## Reference docs

- `tasks/delegations/05-frontend-scanner-camera.md` (frontend house style + dynamic-import discipline)
- `tasks/delegations/14-backend-bi-dashboard.md` (BI endpoint shapes + scope model)
- `ui/src/app/router.tsx` (`DashboardPage` placeholder import to replace)
- `ui/src/shell/sidebar/nav-items.ts` (`经营看板 → /dashboard` nav entry)
- `ui/package.json` (`recharts` already present; `@tanstack/react-query`, `react-day-picker`)
- `tasks/delegations/10-backend-ai-query.md` (AI query is a separate surface — keep BI distinct)
