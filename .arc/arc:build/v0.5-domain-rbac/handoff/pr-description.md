## What

- split create and submit permissions into purchase, sales, and inventory domains
- align routes, services, workspace buttons, and chat commit behavior with the new domain-level permissions
- keep backward compatibility by mapping legacy generic create/submit settings into new fields on load

## Why

- business-domain separation is closer to how real admin consoles and permission matrices are actually sold and configured
- generic create/submit permissions were no longer expressive enough once cancellation and review had already been separated

## Testing done

- `cd backend && go test ./internal/usecase/shared ./internal/usecase/... ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/... ./internal/interfaces/rest/middlewares`
- `cd ui && npm test -- src/workspace/pages.test.tsx src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/hooks/useConversationWorkspace.test.tsx`
- `cd ui && npm run test:e2e -- -g "admin console can disable warehouse clerk document creation end to end|admin console can disable seller document submit end to end|admin console updates dashboard alert policies"`
- `make verify`
