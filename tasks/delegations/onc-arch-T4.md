# ONC-Arch T4 — Create internal/constants placeholder package (mirror ONC)

> Step 4 of 16. Faithful mirror of ONC's skeleton. Tiny, low-risk. Project stays green.
> Depends on T3.

## Goal

Create `backend/internal/constants` as a placeholder package matching ONC's real
state — three files (`enums.go`, `keys.go`, `headers.go`) that currently hold only the
`package constants` declaration (optionally a one-line doc comment). Do NOT invent
enum/key/header content, and do NOT refactor cloudpsi's existing magic strings into it.

## Background — important scoping note

I inspected ONC directly. Its constants package is an EMPTY, UNUSED skeleton:
- `/Users/iluwen/Documents/Code/HBuilder/ONC/backend/internal/constants/enums.go` → just `package constants`
- `keys.go` → just `package constants`
- `headers.go` → just `package constants`
- `grep` across ONC's `internal/`, `cmd/`, `configs/` finds **zero** references to
  `constants.<anything>`. The package is reserved scaffolding, not populated content.

"Mirror ONC's architecture" therefore means: create the same reserved package shape.
Populating it with extracted role/status/header strings would be inventing content ONC
does not have, and would violate the project's "don't create unless necessary" rule.
So this task is deliberately minimal.

## Scope of THIS task (T4 only)

1. Create `backend/internal/constants/enums.go`, `keys.go`, `headers.go`, each
   `package constants`. A single short doc comment per file is allowed (e.g.
   `// Package constants holds shared enum, context-key, and header-name constants.`),
   mirroring ONC's terseness. No exported symbols required.
2. Because a Go package with no referenced symbols still compiles fine, no other code
   needs to change. Do NOT wire it into anything. Do NOT migrate magic strings.

## Inputs

- ONC reference: `internal/constants/{enums,keys,headers}.go` (confirm they are
  near-empty before mirroring).

## Constraints

- Deliver a unified diff patch (`a/ b/`), three new files only. No working-tree edits.
- Do NOT touch any other package. Do NOT extract or replace existing cloudpsi strings.
- Keep GORM + SQLite. No new deps. Don't touch frontend. English tool interaction.

## Acceptance criteria / output contract

- The three files exist under `internal/constants/`, each compiling as `package constants`.
- From `backend/`: `go build ./...` && `go vet ./...` && `go test ./...` green — paste output.
- "Open Questions": confirm you verified ONC's files are empty placeholders (quote their
  content) so the reviewer agrees this minimal scope is faithful.
- Submit from RUNNING (heartbeat) to trigger review.
