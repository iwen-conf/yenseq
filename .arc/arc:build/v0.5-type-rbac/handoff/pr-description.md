## What

- split create and submit permissions down to individual document types
- map legacy domain-level permissions into the new type-specific fields during settings load
- align routes, services, workspace UI, and chat commit gating with the new type-level matrix

## Why

- document-type granularity is a more realistic enterprise permission model than business-domain-only toggles
- this keeps the admin console moving toward a genuinely configurable back office rather than a coarse demo

## Testing done

- `cd backend && go test ./internal/usecase/shared ./internal/usecase/... ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/... ./internal/interfaces/rest/middlewares`
- `cd ui && npm test -- src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/pages.test.tsx src/workspace/hooks/useConversationWorkspace.test.tsx`
- `cd ui && npm run test:e2e -- -g "admin console can disable warehouse clerk document creation end to end|admin console can disable seller document submit end to end|admin console updates dashboard alert policies"`
- `make verify`
