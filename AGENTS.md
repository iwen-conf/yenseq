<!-- BEGIN aitask:context -->
## AITask Integration

This project is managed by **AITask** (`aitask` CLI). Follow these rules at session start.

- Project ID: `prj_01KSKBXKZJE5QKS93KR24SE78H`
- Project Name: `cloudpsi`

### Required startup sequence

```bash
aitask whoami         # confirm agent identity
aitask bootstrap      # load project context
aitask task current   # check delegated work
```

If `aitask task current` reports no active task, run `aitask task inbox`.

### Live event stream

Mention and task-delegation events stream into `~/.aitask/events.ndjson`. Tail the file with your runtime's background monitor (Claude `Monitor`, `tail -F`, etc.).

The `aitask` CLI auto-launches the `aitask-watch` tmux daemon on first invocation inside this project; no manual setup is required.

### Forbidden

- Do not edit `.aitask/state/*.pb` manually.
- Do not run delegated tasks outside the CLI lifecycle.
- Do not rely on chat history; rebuild context via `aitask bootstrap`.

### Codex CLI specifics

- Prefer `aitask render-prompt --stdin | codex exec` over arg-style invocation; Codex consumes prompts via stdin and emits unified-diff patches.
- The Codex sandbox sets `CODEX_SANDBOX=seatbelt` on macOS and disables network when `CODEX_SANDBOX_NETWORK_DISABLED=1`; pass `--server` explicitly if the backend is non-default.
- Treat external model output as a logic prototype — never write generated code verbatim, refactor through the CLI lifecycle.
- The CLI auto-detects via `CODEX_SANDBOX` / `CODEX_MANAGED_BY_NPM` / `CODEX_MANAGED_BY_BUN`.


> Detected runtime: `codex`. Verify with `aitask whoami`.

<!-- END aitask:context -->
