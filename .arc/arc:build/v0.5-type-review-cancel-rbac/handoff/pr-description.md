## What

- split review and cancellation permissions down to individual document types
- keep backward compatibility by mapping legacy generic review/cancel settings into the new fields
- align backend routes/services and frontend console columns with the new type-specific permissions

## Why

- create and submit had already moved to type-level granularity, while review and cancel were still coarse
- full lifecycle separation is more consistent with a real enterprise admin console

## Testing done

- `cd backend && go test ./internal/usecase/shared ./internal/usecase/... ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/... ./internal/interfaces/rest/middlewares`
- `cd ui && npm test -- src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/pages.test.tsx src/workspace/hooks/useConversationWorkspace.test.tsx`
- `make verify`
