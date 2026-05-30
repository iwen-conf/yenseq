# Brief 11 — Frontend: AI 数据问答与分析页面 (v1)

**Assignee:** Gemini
**Type:** Frontend feature
**Estimated scope:** 1 React 19 route module (`features/ai-query/`) + 1 typed API client + nav entry + Playwright specs
**Prereqs:** Brief 10 backend `POST /api/v1/ai-query` (confirm the exact response shape from `controllers/ai_query.go` before coding)

## Background

The backend exposes a single endpoint that takes a natural-language business question, has an LLM generate a single-table `SELECT`, forces it through an existing SQL-safety guard (scope injection + blacklist + read-only), executes it, and returns columns + rows + the safe SQL.

This is a **new** "数据问答/分析" surface. It is **distinct from the existing `/chat` 快速录单 chat** (the rule-based document-entry conversation in `ui/src/features`). Do not extend or restyle `/chat`; build a separate route. Wording on this page is about *querying/analyzing* data, never about creating documents.

## Goal (1 sentence)

A user types a business question (e.g. "上个月哪个门店报损最多"), submits it, and sees the returned rows as a sortable table plus a simple chart, with the executed SQL shown for transparency — all scoped automatically to what their role is allowed to see.

## In scope

### Page (under `ui/src/features/ai-query/`)

1. **Question input** — a single prompt field + submit button (Enter to submit, Shift+Enter for newline). Show a few example questions as one-click chips.
2. **Result table** — render `columns` + `rows` generically (the shape is dynamic; do not hardcode column names). Client-side sort by column. Loading / empty / error states.
3. **Simple chart** — when the result has one categorical column + one numeric column, render a basic bar chart from the rows. If the shape is not chartable, hide the chart and show the table only. Use a lightweight charting approach already available in the repo; if none exists, keep it minimal (e.g. CSS/SVG bars) rather than pulling a heavy dependency — flag the choice in Open Questions.
4. **SQL transparency panel** — a collapsible panel showing the `sql` the backend executed (read-only, for trust). Label it clearly as the scoped/executed query.
5. **Query history (session-local)** — keep recent questions in component/`localStorage` state so the user can re-run; no backend history endpoint is assumed.

### API client

6. **`ui/src/lib/api/resources/ai-query.ts`** — typed wrapper using the existing `client.ts` + `unwrap`/`Envelope` pattern (mirror `master-data.ts`). One method:
   ```ts
   aiQueryApi.ask(question: string, signal?: AbortSignal): Promise<AIQueryResult>
   ```
   where `AIQueryResult = { question: string; sql: string; columns: string[]; rows: Record<string, unknown>[]; row_count: number }` (confirm against backend).

### Nav + routing

7. Register a new route in `ui/src/app/router.tsx` and add a sidebar entry in `ui/src/shell/sidebar/nav-items.ts` (e.g. `{ key: 'ai-query', label: '数据问答', to: '/ai-query', icon: <a Lucide icon> }`), placed near `快速录单` but clearly separate from it.

## State management

- Use TanStack Query (`useMutation`) for the ask call; do not cache stale results across different questions.
- Cancel in-flight requests via `AbortSignal` when a new question is submitted.
- No optimistic rendering — wait for the server response.

## UX rules

1. **Untrusted-by-design framing**: present results as "AI 生成的查询结果"; always show the executed SQL panel so the user can sanity-check what ran.
2. **Scope is server-enforced**: do not attempt any client-side row filtering or scope logic — the backend already scopes by the caller's role. Just render what comes back.
3. **Graceful rejection**: when the backend rejects a question (unsafe SQL, unsupported cross-table query, LLM unconfigured), show the backend's message in a non-alarming inline banner, not a crash. Specifically surface 跨表查询 rejections as "暂不支持跨表查询，请换一个针对单个数据表的问题".
4. **No silent failure**: every error path renders a recoverable state with a retry affordance.

## Out of scope

- The existing `/chat` 快速录单 conversation (do not touch)
- Any cross-table / JOIN UI affordance (backend v1 is single-table only; cross-table BI is the dashboard briefs 14/15)
- Saved-query management / sharing / export
- Editing or hand-writing SQL in the UI (the panel is read-only display)
- Streaming / token-by-token rendering

## Don't touch

- `ui/src-vue/**`
- Backend Go code
- The existing `/chat` feature internals
- Existing master-data / supply-chain feature internals except for importing shared types/utilities

## Acceptance checklist

1. ✅ A new `/ai-query` route exists, is registered in `router.tsx`, and is reachable from the sidebar, separate from `快速录单`.
2. ✅ Submitting a question calls `POST /api/v1/ai-query` and renders the returned rows in a generic table that adapts to dynamic columns.
3. ✅ A chartable result (one categorical + one numeric column) renders a simple bar chart; a non-chartable result hides the chart cleanly.
4. ✅ The executed SQL is shown in a collapsible, read-only transparency panel.
5. ✅ Loading, empty, and error states are all present and recoverable.
6. ✅ A cross-table rejection from the backend renders the "暂不支持跨表查询" inline banner without crashing.
7. ✅ In-flight requests are cancelled when a new question is submitted (AbortSignal).
8. ✅ Session-local question history lets the user re-run a previous question.
9. ✅ No client-side scope/row filtering is added; the UI renders backend results verbatim.
10. ✅ `cd ui && npm run typecheck && npm run build` pass; no new ESLint warnings.
11. ✅ Playwright specs cover: happy path (table + chart), a rejected/unsupported question, and the loading→result transition with a mocked API.

## Deliverable format

Single `unified diff patch` with `a/` `b/` prefixes; do not write files directly. End with `Verification Notes` + `Open Questions`.

## Reference docs

- `tasks/delegations/01a-frontend-supply-chain-documents.md` (frontend house style, state management, routing/nav patterns)
- `tasks/delegations/10-backend-ai-query.md` (the backend contract this consumes)
- `ui/src/lib/api/resources/master-data.ts` (API client style: `client` + `unwrap` + `Envelope`)
- `ui/src/shell/sidebar/nav-items.ts` (nav registration)
- `docs/supply-chain-extension.md` §7 (why scope is server-side and SQL is shown for trust)
