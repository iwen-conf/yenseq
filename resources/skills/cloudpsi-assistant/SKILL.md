---
name: cloudpsi-assistant
description: CloudPSI business operations through the Lazycat app MCP provider, with reusable login sessions and a bundled JSON-RPC CLI fallback. Use when Codex or OpenClaw needs to query or operate CloudPSI inventory, purchase/sales documents, settlement ledgers, master data, dashboard data, admin data, or backup readiness inside a Lazycat microservice.
---

# CloudPSI Assistant

## Entry Point

1. Read the MCP provider at `resources/mcp-providers/cloudpsi/mcp.yml`.
2. Connect to the declared endpoint through Lazycat app interconnect.
3. If MCP tools are mounted by the host, call them directly. Tool names may be namespaced by the host; match suffixes such as `__cloudpsi_login`, `__cloudpsi_api_call`, and `__cloudpsi_backup_manifest` when raw `cloudpsi_*` names are not present.
4. If no MCP tool client is available, use `scripts/cloudpsi_mcp.py` to send JSON-RPC over HTTP to the provider endpoint.
5. Call `cloudpsi_login` once with the user's CloudPSI account credentials.
6. Keep the returned `session_id` for the current assistant conversation and pass it to later CloudPSI MCP tool calls.

## Session

- Use `cloudpsi_api_call` for CloudPSI REST operations after login. It can call existing REST paths such as `/dashboard/overview`, `/master-data/products`, `/purchase-inbounds`, `/settlements/receivables`, and admin endpoints according to the logged-in user's permissions.
- Use `cloudpsi_refresh_session` if the access token expires during a long conversation.
- Use `cloudpsi_logout` when the user asks to end the CloudPSI MCP session or when the assistant is done with sensitive operations.
- Do not ask the user to log in again while the saved `session_id` is still valid.

## Guardrails

- All write operations must go through `cloudpsi_api_call` so CloudPSI keeps its normal REST validation, RBAC, idempotency, workflow, and audit behavior.
- Include `idempotency_key` for mutating operations that require one.
- Include `role` when the user explicitly wants to operate as one of their available CloudPSI roles.
- Use `cloudpsi_ai_query` for scoped analytics questions.
- Use `cloudpsi_backup_manifest` only to summarize backup readiness.

## CLI Fallback

Use the bundled CLI only when the environment does not expose MCP tools directly.

```bash
python3 scripts/cloudpsi_mcp.py --base-url "$CLOUDPSI_BASE_URL" tools
python3 scripts/cloudpsi_mcp.py --base-url "$CLOUDPSI_BASE_URL" call cloudpsi_login '{"email":"user@example.com","password":"..."}'
python3 scripts/cloudpsi_mcp.py --base-url "$CLOUDPSI_BASE_URL" call cloudpsi_api_call '{"session_id":"mcp_...","path":"/dashboard/overview"}'
```

Set `CLOUDPSI_BASE_URL` to the CloudPSI app origin, or set `CLOUDPSI_MCP_URL` to the full MCP endpoint. The default MCP path is `/api/v1/mcp?view=default`.
