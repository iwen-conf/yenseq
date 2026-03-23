## What

- add `create_documents` and `submit_documents` to the admin console matrix
- enforce the new capabilities across create and submit routes plus key services
- hide or disable create/submit actions in the workspace and chat flow based on the new matrix

## Why

- the roadmap calls for separating entry, review, delete and export powers
- create and submit were still bundled implicitly with static role checks before this change

## Testing done

- `cd backend && go test ./internal/usecase/... ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/... ./internal/interfaces/rest/middlewares`
- `cd ui && npm test -- src/workspace/pages.test.tsx src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/hooks/useConversationWorkspace.test.tsx`
- `make verify`
