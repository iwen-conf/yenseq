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

### Gemini CLI specifics

- Multi-turn sessions persist via Gemini's own SESSION_ID; thread continuation through aitask uses `aitask thread <thread-id>`.
- For long contexts, check `aitask context budget` before issuing a follow-up prompt to avoid silent truncation.
- Prefer this runtime for UI/frontend deliverables per project routing rules.
- The CLI auto-detects via `GEMINI_CLI=1` (set in subprocess / shell mode).


> Detected runtime: `gemini`. Verify with `aitask whoami`.

<!-- END aitask:context -->
