# Brief 05 — Frontend: Barcode scanner + photo upload widgets (v2)

**Assignee:** Gemini
**Type:** Frontend feature (cross-cutting shared widgets)
**Estimated scope:** 2 reusable React 19 components + 1 upload hook + smoke tests
**Prereqs:** None

## Background

`cloudpsi` runs inside the LazyCat browser environment, but the frontend must still use standard browser APIs only. The inject configured in `lzc-manifest.yml` will intercept `<input type="file">` / `showOpenFilePicker()`; this brief must not add any LazyCat-specific branch.

This brief delivers:
1. a reusable barcode scanner button with native `BarcodeDetector` first and JS fallback second
2. a reusable photo uploader based on standard file inputs + preview URLs

## Goal (1 sentence)

Any form can drop in `<BarcodeScanButton />` and `<PhotoUploader />` without special-case platform code, and the heavier scan fallback stays behind a dynamic import.

## In-scope components (under `ui/src/components/shared/`)

### 1. `<BarcodeScanButton />`
- opens a modal dialog
- requests `getUserMedia({ video: { facingMode: 'environment' } })`
- uses native `BarcodeDetector` when available
- lazily imports `@zxing/browser` only when `BarcodeDetector` is unavailable
- provides cancel / retry / permission-denied / manual-input fallbacks
- emits a short Web Audio beep on success (with local mute flag)

### 2. `<PhotoUploader />`
- hidden `<input type="file" multiple accept="image/*">`
- validates count + file size
- generates previews with `URL.createObjectURL`
- supports delete + promote-to-first
- revokes object URLs on unmount / removal

### 3. `usePhotoBatchUpload(endpoint)`
- posts selected files via `multipart/form-data`
- returns per-file upload status and final remote URLs

## Hard constraints

1. No LazyCat-specific runtime branches.
2. Keep `@zxing/browser` behind a dynamic import so the default bundle does not pay for it eagerly.
3. Full TypeScript types; no `any`.
4. Scan dialog remains keyboard-accessible (`Enter`, `Esc`) and iOS-friendly (`playsInline`).
5. Each widget lives in its own export path so consumers can tree-shake what they do not use.
6. If you add a demo route or harness, gate it explicitly with `import.meta.env.DEV`; do not assume a pre-existing `/dev/*` convention.

## Out of scope

- backend upload endpoints themselves
- OCR / crop / annotation
- PDF preview
- drag-to-reorder thumbnails

## Acceptance checklist

1. ✅ Manual verification is summarized in `Verification Notes` / `Open Questions`, not a PR comment channel.
2. ✅ `<BarcodeScanButton>` asks for camera permission and successfully reports a code in a normal browser environment.
3. ✅ When `BarcodeDetector` is undefined, the fallback path lazily loads `@zxing/browser` and still completes the scan flow.
4. ✅ Permission denial shows recoverable UI instead of throwing.
5. ✅ `<PhotoUploader>` enforces count/size limits, renders previews, supports delete + promote-to-first.
6. ✅ `usePhotoBatchUpload` posts multipart files and surfaces per-file status.
7. ✅ If a dev-only harness is used, it is explicitly gated and registered; otherwise a local test page / harness is acceptable.
8. ✅ Playwright covers the dialog state machine with mocked media APIs plus photo selection/delete preview behavior.
9. ✅ `cd ui && npm run typecheck && npm run build` pass, and Vite build output confirms `@zxing/browser` remains behind a separate dynamic chunk.
10. ✅ No new ESLint warnings; no leaked `MediaStream` tracks or unreclaimed object URLs.

## Deliverable format

`unified diff patch`. End with `Verification Notes` + `Open Questions`.

## Reference docs

- `docs/supply-chain-extension.md` §8
- `docs/rewrite-frontend/08-ui-design-system.md`
- `docs/rewrite-frontend/13-documents-inventory.md`
- WICG `BarcodeDetector`
- `@zxing/browser`
