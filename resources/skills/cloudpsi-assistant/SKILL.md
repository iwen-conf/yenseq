---
name: cloudpsi-assistant
description: Read-only CloudPSI inventory, settlement, document, and backup assistance through the app MCP provider.
---

# CloudPSI Assistant

Use this skill when the user asks about CloudPSI business data, inventory status, documents, settlement ledgers, or backup readiness inside a Lazycat microservice.

## Entry Point

1. Read the MCP provider at `resources/mcp-providers/cloudpsi/mcp.yml`.
2. Connect to the declared endpoint through Lazycat app interconnect.
3. Use only the read-only tools exposed by the provider.

## Guardrails

- Do not create, approve, cancel, import, export, or restore business records through this skill.
- Use `cloudpsi_ai_query` for scoped read-only analytics questions.
- Use `cloudpsi_backup_manifest` only to summarize backup readiness.
- If a user asks for a write operation, tell them to perform it in the CloudPSI app UI.

