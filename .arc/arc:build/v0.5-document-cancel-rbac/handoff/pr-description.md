## What

- split document cancellation from review permissions
- add `cancel_documents` to the admin console matrix with backward-compatible loading
- enforce the new permission in both document services and cancel routes

## Why

- the roadmap explicitly calls for separating review and delete-style powers
- cancellation is a destructive action and should not be bundled with review forever

## Testing done

- `cd backend && go test ./internal/usecase/shared ./internal/usecase/purchaseinbound ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/...`
- `cd ui && npm test -- src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/pages.test.tsx`
- `cd ui && npm run test:e2e -- -g "admin console can disable admin document cancellation end to end|admin console can disable auditor report exports end to end"`
- `make verify`
