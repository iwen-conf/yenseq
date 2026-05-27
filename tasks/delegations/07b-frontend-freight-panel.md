# Brief 07b — Frontend: Freight panel integration

**Assignee:** Gemini
**Type:** Frontend integration follow-up
**Status:** **BLOCKED — DO NOT DISPATCH YET**
**Prereqs:** Real React detail pages for purchase inbound / sales outbound / store transfer

## Why this is blocked

Codex re-verified that the current app still lacks the embedding targets this work needs:
- `ui/src/app/router.tsx` still routes purchase and sales document modules to placeholders
- there is no real React detail shell for purchase inbound / sales outbound / store transfer that a freight panel can mount into
- there is no existing freight drill-down page to use as a fallback destination either

Without those targets, a `FreightPanel` brief would force fake routes or placeholder integrations, which this task pack explicitly avoids.

## Dependencies that must exist first

Before dispatching a freight-panel brief, the app needs:
1. a real React purchase-inbound detail page
2. a real React sales-outbound detail page
3. a real React store-transfer detail page
4. the Brief 06 freight response contract stabilized in merged code

## When this becomes dispatchable

A future follow-up brief can then own:
- `<FreightPanel />` embedded into the real detail pages
- any standalone `/freight` drill-down / summary route if still desired
- optional richer attachment UX using Brief 05 widgets

Until those dependencies land, keep freight-panel integration out of the active dispatch queue.
