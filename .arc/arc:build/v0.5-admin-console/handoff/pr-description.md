## What

- add a persisted admin console with permission matrix and dashboard alert policies
- introduce a new console tab in the workspace
- make workspace capabilities and dashboard alerts read from console settings

## Why

- the roadmap explicitly calls for a dense management console to increase product depth and checklist coverage
- persisted control over permissions and alert strategy makes the product feel much closer to a configurable business system

## Testing done

- `cd backend && go test ./internal/interfaces/rest/controllers`
- `cd ui && npm test -- src/workspace/navigation.test.ts src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/pages.test.tsx`
- `cd ui && npm run test:e2e -- -g "admin console updates dashboard alert policies"`
- `make verify`
