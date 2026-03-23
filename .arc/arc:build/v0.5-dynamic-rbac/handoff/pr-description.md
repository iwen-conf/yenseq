## What

- add shared admin console permission logic and dynamic permission middleware
- wire high-value backend routes to the console matrix
- prove that disabling auditor export removes ui affordance and returns 403 at the api layer

## Why

- permission matrix only affected the frontend before this change
- backend dynamic enforcement is needed so capability toggles cannot be bypassed through direct api access

## Testing done

- `cd backend && go test ./internal/interfaces/rest/middlewares ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/...`
- `cd ui && npm run test:e2e -- -g "admin console can disable auditor report exports end to end"`
- `make verify`
